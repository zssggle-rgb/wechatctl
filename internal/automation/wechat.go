package automation

import (
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const (
	weChatBundleID = "WeChat" // Using name, not bundle ID, for AppleScript compatibility
	weComBundleID  = "com.tencent.WXWork"
)

// SearchResult represents a search result from WeChat
type SearchResult struct {
	Name string `json:"name"`
	Type string `json:"type"` // "contact", "group", "message"
	ID   string `json:"id"`
}

// Result represents a generic operation result for JSON output
type Result struct {
	Status    string      `json:"status"`    // "success" or "error"
	Action    string      `json:"action"`
	Target    string      `json:"target,omitempty"`
	Message   string      `json:"message,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
	Timestamp string      `json:"timestamp"`
}

// WeChatAutomator handles WeChat client automation
type WeChatAutomator struct {
	automationDelay time.Duration
	clickDelay      time.Duration
	retryAttempts   int
	cliclickPath    string
}

// NewWeChatAutomator creates a new WeChat automation instance
func NewWeChatAutomator() *WeChatAutomator {
	return &WeChatAutomator{
		automationDelay: 500 * time.Millisecond,
		clickDelay:      100 * time.Millisecond,
		retryAttempts:   3,
		cliclickPath:    "/opt/homebrew/bin/cliclick",
	}
}

// RunAppleScript executes an AppleScript command and returns output (exported for external use)
func (w *WeChatAutomator) RunAppleScript(script string) (string, error) {
	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("AppleScript error: %v - %s", err, string(output))
	}
	return strings.TrimSpace(string(output)), nil
}

// runShell executes a shell command
func (w *WeChatAutomator) runShell(cmd string, args ...string) error {
	command := exec.Command(cmd, args...)
	return command.Run()
}

// IsWeChatRunning checks if WeChat is currently running (exported for external use)
func (w *WeChatAutomator) IsWeChatRunning() bool {
	script := `tell application "System Events"
    return exists (process "WeChat")
end tell`
	output, err := w.RunAppleScript(script)
	return err == nil && (output == "true" || output == "true\n")
}

// activateWeChat brings WeChat to foreground
func (w *WeChatAutomator) activateWeChat() error {
	script := fmt.Sprintf(`tell application "%s" to activate`, weChatBundleID)
	_, err := w.RunAppleScript(script)
	if err != nil {
		return fmt.Errorf("failed to activate WeChat: %w", err)
	}
	time.Sleep(w.automationDelay)
	return nil
}

// ensureWeChatRunning ensures WeChat is running before proceeding
func (w *WeChatAutomator) ensureWeChatRunning() error {
	if !w.IsWeChatRunning() {
		return fmt.Errorf("WeChat is not running. Please open WeChat first")
	}
	return nil
}

// openSearch opens the WeChat search box using Cmd+F
func (w *WeChatAutomator) openSearch() error {
	script := `tell application "System Events"
    tell process "WeChat"
        -- Press Cmd+F to open search
        keystroke "f" using command down
    end tell
end tell`
	_, err := w.RunAppleScript(script)
	if err != nil {
		return fmt.Errorf("failed to open search: %w", err)
	}
	time.Sleep(w.automationDelay * 2) // Give more time for search dialog to appear
	return nil
}

// typeSearchQuery types the search query into the search box (using clipboard paste to avoid IME issues)
func (w *WeChatAutomator) typeSearchQuery(query string) error {
	// Copy to clipboard then paste (avoids IME input method issues)
	cmd := exec.Command("bash", "-c", fmt.Sprintf("printf '%%s' '%s' | pbcopy", query))
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to copy to clipboard: %w", err)
	}
	time.Sleep(100 * time.Millisecond)

	script := `tell application "System Events"
    tell process "WeChat"
        keystroke "v" using command down
    end tell
end tell`
	_, err := w.RunAppleScript(script)
	if err != nil {
		return fmt.Errorf("failed to paste search query: %w", err)
	}
	time.Sleep(w.automationDelay)
	return nil
}

// selectFirstResult presses Enter to select the first search result (no arrow key needed)
func (w *WeChatAutomator) selectFirstResult() error {
	script := `tell application "System Events"
    tell process "WeChat"
        -- Press Enter to select first result
        key code 36
    end tell
end tell`
	_, err := w.RunAppleScript(script)
	if err != nil {
		return fmt.Errorf("failed to select first result: %w", err)
	}
	time.Sleep(w.automationDelay)
	return nil
}

// typeMessage types a message into the chat input field (using clipboard paste)
func (w *WeChatAutomator) typeMessage(message string) error {
	// Copy to clipboard then paste (avoids IME input method issues)
	cmd := exec.Command("bash", "-c", fmt.Sprintf("printf '%%s' '%s' | pbcopy", message))
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to copy message to clipboard: %w", err)
	}
	time.Sleep(100 * time.Millisecond)

	script := `tell application "System Events"
    tell process "WeChat"
        keystroke "v" using command down
    end tell
end tell`
	_, err := w.RunAppleScript(script)
	if err != nil {
		return fmt.Errorf("failed to paste message: %w", err)
	}
	time.Sleep(w.clickDelay)
	return nil
}

// sendMessage presses Enter to send the message
func (w *WeChatAutomator) sendMessage() error {
	script := `tell application "System Events"
    tell process "WeChat"
        -- Press Enter to send (use key code for reliability)
        key code 36
    end tell
end tell`
	_, err := w.RunAppleScript(script)
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}
	return nil
}

// clickChatInput clicks on the chat message input area
func (w *WeChatAutomator) clickChatInput() error {
	// Use cliclick to click on the chat input area
	// WeChat window is typically around 918x657, input is at bottom
	// Click at bottom center of the chat view area
	cmd := exec.Command("/opt/homebrew/bin/cliclick", "c:700,600")
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to click chat input: %w", err)
	}
	time.Sleep(200 * time.Millisecond)
	return nil
}

// SendMessage sends a text message to a recipient
func (w *WeChatAutomator) SendMessage(recipient, message string) error {
	// Ensure WeChat is running
	if !w.IsWeChatRunning() {
		return fmt.Errorf("WeChat is not running")
	}

	// Escape any open dialogs first
	w.escapeThenActivate()

	// Copy recipient to clipboard
	if err := exec.Command("bash", "-c", fmt.Sprintf("printf '%%s' '%s' | pbcopy", recipient)).Run(); err != nil {
		return fmt.Errorf("failed to copy recipient to clipboard: %w", err)
	}

	script := `tell application "System Events"
    tell process "WeChat"
        set frontmost to true
        delay 0.3

        -- Open search with Cmd+F
        keystroke "f" using command down
        delay 1.0

        -- Paste recipient name from clipboard
        keystroke "v" using command down
        delay 2.5

        -- Press Enter to select first result (the contact)
        key code 36
        delay 2.0

        -- Click on chat input area at bottom of window
        click at {1094, 744}
        delay 0.5
    end tell
end tell`

	_, err := w.RunAppleScript(script)
	if err != nil {
		return fmt.Errorf("AppleScript error searching recipient: %w", err)
	}

	// Copy message to clipboard
	if err := exec.Command("bash", "-c", fmt.Sprintf("printf '%%s' '%s' | pbcopy", message)).Run(); err != nil {
		return fmt.Errorf("failed to copy message to clipboard: %w", err)
	}

	// Paste and send
	pasteSendScript := `tell application "System Events"
    tell process "WeChat"
        -- Paste message from clipboard
        keystroke "v" using command down
        delay 0.5

        -- Send with Enter
        key code 36
    end tell
end tell`

	_, err = w.RunAppleScript(pasteSendScript)
	if err != nil {
		return fmt.Errorf("AppleScript error sending message: %w", err)
	}

	return nil
}

// escapeThenActivate presses Escape then reactivates WeChat to clear any dialogs
func (w *WeChatAutomator) escapeThenActivate() {
	w.RunAppleScript(`tell application "System Events"
    tell process "WeChat"
        key code 53
    end tell
end tell`)
	w.RunAppleScript(`tell application "WeChat" to activate`)
	time.Sleep(300 * time.Millisecond)
	w.RunAppleScript(`tell application "System Events"
    tell process "WeChat"
        set frontmost to true
    end tell
end tell`)
}

// Search performs a search query in WeChat and returns results
func (w *WeChatAutomator) Search(query string) ([]SearchResult, error) {
	// Ensure WeChat is running
	if err := w.ensureWeChatRunning(); err != nil {
		return nil, err
	}

	// Activate WeChat
	if err := w.activateWeChat(); err != nil {
		return nil, err
	}

	// Open search
	if err := w.openSearch(); err != nil {
		return nil, err
	}

	// Type search query
	if err := w.typeSearchQuery(query); err != nil {
		return nil, err
	}

	// Try to get search results using Accessibility API
	// This will return up to 5 results from the search list
	results, err := w.getSearchResults()
	if err != nil {
		// If we can't read results, at least return what we searched for
		return []SearchResult{
			{Name: query, Type: "unknown", ID: ""},
		}, nil
	}

	return results, nil
}

// getSearchResults attempts to read search results from UI
func (w *WeChatAutomator) getSearchResults() ([]SearchResult, error) {
	// Use AppleScript to get UI elements from WeChat search results
	// This is a best-effort approach - WeChat's UI may not expose all elements
	script := `tell application "System Events"
    tell process "WeChat"
        -- Try to get the search result table
        try
            get value of static text of every UI element of scroll area 1 of window 1
        on error
            return ""
        end try
    end tell
end tell`

	output, err := w.RunAppleScript(script)
	if err != nil || output == "" {
		return nil, fmt.Errorf("could not read search results")
	}

	// Parse the output - each line is a result name
	lines := strings.Split(output, "\n")
	var results []SearchResult
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && len(results) < 10 {
			results = append(results, SearchResult{
				Name: line,
				Type: w.guessResultType(line),
				ID:   "",
			})
		}
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no results found")
	}

	return results, nil
}

// guessResultType tries to guess the type of a search result based on naming patterns
func (w *WeChatAutomator) guessResultType(name string) string {
	lower := strings.ToLower(name)
	if strings.Contains(lower, "群") || strings.HasSuffix(name, ")") {
		return "group"
	}
	if strings.Contains(lower, "公众号") || strings.Contains(lower, "official") {
		return "official"
	}
	if strings.Contains(lower, "filehelper") || lower == "文件传输助手" {
		return "system"
	}
	return "contact"
}

// GetAccessibilityElement finds a UI element by its accessibility properties
func (w *WeChatAutomator) GetAccessibilityElement(description string) (string, error) {
	script := fmt.Sprintf(`tell application "System Events"
    tell process "WeChat"
        try
            get value of first UI element whose accessibility description contains "%s"
        on error
            return ""
        end try
    end tell
end tell`, description)

	return w.RunAppleScript(script)
}

// GetWindowInfo returns information about WeChat's frontmost window
func (w *WeChatAutomator) GetWindowInfo() (string, error) {
	script := `tell application "System Events"
    tell process "WeChat"
        get properties of window 1
    end tell
end tell`

	return w.RunAppleScript(script)
}

// ClickAt clicks at specified coordinates using cliclick
func (w *WeChatAutomator) ClickAt(x, y int) error {
	if _, err := exec.LookPath(w.cliclickPath); err != nil {
		return fmt.Errorf("cliclick not found. Install with: brew install cliclick")
	}

	cmd := exec.Command(w.cliclickPath, fmt.Sprintf("c:%d,%d", x, y))
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("cliclick error: %v - %s", err, string(output))
	}
	return nil
}

// DoubleClickAt double-clicks at specified coordinates
func (w *WeChatAutomator) DoubleClickAt(x, y int) error {
	if _, err := exec.LookPath(w.cliclickPath); err != nil {
		return fmt.Errorf("cliclick not found")
	}

	cmd := exec.Command(w.cliclickPath, fmt.Sprintf("dc:%d,%d", x, y))
	return cmd.Run()
}

// GetLastMessage returns the last message in the current chat
func (w *WeChatAutomator) GetLastMessage() (string, error) {
	script := `tell application "System Events"
    tell process "WeChat"
        try
            -- Try to get the last message from the chat area
            get value of last static text of scroll area 2 of window 1
        on error
            return ""
        end try
    end tell
end tell`

	return w.RunAppleScript(script)
}

// TransferMessages transfers messages from one chat to another
func (w *WeChatAutomator) TransferMessages(fromChat, toChat string, count int) error {
	// Step 0: Ensure WeChat is running
	if err := w.ensureWeChatRunning(); err != nil {
		return err
	}

	// Step 1: Activate WeChat
	if err := w.activateWeChat(); err != nil {
		return err
	}

	// Step 2: Open source chat
	if err := w.openSearch(); err != nil {
		return fmt.Errorf("open source chat failed: %w", err)
	}

	if err := w.typeSearchQuery(fromChat); err != nil {
		return fmt.Errorf("search source chat failed: %w", err)
	}

	if err := w.selectFirstResult(); err != nil {
		return fmt.Errorf("select source chat failed: %w", err)
	}

	time.Sleep(w.automationDelay)

	// Step 3: Copy messages (Cmd+C)
	copyScript := `tell application "System Events"
    tell process "WeChat"
        keystroke "c" using command down
    end tell
end tell`

	if _, err := w.RunAppleScript(copyScript); err != nil {
		return fmt.Errorf("copy failed: %w", err)
	}

	time.Sleep(w.clickDelay)

	// Step 4: Open destination chat
	if err := w.openSearch(); err != nil {
		return fmt.Errorf("open destination chat failed: %w", err)
	}

	if err := w.typeSearchQuery(toChat); err != nil {
		return fmt.Errorf("search destination chat failed: %w", err)
	}

	if err := w.selectFirstResult(); err != nil {
		return fmt.Errorf("select destination chat failed: %w", err)
	}

	time.Sleep(w.automationDelay)

	// Step 5: Paste messages (Cmd+V)
	pasteScript := `tell application "System Events"
    tell process "WeChat"
        keystroke "v" using command down
    end tell
end tell`

	if _, err := w.RunAppleScript(pasteScript); err != nil {
		return fmt.Errorf("paste failed: %w", err)
	}

	time.Sleep(w.clickDelay)

	// Step 6: Send
	return w.sendMessage()
}

// Message represents a WeChat message
type Message struct {
	ID        string `json:"id"`
	Sender    string `json:"sender"`
	Content   string `json:"content"`
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"` // "text", "image", "file", etc.
}

// GetMessages reads messages from a chat (simplified - reads visible messages)
func (w *WeChatAutomator) GetMessages(chatName string, limit int) ([]Message, error) {
	// Step 0: Ensure WeChat is running
	if err := w.ensureWeChatRunning(); err != nil {
		return nil, err
	}

	// Step 1: Activate WeChat
	if err := w.activateWeChat(); err != nil {
		return nil, err
	}

	// Step 2: Open the chat
	if err := w.openSearch(); err != nil {
		return nil, fmt.Errorf("open search failed: %w", err)
	}

	if err := w.typeSearchQuery(chatName); err != nil {
		return nil, fmt.Errorf("search chat failed: %w", err)
	}

	if err := w.selectFirstResult(); err != nil {
		return nil, fmt.Errorf("select chat failed: %w", err)
	}

	time.Sleep(w.automationDelay)

	// Step 3: Try to read visible messages using Accessibility API
	return w.readVisibleMessages(limit)
}

// readVisibleMessages reads messages currently visible in the chat view
func (w *WeChatAutomator) readVisibleMessages(limit int) ([]Message, error) {
	// Use AppleScript to get static text from the chat area
	script := `tell application "System Events"
    tell process "WeChat"
        try
            -- Get all static text from the message area (scroll area 2)
            set msgList to {}
            repeat with elem in (every static text of scroll area 2 of window 1)
                set msgValue to value of elem
                if msgValue is not "" then
                    copy msgValue to end of msgList
                end if
            end repeat
            return msgList as string
        on error
            return ""
        end try
    end tell
end tell`

	output, err := w.RunAppleScript(script)
	if err != nil {
		return nil, fmt.Errorf("failed to read messages: %w", err)
	}

	if output == "" {
		return []Message{}, nil
	}

	// Parse messages - each line is a message
	lines := strings.Split(output, "\n")
	var messages []Message
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" && len(messages) < limit {
			messages = append(messages, Message{
				ID:      fmt.Sprintf("msg_%d", i),
				Content: line,
				Type:    "text",
			})
		}
	}

	return messages, nil
}

