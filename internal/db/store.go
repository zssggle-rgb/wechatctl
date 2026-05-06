package db

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/klauspost/compress/zstd"
)

// Store handles WeChat database operations
type Store struct {
	path      string
	key       string
	keys      map[string]string
	newFormat bool
	sqlcipher string
}

// Contact represents a WeChat contact
type Contact struct {
	UsrName    string `json:"usr_name"`
	Nickname   string `json:"nickname"`
	Remark    string `json:"remark"`
	HeadImgUrl string `json:"head_img_url"`
	Sex        int64  `json:"sex"`
	Type       int64  `json:"type"`
}

// GroupContact represents a WeChat group
type GroupContact struct {
	UsrName    string `json:"usr_name"`
	Nickname   string `json:"nickname"`
	HeadImgUrl string `json:"head_img_url"`
	MemList    string `json:"mem_list"`
	AdminList  string `json:"admin_list"`
}

// Message represents a WeChat message
type Message struct {
	MesLocalID    int64  `json:"mes_local_id"`
	MesSvrID     int64  `json:"mes_svr_id"`
	MsgCreateTime int64  `json:"msg_create_time"`
	MsgStatus     int64  `json:"msg_status"`
	MessageType   int    `json:"message_type"`
	MsgContent    string `json:"msg_content"`
	MsgSource     string `json:"msg_source"`
	MsgVoiceText  string `json:"msg_voice_text"`
	MesDes       int    `json:"mes_des"`
}

// NewStore creates a new database store
func NewStore(path, key string) *Store {
	sc, _ := findSqlcipher()
	return &Store{
		path:      path,
		key:       key,
		newFormat: strings.Contains(path, "db_storage"),
		sqlcipher: sc,
	}
}

// NewStoreWithKeys creates a store with multiple database keys
func NewStoreWithKeys(path string, keys map[string]string, fallbackKey string) *Store {
	sc, _ := findSqlcipher()
	return &Store{
		path:      path,
		key:       fallbackKey,
		keys:      keys,
		newFormat: strings.Contains(path, "db_storage"),
		sqlcipher: sc,
	}
}

func findSqlcipher() (string, error) {
	paths := []string{
		"/opt/homebrew/opt/sqlcipher/bin/sqlcipher",
		"/usr/local/opt/sqlcipher/bin/sqlcipher",
		"/opt/homebrew/bin/sqlcipher",
		"/usr/local/bin/sqlcipher",
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	p, err := exec.LookPath("sqlcipher")
	if err != nil {
		return "", fmt.Errorf("sqlcipher not found. Install with: brew install sqlcipher")
	}
	return p, nil
}

func (s *Store) keyForDB(dbName string) string {
	if s.keys != nil {
		if k, ok := s.keys[dbName]; ok {
			return k
		}
	}
	return s.key
}

func (s *Store) query(dbName, sqlQuery string) ([]map[string]string, error) {
	dbPath := filepath.Join(s.path, dbName)
	key := s.keyForDB(dbName)
	if key == "" {
		return nil, fmt.Errorf("no key configured for %s", dbName)
	}

	commands := fmt.Sprintf(".mode json\n.headers on\nPRAGMA key = \"x'%s'\";\nPRAGMA cipher_page_size = 4096;\n%s\n", key, sqlQuery)

	cmd := exec.Command(s.sqlcipher, dbPath)
	cmd.Stdin = strings.NewReader(commands)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("query on %s failed: %w", dbName, err)
	}

	outStr := strings.TrimSpace(string(out))
	if outStr == "" {
		return nil, nil
	}

	lines := strings.Split(outStr, "\n")
	var jsonLines []string
	inArray := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "[{\"ok\":\"ok\"}]" {
			continue
		}
		if strings.HasPrefix(trimmed, "[") {
			inArray = true
		}
		if inArray {
			jsonLines = append(jsonLines, line)
		}
	}
	if len(jsonLines) == 0 {
		return nil, nil
	}
	jsonStr := strings.Join(jsonLines, "\n")

	var records []map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &records); err != nil {
		return nil, nil
	}

	var result []map[string]string
	for _, rec := range records {
		row := make(map[string]string)
		for k, v := range rec {
			switch val := v.(type) {
			case string:
				row[k] = val
			case float64:
				if val == float64(int64(val)) {
					row[k] = strconv.FormatInt(int64(val), 10)
				} else {
					row[k] = strconv.FormatFloat(val, 'f', -1, 64)
				}
			case nil:
				row[k] = ""
			default:
				row[k] = fmt.Sprintf("%v", val)
			}
		}
		result = append(result, row)
	}
	return result, nil
}

