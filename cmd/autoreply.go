package cmd

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/wechatctl/internal/config"
	"github.com/wechatctl/internal/db"
	"github.com/wechatctl/internal/openai"
	"github.com/wechatctl/internal/automation"
)

var autoreplyCmd = &cobra.Command{
	Use:   "autoreply",
	Short: "Monitor WeChat and auto-reply with AI",
	Long: `Continuously monitor WeChat chats for new messages and generate AI-powered auto-replies.
Requires wechat-cli keys to be configured.`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadOrTryWechatCli()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		store := db.NewStoreWithKeys(cfg.DataPath, cfg.Keys, cfg.FallbackKey)
		defer store.Close()

		chatName, _ := cmd.Flags().GetString("chat")
		if chatName == "" {
			fmt.Fprintf(os.Stderr, "Error: --chat flag is required\n")
			os.Exit(1)
		}
		pollInterval, _ := cmd.Flags().GetInt("poll-interval")
		apiKey, _ := cmd.Flags().GetString("api-key")
		model, _ := cmd.Flags().GetString("model")
		forceUI, _ := cmd.Flags().GetBool("force-ui")

		if pollInterval <= 0 {
			pollInterval = 5
		}
		if model == "" {
			model = "mimo-v2-omni"
		}
		if apiKey == "" {
			apiKey = "tp-ccixx9efhytgqsh31jco2r55gu4p32xkf5552wbvkyu79hli"
		}

		client := openai.NewClient(apiKey)

		monitor := NewMessageMonitor(store, chatName, pollInterval, client, model)

		// Handle graceful shutdown
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

		go func() {
			<-sigChan
			fmt.Println("\nStopping auto-reply monitor...")
			monitor.Stop()
			os.Exit(0)
		}()

		if err := monitor.Start(forceUI); err != nil {
			log.Fatalf("Monitor error: %v", err)
		}
	},
}

func init() {
	autoreplyCmd.Flags().String("chat", "", "Chat to monitor (username or empty for all)")
	autoreplyCmd.Flags().Int("poll-interval", 5, "Poll interval in seconds")
	autoreplyCmd.Flags().String("api-key", "", "AI API key (or set OPENAI_API_KEY env var)")
	autoreplyCmd.Flags().String("model", "mimo-v2-omni", "AI model to use")
	autoreplyCmd.Flags().Bool("force-ui", false, "Force UI-based monitoring even if DB is available")
	rootCmd.AddCommand(autoreplyCmd)
}

// MessageMonitor monitors chat messages and generates auto-replies
type MessageMonitor struct {
	store         *db.Store
	chatName      string
	pollInterval  int
	client       *openai.Client
	model        string
	lastMessage  string      // Store last seen message content
	running      bool
	automator    *automation.WeChatAutomator
}

func NewMessageMonitor(store *db.Store, chatName string, pollInterval int, client *openai.Client, model string) *MessageMonitor {
	return &MessageMonitor{
		store:        store,
		chatName:     chatName,
		pollInterval: pollInterval,
		client:       client,
		model:        model,
		lastMessage:  "",
		automator:    automation.NewWeChatAutomator(),
	}
}

func (m *MessageMonitor) Start(forceUI bool) error {
	m.running = true
	fmt.Printf("Starting WeChat auto-reply monitor...\n")
	fmt.Printf("Poll interval: %ds\n", m.pollInterval)
	fmt.Printf("Monitoring chat: %s\n", m.chatName)
	fmt.Printf("AI model: %s\n", m.model)
	fmt.Printf("Press Ctrl+C to stop\n\n")

	// Step 1: Open the chat via UI for 10 seconds to trigger message table creation
	fmt.Printf("[%s] Opening chat %s to initialize message table...\n", time.Now().Format("15:04:05"), m.chatName)
	if err := m.openChatViaUI(); err != nil {
		return fmt.Errorf("failed to open chat: %w", err)
	}

	// Keep chat open for 10 seconds to ensure message table is created
	fmt.Printf("[%s] Waiting 10s for message table creation...\n", time.Now().Format("15:04:05"))
	time.Sleep(10 * time.Second)

	// Step 2: Poll database to verify message table exists (check for 5 seconds max)
	fmt.Printf("[%s] Checking for message table...\n", time.Now().Format("15:04:05"))
	connected := false
	for i := 0; i < 5; i++ {
		_, _, err := m.store.FindMessageDB(m.chatName)
		if err == nil {
			connected = true
			break
		}
		time.Sleep(1 * time.Second)
	}

	if connected {
		fmt.Printf("[%s] Message table found! Database monitoring active.\n", time.Now().Format("15:04:05"))
	} else {
		fmt.Printf("[%s] Warning: message table not found, will use UI-based monitoring.\n", time.Now().Format("15:04:05"))
	}

	// Step 3: Initialize lastID from database
	m.initLastIDFromDB()

	// Step 4: If message table exists and not forced to UI, use database; otherwise fallback to UI
	useDatabase := connected && !forceUI
	if forceUI {
		fmt.Printf("[%s] Force UI mode enabled via flag.\n", time.Now().Format("15:04:05"))
	}

	ticker := time.NewTicker(time.Duration(m.pollInterval) * time.Second)
	defer ticker.Stop()

	for m.running {
		select {
		case <-ticker.C:
			if useDatabase {
				m.checkForNewMessagesDB()
			} else {
				m.checkForNewMessagesUI()
			}
		}
	}
	return nil
}