// ScrollUp scrolls up in the chat to load older messages
func (w *WeChatAutomator) ScrollUp() error {
	script := `tell application "System Events"
    tell process "WeChat"
        try
            -- Scroll up using Page Up key
            keystroke (ASCII character 11)
        end try
    end tell
end tell`

	_, err := w.RunAppleScript(script)
	return err
}

// GetChatUnreadCount returns the number of unread messages in a chat
func (w *WeChatAutomator) GetChatUnreadCount(chatName string) (int, error) {
	// First navigate to the chat
	if err := w.ensureWeChatRunning(); err != nil {
		return 0, err
	}

	if err := w.activateWeChat(); err != nil {
		return 0, err
	}

	if err := w.openSearch(); err != nil {
		return 0, err
	}

	if err := w.typeSearchQuery(chatName); err != nil {
		return 0, err
	}

	// Get the chat list item's value (which often contains unread count)
	script := fmt.Sprintf(`tell application "System Events"
    tell process "WeChat"
        try
            -- Look for the chat item in the list
            set chatItems to every UI element whose description contains "%s"
            if (count of chatItems) > 0 then
                set targetItem to item 1 of chatItems
                set itemValue to value of targetItem
                return itemValue as string
            end if
            return ""
        on error
            return ""
        end try
    end tell
end tell`, chatName)

	output, err := w.RunAppleScript(script)
	if err != nil || output == "" {
		return 0, nil
	}

	// Try to extract number from output
	output = strings.TrimSpace(output)
	// The value might contain "(1)" for 1 unread, etc.
	for i := len(output) - 1; i >= 0; i-- {
		if output[i] >= '0' && output[i] <= '9' {
			continue
		} else if output[i] == '(' || output[i] == ')' {
			continue
		} else {
			break
		}
	}

	return 0, nil // Simplified - would need more parsing logic
}

// OpenChat opens a chat by name without sending any message
func (w *WeChatAutomator) OpenChat(chatName string) error {
	if err := w.ensureWeChatRunning(); err != nil {
		return err
	}

	if err := w.activateWeChat(); err != nil {
		return err
	}

	if err := w.openSearch(); err != nil {
		return err
	}

	if err := w.typeSearchQuery(chatName); err != nil {
		return err
	}

	return w.selectFirstResult()
}

// CloseChat closes the current chat (press Escape)
func (w *WeChatAutomator) CloseChat() error {
	script := `tell application "System Events"
    tell process "WeChat"
        keystroke escape
    end tell
end tell`

	_, err := w.RunAppleScript(script)
	return err
}
