package cmd

import (
	"fmt"
	"log"

	"github.com/spf13/cobra"
	"github.com/wechat-wecom-transfer/internal/automation"
)

var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search for WeChat contacts or messages",
	Long:  `Search for contacts, chats, or message history in WeChat.`,
	Run: func(cmd *cobra.Command, args []string) {
		wechat := automation.NewWeChatAutomator()

		query, _ := cmd.Flags().GetString("query")
		if query == "" {
			log.Fatal("--query flag is required")
		}

		results, err := wechat.Search(query)
		if err != nil {
			log.Fatalf("Search failed: %v", err)
		}

		fmt.Printf("Found %d results:\n", len(results))
		for _, r := range results {
			fmt.Printf("  - %s (%s)\n", r.Name, r.Type)
		}
	},
}

func init() {
	searchCmd.Flags().String("query", "", "Search query")
}
