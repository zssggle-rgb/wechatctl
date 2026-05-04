package automation

import (
	"fmt"
	"os/exec"
	"time"
)

const (
	weChatBundleID = "com.tencent.xin"
	weComBundleID  = "com.tencent.WXWork"
)

// SearchResult represents a search result from WeChat
type SearchResult struct {
	Name string
	Type string // "contact", "group", "message"
	ID   string
}

// WeChatAutomator handles WeChat client automation
type WeChatAutomator struct {
	automationDelay time.Duration
	clickDelay      time.Duration
}

// NewWeChatAutomator creates a new WeChat automation instance
func NewWeChatAutomator() *WeChatAutomator {
	return &WeChatAutomator{
		automationDelay: 500 * time.Millisecond,
		clickDelay:      100 * time.Millisecond,
	}
}

// runAppleScript executes an AppleScript command and returns output
func (w *WeChatAutomator) runAppleScript(script string) (string, error) {
	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("AppleScript error: %v - %s", err, string(output))
	}
	return string(output), nil
}

// isWeChatRunning checks if WeChat is currently running
func (w *WeChatAutomator) isWeChatRunning() bool {
	script := fmt.Sprintf(`tell application "System Events"
    return exists (process "WeChat")
end tell`)
	output, err := w.runAppleScript(script)
	return err == nil && (output == "true" || output == "true\n")
}

// activateWeChat brings WeChat to foreground
func (w *WeChatAutomator) activateWeChat() error {
	script := fmt.Sprintf(`tell application "%s" to activate`, weChatBundleID)
	_, err := w.runAppleScript(script)
	return err
}

// SendMessage sends a text message to a recipient
func (w *WeChatAutomator) SendMessage(recipient, message string) error {
	// Step 1: Search for the recipient
	if err := w.searchContact(recipient); err != nil {
		return fmt.Errorf("search contact failed: %w", err)
	}

	time.Sleep(w.automationDelay)

	// Step 2: Click on the search result to open chat
	if err := w.clickFirstSearchResult(); err != nil {
		return fmt.Errorf("open chat failed: %w", err)
	}

	time.Sleep(w.automationDelay)

	// Step 3: Type the message
	if err := w.typeMessage(message); err != nil {
		return fmt.Errorf("type message failed: %w", err)
	}

	time.Sleep(w.clickDelay)

	// Step 4: Send the message (Enter key)
	if err := w.sendMessage(); err != nil {
		return fmt.Errorf("send message failed: %w", err)
	}

	return nil
}

// searchContact searches for a contact in WeChat
func (w *WeChatAutomator) searchContact(name string) error {
	// Click search box using AppleScript UI scripting
	script := fmt.Sprintf(`tell application "System Events"
    tell process "WeChat"
        -- Focus the search field (Cmd+F)
        keystroke "f" using command down
    end tell
end tell`)

	_, err := w.runAppleScript(script)
	if err != nil {
		return err
	}

	time.Sleep(w.automationDelay)

	// Type search query
	script = fmt.Sprintf(`tell application "System Events"
    tell process "WeChat"
        keystroke "%s"
    end tell
end tell`, name)

	_, err = w.runAppleScript(script)
	return err
}

// clickFirstSearchResult clicks on the first search result
func (w *WeChatAutomator) clickFirstSearchResult() error {
	// Use System Events to click the first result
	// This requires Accessibility permissions
	script := `tell application "System Events"
    tell process "WeChat"
        -- Simulate down arrow to select first result
        keystroke return
    end tell
end tell`

	_, err := w.runAppleScript(script)
	return err
}

// typeMessage types a message into the chat input field
func (w *WeChatAutomator) typeMessage(message string) error {
	script := fmt.Sprintf(`tell application "System Events"
    tell process "WeChat"
        -- Type the message
        keystroke "%s"
    end tell
end tell`, message)

	_, err := w.runAppleScript(script)
	return err
}

// sendMessage sends the current message (press Enter)
func (w *WeChatAutomator) sendMessage() error {
	script := `tell application "System Events"
    tell process "WeChat"
        keystroke return
    end tell
end tell`

	_, err := w.runAppleScript(script)
	return err
}

// Search performs a search query in WeChat
func (w *WeChatAutomator) Search(query string) ([]SearchResult, error) {
	// Activate WeChat first
	if err := w.activateWeChat(); err != nil {
		return nil, err
	}

	time.Sleep(w.automationDelay)

	// Open search
	if err := w.searchContact(query); err != nil {
		return nil, err
	}

	time.Sleep(w.automationDelay)

	// For now, return a placeholder result
	// Full implementation would read UI elements via Accessibility API
	return []SearchResult{
		{Name: query, Type: "contact", ID: "placeholder"},
	}, nil
}

// TransferMessages transfers messages from one chat to another
func (w *WeChatAutomator) TransferMessages(fromChat, toChat string, count int) error {
	// Open source chat
	if err := w.searchContact(fromChat); err != nil {
		return fmt.Errorf("open source chat failed: %w", err)
	}

	time.Sleep(w.automationDelay)

	// Select messages (this is complex - would need to mark messages)
	// For now, use a simplified approach with keyboard navigation

	// Copy messages (Cmd+C)
	copyScript := `tell application "System Events"
    tell process "WeChat"
        keystroke "c" using command down
    end tell
end tell`

	if _, err := w.runAppleScript(copyScript); err != nil {
		return fmt.Errorf("copy failed: %w", err)
	}

	time.Sleep(w.clickDelay)

	// Open destination chat
	if err := w.searchContact(toChat); err != nil {
		return fmt.Errorf("open destination chat failed: %w", err)
	}

	time.Sleep(w.automationDelay)

	// Paste messages (Cmd+V)
	pasteScript := `tell application "System Events"
    tell process "WeChat"
        keystroke "v" using command down
    end tell
end tell`

	if _, err := w.runAppleScript(pasteScript); err != nil {
		return fmt.Errorf("paste failed: %w", err)
	}

	time.Sleep(w.clickDelay)

	// Send
	return w.sendMessage()
}

// GetAccessibilityElement finds a UI element by its accessibility properties
func (w *WeChatAutomator) GetAccessibilityElement(role, name string) (string, error) {
	script := fmt.Sprintf(`tell application "System Events"
    tell process "WeChat"
        get value of first UI element whose accessibility description = "%s"
    end tell
end tell`, name)

	return w.runAppleScript(script)
}