// Close closes the store (no-op for sqlcipher)
func (s *Store) Close() {}

// ListContacts returns all contacts
func (s *Store) ListContacts() ([]Contact, error) {
	var dbName, q string
	if s.newFormat {
		dbName = "contact/contact.db"
		q = `SELECT username, IFNULL(nick_name,'') AS nickname, IFNULL(remark,'') AS remark FROM contact WHERE nick_name != '' OR remark != '';`
	} else {
		dbName = "Contact/wccontact_new2.db"
		q = `SELECT m_nsUsrName AS username, nickname, m_nsRemark AS remark, m_uiSex AS sex, m_uiType AS type, IFNULL(m_nsHeadImgUrl,'') AS head FROM WCContact WHERE nickname != '';`
	}
	rows, err := s.query(dbName, q)
	if err != nil {
		return nil, err
	}
	var contacts []Contact
	for _, r := range rows {
		sex, _ := strconv.ParseInt(r["sex"], 10, 64)
		typ, _ := strconv.ParseInt(r["type"], 10, 64)
		contacts = append(contacts, Contact{
			UsrName:    r["username"],
			Nickname:   r["nickname"],
			Remark:     r["remark"],
			Sex:        sex,
			Type:       typ,
			HeadImgUrl: r["head"],
		})
	}
	return contacts, nil
}

// SearchContacts searches contacts by keyword
func (s *Store) SearchContacts(keyword string) ([]Contact, error) {
	keyword = strings.ReplaceAll(keyword, "'", "''")
	var dbName, q string
	if s.newFormat {
		dbName = "contact/contact.db"
		q = fmt.Sprintf(`SELECT username, IFNULL(nick_name,'') AS nickname, IFNULL(remark,'') AS remark FROM contact WHERE nick_name LIKE '%%%s%%' OR remark LIKE '%%%s%%' OR username LIKE '%%%s%%';`, keyword, keyword, keyword)
	} else {
		dbName = "Contact/wccontact_new2.db"
		q = fmt.Sprintf(`SELECT m_nsUsrName AS username, nickname, m_nsRemark AS remark, m_uiSex AS sex, m_uiType AS type, IFNULL(m_nsHeadImgUrl,'') AS head FROM WCContact WHERE nickname LIKE '%%%s%%' OR m_nsRemark LIKE '%%%s%%' OR m_nsUsrName LIKE '%%%s%%';`, keyword, keyword, keyword)
	}
	rows, err := s.query(dbName, q)
	if err != nil {
		return nil, err
	}
	var contacts []Contact
	for _, r := range rows {
		sex, _ := strconv.ParseInt(r["sex"], 10, 64)
		typ, _ := strconv.ParseInt(r["type"], 10, 64)
		contacts = append(contacts, Contact{
			UsrName:    r["username"],
			Nickname:   r["nickname"],
			Remark:     r["remark"],
			Sex:        sex,
			Type:       typ,
			HeadImgUrl: r["head"],
		})
	}
	return contacts, nil
}

