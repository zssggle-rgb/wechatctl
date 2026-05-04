package cmd

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/wechatctl/internal/automation"
)

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Watch for WeChat events",
	Long:  `Monitor WeChat for events like new friend requests, messages, etc.`,
	Run: func(cmd *cobra.Command, args []string) {
		wechat := automation.NewWeChatAutomator()

		watchType, _ := cmd.Flags().GetString("type")
		pollInterval, _ := cmd.Flags().GetInt("poll-interval")
		jsonOutput, _ := cmd.Flags().GetBool("json")
		duration, _ := cmd.Flags().GetInt("duration")

		if watchType == "" {
			watchType = "friend_request"
		}

		if pollInterval <= 0 {
			pollInterval = 5 // default 5 seconds
		}

		if duration <= 0 {
			duration = 3600 // default 1 hour
		}

		watcher := NewWeChatWatcher(wechat, watchType, pollInterval, jsonOutput)
		err := watcher.Start(duration)
		if err != nil {
			log.Fatalf("Watch failed: %v", err)
		}
	},
}

func init() {
	watchCmd.Flags().String("type", "friend_request", "Event type to watch: friend_request, message")
	watchCmd.Flags().Int("poll-interval", 5, "Poll interval in seconds")
	watchCmd.Flags().Bool("json", false, "Output JSON format")
	watchCmd.Flags().Int("duration", 3600, "Watch duration in seconds (0 = infinite)")
}

// WeChatWatcher monitors WeChat for specific events
type WeChatWatcher struct {
	automator   *automation.WeChatAutomator
	watchType   string
	pollInterval int
	jsonOutput  bool
	lastState   string
}

// NewWeChatWatcher creates a new watcher instance
func NewWeChatWatcher(automator *automation.WeChatAutomator, watchType string, pollInterval int, jsonOutput bool) *WeChatWatcher {
	return &WeChatWatcher{
		automator:    automator,
		watchType:    watchType,
		pollInterval: pollInterval,
		jsonOutput:   jsonOutput,
		lastState:    "",
	}
}

// Start begins watching for events
func (w *WeChatWatcher) Start(duration int) error {
	fmt.Printf("Starting WeChat watcher...\n")
	fmt.Printf("Type: %s, Poll interval: %ds\n", w.watchType, w.pollInterval)

	if !w.automator.IsWeChatRunning() {
		return fmt.Errorf("WeChat is not running")
	}

	ticker := time.NewTicker(time.Duration(w.pollInterval) * time.Second)
	timeout := time.After(time.Duration(duration) * time.Second)

	count := 0
	for {
		select {
		case <-ticker.C:
			count++
			event, changed := w.checkForEvents()
			if changed {
				if w.jsonOutput {
					jsonBytes, _ := json.MarshalIndent(event, "", "  ")
					fmt.Println(string(jsonBytes))
				} else {
					fmt.Printf("[%s] Event detected: %s - %s\n",
						time.Now().Format("15:04:05"),
						event.Action,
						event.Message)
				}
			}
		case <-timeout:
			if w.jsonOutput {
				result := automation.Result{
					Status:    "success",
					Action:    "watch_completed",
					Message:   fmt.Sprintf("Watched for %d events over %d seconds", count, duration),
					Timestamp: time.Now().Format(time.RFC3339),
				}
				jsonBytes, _ := json.MarshalIndent(result, "", "  ")
				fmt.Println(string(jsonBytes))
			} else {
				fmt.Printf("\nWatch completed. Checked %d times.\n", count)
			}
			return nil
		}
	}
}

// checkForEvents checks the current state and returns an event if something changed
func (w *WeChatWatcher) checkForEvents() (*automation.Result, bool) {
	switch w.watchType {
	case "friend_request":
		return w.checkFriendRequests()
	case "message":
		return w.checkMessages()
	default:
		return nil, false
	}
}

// checkFriendRequests checks for new friend requests
func (w *WeChatWatcher) checkFriendRequests() (*automation.Result, bool) {
	// Navigate to contact list and check for new friend requests badge
	// This is a simplified implementation

	// Try to detect if there's a red badge on "新的好友" (New Friends) tab
	// We use a combination of UI inspection and state tracking

	currentState := w.getFriendRequestState()

	if currentState != w.lastState && w.lastState != "" {
		w.lastState = currentState
		return &automation.Result{
			Status:    "success",
			Action:    "new_friend_request",
			Message:   currentState,
			Timestamp: time.Now().Format(time.RFC3339),
		}, true
	}

	w.lastState = currentState
	return nil, false
}

// getFriendRequestState returns the current state of friend requests
func (w *WeChatWatcher) getFriendRequestState() string {
	// Use AppleScript to check for new friend request indicators
	script := `tell application "System Events"
    tell process "WeChat"
        try
            -- Check for red badge or notification indicator
            -- This looks for the "新的好友" (New Friends) section
            set newFriendsCount to ""
            -- Try to get any value that indicates new requests
            get value of every static text of window 1
        on error
            return ""
        end try
    end tell
end tell`

	output, err := w.automator.RunAppleScript(script)
	if err != nil {
		return ""
	}

	// Look for indicators like "新的好友" or number badges
	if contains(output, "新的好友") || contains(output, "new friends") {
		return "has_pending_requests"
	}

	return "no_pending_requests"
}

// checkMessages checks for new messages (simplified)
func (w *WeChatWatcher) checkMessages() (*automation.Result, bool) {
	// This would check for unread message indicators
	return nil, false
}

// RunAppleScript is a helper to run AppleScript
func (w *WeChatWatcher) RunAppleScript(script string) (string, error) {
	return w.automator.RunAppleScript(script)
}

// IsWeChatRunning checks if WeChat is running
func (w *WeChatWatcher) IsWeChatRunning() bool {
	return w.automator.IsWeChatRunning()
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// OutputJSON prints a result in JSON format
func OutputJSON(result automation.Result) {
	jsonBytes, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "JSON marshal error: %v\n", err)
		return
	}
	fmt.Println(string(jsonBytes))
}
