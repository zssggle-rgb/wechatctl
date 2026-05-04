package cmd

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/wechatctl/internal/automation"
)

var messagesCmd = &cobra.Command{
	Use:   "messages",
	Short: "Read messages from a WeChat chat",
	Long:  `Read the message history of a specified WeChat contact or group.`,
	Run: func(cmd *cobra.Command, args []string) {
		wechat := automation.NewWeChatAutomator()

		chatName, _ := cmd.Flags().GetString("chat")
		limit, _ := cmd.Flags().GetInt("limit")
		jsonOutput, _ := cmd.Flags().GetBool("json")
		scroll, _ := cmd.Flags().GetInt("scroll")

		if chatName == "" {
			log.Fatal("--chat flag is required")
		}

		if limit <= 0 {
			limit = 20
		}

		// Open the chat first
		if err := wechat.OpenChat(chatName); err != nil {
			log.Fatalf("Failed to open chat: %v", err)
		}

		// Scroll up if requested
		for i := 0; i < scroll; i++ {
			if err := wechat.ScrollUp(); err != nil {
				break
			}
		}

		// Read messages
		messages, err := wechat.GetMessages(chatName, limit)
		if err != nil {
			log.Fatalf("Failed to read messages: %v", err)
		}

		if jsonOutput {
			output, _ := json.MarshalIndent(messages, "", "  ")
			fmt.Println(string(output))
		} else {
			if len(messages) == 0 {
				fmt.Printf("No messages found in chat with %s\n", chatName)
			} else {
				fmt.Printf("Messages from %s (%d):\n", chatName, len(messages))
				for i, msg := range messages {
					fmt.Printf("[%d] %s: %s\n", i+1, msg.Sender, msg.Content)
				}
			}
		}

		// Close chat
		wechat.CloseChat()
	},
}

func init() {
	messagesCmd.Flags().String("chat", "", "Chat name to read messages from")
	messagesCmd.Flags().Int("limit", 20, "Maximum number of messages to read")
	messagesCmd.Flags().Int("scroll", 0, "Number of times to scroll up before reading (to load older messages)")
	messagesCmd.Flags().Bool("json", false, "Output JSON format")
}