// ListGroups returns all groups
func (s *Store) ListGroups() ([]GroupContact, error) {
	var dbName, q string
	if s.newFormat {
		dbName = "contact/contact.db"
		q = `SELECT username, IFNULL(nick_name,'') AS nickname FROM contact WHERE username LIKE '%@chatroom' AND nick_name != '';`
	} else {
		dbName = "Group/group_new.db"
		q = `SELECT m_nsUsrName AS username, nickname, IFNULL(m_nsHeadImgUrl,'') AS head, IFNULL(m_nsChatRoomMemList,'') AS memlist, IFNULL(m_nsChatRoomAdminList,'') AS adminlist FROM GroupContact WHERE nickname != '';`
	}
	rows, err := s.query(dbName, q)
	if err != nil {
		return nil, err
	}
	var groups []GroupContact
	for _, r := range rows {
		groups = append(groups, GroupContact{
			UsrName:    r["username"],
			Nickname:   r["nickname"],
			HeadImgUrl: r["head"],
			MemList:    r["memlist"],
			AdminList:  r["adminlist"],
		})
	}
	return groups, nil
}

// SearchGroups searches groups by keyword
func (s *Store) SearchGroups(keyword string) ([]GroupContact, error) {
	keyword = strings.ReplaceAll(keyword, "'", "''")
	var dbName, q string
	if s.newFormat {
		dbName = "contact/contact.db"
		q = fmt.Sprintf(`SELECT username, IFNULL(nick_name,'') AS nickname FROM contact WHERE username LIKE '%%@chatroom' AND nick_name LIKE '%%%s%%';`, keyword)
	} else {
		dbName = "Group/group_new.db"
		q = fmt.Sprintf(`SELECT m_nsUsrName AS username, nickname, IFNULL(m_nsHeadImgUrl,'') AS head, IFNULL(m_nsChatRoomMemList,'') AS memlist, IFNULL(m_nsChatRoomAdminList,'') AS adminlist FROM GroupContact WHERE nickname LIKE '%%%s%%';`, keyword)
	}
	rows, err := s.query(dbName, q)
	if err != nil {
		return nil, err
	}
	var groups []GroupContact
	for _, r := range rows {
		groups = append(groups, GroupContact{
			UsrName:    r["username"],
			Nickname:   r["nickname"],
			HeadImgUrl: r["head"],
			MemList:    r["memlist"],
			AdminList:  r["adminlist"],
		})
	}
	return groups, nil
}

// SplitMsgType splits message type into base and sub types
func SplitMsgType(t int) (baseType int, subType int) {
	if t > 0xFFFFFFFF {
		return t & 0xFFFFFFFF, t >> 32
	}
	return t, 0
}

// MsgTableName returns the message table name for a user
func MsgTableName(usrName string, newFormat bool) string {
	h := md5.Sum([]byte(usrName))
	if newFormat {
		return "Msg_" + hex.EncodeToString(h[:])
	}
	return "Chat_" + hex.EncodeToString(h[:])
}

// FindMessageDB finds the database containing messages for a user
func (s *Store) FindMessageDB(usrName string) (string, string, error) {
	tableName := MsgTableName(usrName, s.newFormat)
	for i := 0; i < 10; i++ {
		var dbN string
		if s.newFormat {
			dbN = fmt.Sprintf("message/message_%d.db", i)
		} else {
			dbN = fmt.Sprintf("Message/msg_%d.db", i)
		}
		rows, err := s.query(dbN, fmt.Sprintf("SELECT name FROM sqlite_master WHERE type='table' AND name='%s';", tableName))
		if err != nil {
			continue
		}
		if len(rows) > 0 && rows[0]["name"] == tableName {
			return dbN, tableName, nil
		}
	}
	return "", tableName, fmt.Errorf("message table %s not found in any message db", tableName)
}

func (s *Store) newFormatSelect(tableName string) string {
	return fmt.Sprintf(`SELECT local_id, create_time, local_type,
		CASE WHEN WCDB_CT_message_content=4 THEN hex(message_content) ELSE IFNULL(message_content,'') END AS content,
		IFNULL(WCDB_CT_message_content,0) AS ct,
		IFNULL(origin_source,0) AS des,
		IFNULL(source,'') AS source FROM [%s]`, tableName)
}

