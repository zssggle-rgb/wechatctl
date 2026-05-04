package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Configure wechat-wecom-transfer settings",
	Long:  `Manage configuration for automation delays, shortcuts, and preferences.`,
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Current configuration:")
		fmt.Println("  automationDelay: 500ms")
		fmt.Println("  clickDelay: 100ms")
		fmt.Println("  retryAttempts: 3")
		fmt.Println("  wechatBundleId: com.tencent.xin")
		fmt.Println("  wecomBundleId: com.tencent.WXWork")
	},
}

func init() {
	configCmd.AddCommand(configShowCmd)
}
