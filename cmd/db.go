package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/wechatctl/internal/config"
	"github.com/wechatctl/internal/db"
	"github.com/wechatctl/internal/wechat"
)

var dbCmd = &cobra.Command{
	Use:   "db",
	Short: "Database operations (requires decrypted keys)",
	Long:  `Read WeChat data directly from database. Requires keys from wechat-cli init.`,
}

var dbContactsCmd = &cobra.Command{
	Use:   "contacts",
	Short: "List all contacts",
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadOrTryWechatCli()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			fmt.Fprintf(os.Stderr, "Hint: Run 'wechat-cli init' first to extract encryption keys\n")
			os.Exit(1)
		}

		store := db.NewStoreWithKeys(cfg.DataPath, cfg.Keys, cfg.FallbackKey)
		defer store.Close()

		contacts, err := store.ListContacts()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			data, _ := json.MarshalIndent(contacts, "", "  ")
			fmt.Println(string(data))
		} else {
			fmt.Printf("Found %d contacts:\n", len(contacts))
			for _, c := range contacts {
				remark := c.Remark
				if remark == "" {
					remark = "-"
				}
				fmt.Printf("  %s (@%s) [%s]\n", c.Nickname, c.UsrName, remark)
			}
		}
	},
}

var dbSearchCmd = &cobra.Command{
	Use:   "search <keyword>",
	Short: "Search contacts and groups",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		keyword := args[0]

		cfg, err := config.LoadOrTryWechatCli()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		store := db.NewStoreWithKeys(cfg.DataPath, cfg.Keys, cfg.FallbackKey)
		defer store.Close()

		contacts, _ := store.SearchContacts(keyword)
		groups, _ := store.SearchGroups(keyword)

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			type SearchResult struct {
				Type    string `json:"type"`
				UsrName string `json:"usr_name"`
				Nickname string `json:"nickname"`
				Remark  string `json:"remark"`
			}
			var results []SearchResult
			for _, c := range contacts {
				results = append(results, SearchResult{Type: "contact", UsrName: c.UsrName, Nickname: c.Nickname, Remark: c.Remark})
			}
			for _, g := range groups {
				results = append(results, SearchResult{Type: "group", UsrName: g.UsrName, Nickname: g.Nickname})
			}
			data, _ := json.MarshalIndent(results, "", "  ")
			fmt.Println(string(data))
		} else {
			fmt.Printf("Contacts matching '%s':\n", keyword)
			for _, c := range contacts {
				remark := c.Remark
				if remark == "" {
					remark = "-"
				}
				fmt.Printf("  [C] %s (@%s) [%s]\n", c.Nickname, c.UsrName, remark)
			}
			fmt.Printf("\nGroups matching '%s':\n", keyword)
			for _, g := range groups {
				fmt.Printf("  [G] %s (@%s)\n", g.Nickname, g.UsrName)
			}
		}
	},
}

var dbMessagesCmd = &cobra.Command{
	Use:   "messages <username>",
	Short: "Read messages from a chat",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		username := args[0]
		limit, _ := cmd.Flags().GetInt("limit")
		desc, _ := cmd.Flags().GetBool("desc")

		cfg, err := config.LoadOrTryWechatCli()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		store := db.NewStoreWithKeys(cfg.DataPath, cfg.Keys, cfg.FallbackKey)
		defer store.Close()

		var messages []db.Message
		if desc {
			messages, err = store.ReadMessagesDesc(username, limit)
		} else {
			messages, err = store.ReadMessages(username, 0, limit)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		jsonOutput, _ := cmd.Flags().GetBool("json")
		if jsonOutput {
			type MsgOutput struct {
				ID        int64  `json:"id"`
				Time      int64  `json:"create_time"`
				Type      string `json:"type"`
				Content   string `json:"content"`
				VoiceText string `json:"voice_text,omitempty"`
			}
			var output []MsgOutput
			for _, m := range messages {
				output = append(output, MsgOutput{
					ID:        m.MesLocalID,
					Time:      m.MsgCreateTime,
					Type:      db.MessageTypeLabel(m.MessageType),
					Content:   m.MsgContent,
					VoiceText: m.MsgVoiceText,
				})
			}
			data, _ := json.MarshalIndent(output, "", "  ")
			fmt.Println(string(data))
		} else {
			if len(messages) == 0 {
				fmt.Println("No messages found")
				return
			}
			fmt.Printf("Messages from @%s (%d):\n", username, len(messages))
			for _, m := range messages {
				content := m.MsgContent
				if content == "" {
					content = fmt.Sprintf("[%s]", db.MessageTypeLabel(m.MessageType))
				}
				fmt.Printf("[%d] %s: %s\n", m.MesLocalID, db.MessageTypeLabel(m.MessageType), content)
			}
		}
	},
}

var dbInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize database access (requires SIP disabled)",
	Long: `Initialize database access by extracting encryption keys from WeChat process memory.

WARNING: This requires SIP (System Integrity Protection) to be disabled.

If you already have keys from wechat-cli, they will be used automatically.`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Key extraction requires wechat-cli.")
		fmt.Println("")
		fmt.Println("Please run the following commands:")
		fmt.Println("  1. Disable SIP (boot to Recovery Mode, csrutil disable)")
		fmt.Println("  2. Reboot")
		fmt.Println("  3. git clone https://github.com/0xd219b/wechat-cli.git")
		fmt.Println("  4. cd wechat-cli && go build && sudo ./wechat-cli init")
		fmt.Println("  5. Keys will be saved to ~/.config/wechat-cli/config.json")
		fmt.Println("")
		fmt.Println("Alternatively, if wechat-cli keys exist, wechatctl will use them automatically.")
	},
}

var dbPathsCmd = &cobra.Command{
	Use:   "paths",
	Short: "Show WeChat data paths",
	Run: func(cmd *cobra.Command, args []string) {
		paths, err := wechat.FindDataPaths()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("WeChat data paths found:")
		for i, p := range paths {
			format := "old"
			if wechat.IsNewFormat(p) {
				format = "new"
			}
			fmt.Printf("  %d. %s [%s format]\n", i+1, p, format)
		}
	},
}

func init() {
	dbCmd.AddCommand(dbContactsCmd)
	dbCmd.AddCommand(dbSearchCmd)
	dbCmd.AddCommand(dbMessagesCmd)
	dbCmd.AddCommand(dbInitCmd)
	dbCmd.AddCommand(dbPathsCmd)

	dbContactsCmd.Flags().Bool("json", false, "Output JSON format")
	dbSearchCmd.Flags().Bool("json", false, "Output JSON format")
	dbMessagesCmd.Flags().Int("limit", 50, "Maximum messages to read")
	dbMessagesCmd.Flags().Bool("desc", true, "Show newest messages first")
	dbMessagesCmd.Flags().Bool("json", false, "Output JSON format")

	rootCmd.AddCommand(dbCmd)
}