// ReadMessages reads messages for a user (ascending order)
func (s *Store) ReadMessages(usrName string, afterID int64, limit int) ([]Message, error) {
	dbName, tableName, err := s.FindMessageDB(usrName)
	if err != nil {
		return nil, err
	}
	var q string
	if s.newFormat {
		q = s.newFormatSelect(tableName)
		if afterID > 0 {
			q += fmt.Sprintf(" WHERE local_id > %d", afterID)
		}
		q += " ORDER BY create_time ASC"
	} else {
		q = fmt.Sprintf(`SELECT mesLocalID AS local_id, msgCreateTime AS create_time, messageType AS local_type, IFNULL(msgContent,'') AS content, 0 AS ct, mesDes AS des, IFNULL(msgSource,'') AS source, IFNULL(msgVoiceText,'') AS voice FROM %s`, tableName)
		if afterID > 0 {
			q += fmt.Sprintf(" WHERE mesLocalID > %d", afterID)
		}
		q += " ORDER BY mesLocalID ASC"
	}
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", limit)
	}
	return s.parseMessages(dbName, q+";")
}

// ReadMessagesDesc reads messages for a user (descending order, newest first)
func (s *Store) ReadMessagesDesc(usrName string, limit int) ([]Message, error) {
	dbName, tableName, err := s.FindMessageDB(usrName)
	if err != nil {
		return nil, err
	}
	var q string
	if s.newFormat {
		q = s.newFormatSelect(tableName) + " ORDER BY create_time DESC"
	} else {
		q = fmt.Sprintf(`SELECT mesLocalID AS local_id, msgCreateTime AS create_time, messageType AS local_type, IFNULL(msgContent,'') AS content, 0 AS ct, mesDes AS des, IFNULL(msgSource,'') AS source, IFNULL(msgVoiceText,'') AS voice FROM %s ORDER BY mesLocalID DESC`, tableName)
	}
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", limit)
	}
	msgs, err := s.parseMessages(dbName, q+";")
	if err != nil {
		return nil, err
	}
	// Reverse to get newest last
	for i, j := 0, len(msgs)-1; i < j; i, j = i+1, j-1 {
		msgs[i], msgs[j] = msgs[j], msgs[i]
	}
	return msgs, nil
}

var zstdDecoder, _ = zstd.NewReader(nil)

func (s *Store) parseMessages(dbName, q string) ([]Message, error) {
	rows, err := s.query(dbName, q)
	if err != nil {
		return nil, err
	}
	var msgs []Message
	for _, r := range rows {
		localID, _ := strconv.ParseInt(r["local_id"], 10, 64)
		createTime, _ := strconv.ParseInt(r["create_time"], 10, 64)
		msgType, _ := strconv.Atoi(r["local_type"])
		des, _ := strconv.Atoi(r["des"])
		ct, _ := strconv.Atoi(r["ct"])

		content := r["content"]
		if ct == 4 && content != "" {
			if decoded, err := hex.DecodeString(content); err == nil {
				if decompressed, err := zstdDecoder.DecodeAll(decoded, nil); err == nil {
					content = string(decompressed)
				}
			}
		}

		msgs = append(msgs, Message{
			MesLocalID:    localID,
			MsgCreateTime: createTime,
			MessageType:   msgType,
			MsgContent:    content,
			MesDes:       des,
			MsgSource:     r["source"],
			MsgVoiceText:  r["voice"],
		})
	}
	return msgs, nil
}

// ListChatTables lists all chat tables
func (s *Store) ListChatTables() (map[string]string, error) {
	result := make(map[string]string)
	prefix := "Chat_"
	if s.newFormat {
		prefix = "Msg_"
	}
	for i := 0; i < 10; i++ {
		var dbN string
		if s.newFormat {
			dbN = fmt.Sprintf("message/message_%d.db", i)
		} else {
			dbN = fmt.Sprintf("Message/msg_%d.db", i)
		}
		rows, err := s.query(dbN, fmt.Sprintf("SELECT name FROM sqlite_master WHERE type='table' AND name LIKE '%s%%';", prefix))
		if err != nil {
			continue
		}
		for _, r := range rows {
			result[r["name"]] = dbN
		}
	}
	return result, nil
}

