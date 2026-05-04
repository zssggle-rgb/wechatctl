package cmd

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/wechat-wecom-transfer/internal/automation"
)

var transferCmd = &cobra.Command{
	Use:   "transfer",
	Short: "Transfer WeChat/WeCom conversations",
	Long:  `Transfer or sync conversations between WeChat and WeCom clients.`,
	Run: func(cmd *cobra.Command, args []string) {
		wechat := automation.NewWeChatAutomator()

		fromChat, _ := cmd.Flags().GetString("from")
		toChat, _ := cmd.Flags().GetString("to")
		count, _ := cmd.Flags().GetInt("count")

		if fromChat == "" || toChat == "" {
			log.Fatal("Both --from and --to flags are required")
		}

		err := wechat.TransferMessages(fromChat, toChat, count)
		if err != nil {
			log.Fatalf("Transfer failed: %v", err)
		}

		fmt.Printf("Successfully transferred %d messages from %s to %s\n", count, fromChat, toChat)
	},
}

func init() {
	transferCmd.Flags().String("from", "", "Source chat name")
	transferCmd.Flags().String("to", "", "Destination chat name")
	transferCmd.Flags().Int("count", 10, "Number of messages to transfer")
}
