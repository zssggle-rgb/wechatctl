package cmd

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/wechat-wecom-transfer/internal/automation"
)

var sendCmd = &cobra.Command{
	Use:   "send",
	Short: "Send a message via WeChat",
	Long:  `Send a text message to a specified WeChat contact or group.`,
	Run: func(cmd *cobra.Command, args []string) {
		wechat := automation.NewWeChatAutomator()

		recipient, _ := cmd.Flags().GetString("to")
		message, _ := cmd.Flags().GetString("message")

		if recipient == "" || message == "" {
			log.Fatal("Both --to and --message flags are required")
		}

		err := wechat.SendMessage(recipient, message)
		if err != nil {
			log.Fatalf("Send failed: %v", err)
		}

		fmt.Printf("Message sent to %s: %s\n", recipient, message)
	},
}

func init() {
	sendCmd.Flags().String("to", "", "Recipient name or ID")
	sendCmd.Flags().String("message", "", "Message text to send")
}