// GetSexLabel returns gender label
func GetSexLabel(sex int64) string {
	switch sex {
	case 1:
		return "M"
	case 2:
		return "F"
	default:
		return "-"
	}
}

// MessageTypeLabel returns message type label
func MessageTypeLabel(t int) string {
	base, sub := SplitMsgType(t)
	switch base {
	case 1:
		return "text"
	case 3:
		return "image"
	case 34:
		return "voice"
	case 42:
		return "card"
	case 43:
		return "video"
	case 47:
		return "emoji"
	case 48:
		return "location"
	case 49:
		return appMsgSubLabel(sub)
	case 50:
		return "call"
	case 62:
		return "short-video"
	case 10000:
		return "system"
	case 10002:
		return "revoke"
	default:
		return fmt.Sprintf("type:%d", t)
	}
}

func appMsgSubLabel(sub int) string {
	switch sub {
	case 0:
		return "link"
	case 3:
		return "music"
	case 5:
		return "link"
	case 6:
		return "file"
	case 19:
		return "forward"
	case 33, 36:
		return "mini-program"
	case 57:
		return "quote"
	default:
		if sub > 0 {
			return fmt.Sprintf("app:%d", sub)
		}
		return "link/file"
	}
}

// IsGroupChat checks if username is a group
func IsGroupChat(usrName string) bool {
	return strings.HasSuffix(usrName, "@chatroom")
}

// ChatSession represents a chat session from session list
type ChatSession struct {
	UsrName         string `json:"usr_name"`
	Type            int    `json:"type"`
	UnreadCount     int    `json:"unread_count"`
	LastTimestamp   int64  `json:"last_timestamp"`
	LastMsgLocalID  int64  `json:"last_msg_local_id"`
	LastMsgType     int    `json:"last_msg_type"`
	LastMsgSubType  int    `json:"last_msg_sub_type"`
	LastMsgSender   string `json:"last_msg_sender"`
	Summary         string `json:"summary"`
	Draft           string `json:"draft"`
}

// ListRecentChats returns recent chat sessions from the session database
func (s *Store) ListRecentChats(limit int) ([]ChatSession, error) {
	dbName := "session/session.db"
	key := s.keyForDB(dbName)
	if key == "" {
		return nil, fmt.Errorf("no key for session database")
	}

	query := fmt.Sprintf(`SELECT username, type, unread_count, last_timestamp,
		last_msg_locald_id, last_msg_type, last_msg_sub_type, last_msg_sender,
		IFNULL(summary,'') AS summary, IFNULL(draft,'') AS draft
		FROM SessionTable ORDER BY last_timestamp DESC LIMIT %d`, limit)

	rows, err := s.query(dbName, query)
	if err != nil {
		return nil, err
	}

	var sessions []ChatSession
	for _, r := range rows {
		lastID, _ := strconv.ParseInt(r["last_msg_locald_id"], 10, 64)
		ts, _ := strconv.ParseInt(r["last_timestamp"], 10, 64)
		msgType, _ := strconv.Atoi(r["last_msg_type"])
		subType, _ := strconv.Atoi(r["last_msg_sub_type"])
		unread, _ := strconv.Atoi(r["unread_count"])
		typ, _ := strconv.Atoi(r["type"])

		sessions = append(sessions, ChatSession{
			UsrName:        r["username"],
			Type:           typ,
			UnreadCount:    unread,
			LastTimestamp:  ts,
			LastMsgLocalID: lastID,
			LastMsgType:    msgType,
			LastMsgSubType: subType,
			LastMsgSender:  r["last_msg_sender"],
			Summary:        r["summary"],
			Draft:          r["draft"],
		})
	}
	return sessions, nil
}
