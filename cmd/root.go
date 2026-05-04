package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "wechatctl",
	Short: "Automate WeChat client on macOS using Accessibility API and AppleScript",
	Long: `wechatctl - A CLI tool to automate WeChat client operations on macOS.

This tool uses native macOS automation technologies:
- AppleScript for application communication
- Accessibility API for UI element control
- Keyboard shortcuts for navigation

No database reading, no vision AI, no unofficial protocols.
Designed for AI agent integration (OpenClaw compatible).`,
	Version: "1.0.0",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(sendCmd)
	rootCmd.AddCommand(searchCmd)
	rootCmd.AddCommand(messagesCmd)
	rootCmd.AddCommand(transferCmd)
	rootCmd.AddCommand(watchCmd)
	rootCmd.AddCommand(configCmd)
}