// initLastIDFromDB tries to get last message from database
func (m *MessageMonitor) initLastIDFromDB() {
	// Try to get last message from database
	msgs, err := m.store.ReadMessagesDesc(m.chatName, 1)
	if err == nil && len(msgs) > 0 {
		m.lastMessage = msgs[0].MsgContent
		fmt.Printf("[%s] Last message: %s\n", time.Now().Format("15:04:05"), truncate(m.lastMessage, 50))
		return
	}

	fmt.Printf("[%s] No previous messages found, will reply to all new messages\n", time.Now().Format("15:04:05"))
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// openChatViaUI opens the chat using clipboard paste to avoid IME issues
func (m *MessageMonitor) openChatViaUI() error {
	// Copy chat name to clipboard
	if err := exec.Command("bash", "-c", fmt.Sprintf("printf '%%s' '%s' | pbcopy", m.chatName)).Run(); err != nil {
		return fmt.Errorf("failed to copy to clipboard: %w", err)
	}
	time.Sleep(100 * time.Millisecond)

	script := `tell application "System Events"
    tell process "WeChat"
        set frontmost to true
        delay 0.3

        -- Close any open chat
        key code 53
        delay 0.3

        -- Open search with Cmd+F
        keystroke "f" using command down
        delay 1.0

        -- Paste chat name
        keystroke "v" using command down
        delay 2.5

        -- Press Enter to select first result
        key code 36
        delay 3.0
    end tell
end tell`

	_, err := m.automator.RunAppleScript(script)
	return err
}

// waitForMessageTable waits for the message table to appear in the database
func (m *MessageMonitor) waitForMessageTable() error {
	// Poll the database for up to 30 seconds waiting for message table
	for i := 0; i < 60; i++ {
		_, _, err := m.store.FindMessageDB(m.chatName)
		if err == nil {
			fmt.Printf("[%s] Message table found!\n", time.Now().Format("15:04:05"))
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("message table not found after 30 seconds")
}

func (m *MessageMonitor) Stop() {
	m.running = false
}

func (m *MessageMonitor) checkForNewMessagesUI() {
	// UI-based approach: open chat via UI, read last message, compare
	if err := m.openChatViaUI(); err != nil {
		fmt.Printf("[%s] Error opening chat: %v\n", time.Now().Format("15:04:05"), err)
		return
	}

	// Wait for UI to render
	time.Sleep(2 * time.Second)

	// Read the latest message
	content := m.getLastMessageFromUI()
	if content == "" || content == m.lastMessage {
		// No new message or same as last
		return
	}

	// Store this message as the last seen
	m.lastMessage = content

	fmt.Printf("[%s] New message from %s: %s\n", time.Now().Format("15:04:05"), m.chatName, content)

	// Generate AI response
	response, err := m.client.GenerateReply(m.model, m.chatName, content)
	if err != nil {
		fmt.Printf("[%s] Error generating reply: %v\n", time.Now().Format("15:04:05"), err)
		return
	}

	fmt.Printf("[%s] Auto-reply: %s\n", time.Now().Format("15:04:05"), response)

	// Send the reply via UI
	if err := m.sendReplyViaUI(response); err != nil {
		fmt.Printf("[%s] Error sending reply: %v\n", time.Now().Format("15:04:05"), err)
	}
}

// checkForNewMessagesDB uses database to detect new messages
func (m *MessageMonitor) checkForNewMessagesDB() {
	msgs, err := m.store.ReadMessagesDesc(m.chatName, 10)
	if err != nil {
		fmt.Printf("[%s] DB error: %v\n", time.Now().Format("15:04:05"), err)
		// Fallback to UI if DB fails
		m.checkForNewMessagesUI()
		return
	}

	if len(msgs) == 0 {
		return
	}

	newestMsg := msgs[0]
	if newestMsg.MsgContent == m.lastMessage {
		// No new message
		return
	}

	// Find received messages (mes_des != 1) that are newer
	for i := len(msgs) - 1; i >= 0; i-- {
		msg := msgs[i]
		if msg.MsgContent == m.lastMessage {
			break
		}
		// Only process received messages (mes_des != 1 means received)
		if msg.MesDes != 1 && msg.MessageType != 10000 {
			m.processAndReply(msg.MsgContent)
		}
	}
}

func (m *MessageMonitor) processAndReply(content string) {
	if content == "" {
		return
	}

	fmt.Printf("[%s] New message from %s: %s\n", time.Now().Format("15:04:05"), m.chatName, content)

	// Generate AI response
	response, err := m.client.GenerateReply(m.model, m.chatName, content)
	if err != nil {
		fmt.Printf("[%s] Error generating reply: %v\n", time.Now().Format("15:04:05"), err)
		return
	}

	fmt.Printf("[%s] Auto-reply: %s\n", time.Now().Format("15:04:05"), response)

	// Send the reply via UI
	if err := m.sendReplyViaUI(response); err != nil {
		fmt.Printf("[%s] Error sending reply: %v\n", time.Now().Format("15:04:05"), err)
	}
}

// getLastMessageFromUI reads the last message from the current chat view
func (m *MessageMonitor) getLastMessageFromUI() string {
	// Use AppleScript to get the last message from the chat area
	script := `tell application "System Events"
    tell process "WeChat"
        -- Try multiple methods to get message content
        try
            -- Method 1: Last static text in scroll area
            set msgText to get value of last static text of scroll area 2 of window 1
            if msgText is not "" then return msgText
        end try
        try
            -- Method 2: Last static text in group 1 of window 1
            set msgText to get value of last static text of group 1 of window 1
            if msgText is not "" then return msgText
        end try
        try
            -- Method 3: Last static text in window 1
            set msgText to get value of last static text of window 1
            if msgText is not "" then return msgText
        end try
        return ""
    end tell
end tell`

	output, err := m.automator.RunAppleScript(script)
	if err != nil {
		fmt.Printf("[%s] UI read error: %v\n", time.Now().Format("15:04:05"), err)
		return ""
	}

	// Clean up the output - take the last non-empty line
	lines := strings.Split(output, "\n")
	lastLine := ""
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if len(trimmed) > 2 {
			lastLine = trimmed
		}
	}
	if lastLine != "" {
		fmt.Printf("[%s] UI read: %s\n", time.Now().Format("15:04:05"), truncate(lastLine, 60))
	}
	return lastLine
}

// sendReplyViaUI sends a reply message using UI automation
func (m *MessageMonitor) sendReplyViaUI(message string) error {
	// Copy message to clipboard
	if err := exec.Command("bash", "-c", fmt.Sprintf("printf '%%s' '%s' | pbcopy", message)).Run(); err != nil {
		return fmt.Errorf("failed to copy to clipboard: %w", err)
	}
	time.Sleep(100 * time.Millisecond)

	// Click on chat input and paste
	script := `tell application "System Events"
    tell process "WeChat"
        -- Click on chat input area
        click at {1094, 744}
        delay 0.3
    end tell
end tell`

	if _, err := m.automator.RunAppleScript(script); err != nil {
		return err
	}

	// Paste and send
	pasteScript := `tell application "System Events"
    tell process "WeChat"
        keystroke "v" using command down
        delay 0.5
        key code 36
    end tell
end tell`

	_, err := m.automator.RunAppleScript(pasteScript)
	return err
}

func (m *MessageMonitor) MarshalJSON() ([]byte, error) {
	type alias MessageMonitor
	return json.Marshal(&struct {
		*alias
		Running bool `json:"running"`
	}{
		alias:   (*alias)(m),
		Running: m.running,
	})
}
