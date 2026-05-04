package automation

import (
	"fmt"
	"os/exec"
)

// AccessibilityHelper provides utilities for working with macOS Accessibility API
type AccessibilityHelper struct{}

// NewAccessibilityHelper creates a new Accessibility helper
func NewAccessibilityHelper() *AccessibilityHelper {
	return &AccessibilityHelper{}
}

// CheckPermissions checks if the app has Accessibility permissions
func (a *AccessibilityHelper) CheckPermissions() bool {
	script := `tell application "System Events"
    return exists (first process whose bundle identifier is "github.com.wechat-wecom-transfer")
end tell`
	cmd := exec.Command("osascript", "-e", script)
	output, _ := cmd.CombinedOutput()
	return string(output) == "true"
}

// RequestPermissions instructs user to grant Accessibility permissions
func (a *AccessibilityHelper) RequestPermissions() error {
	script := `tell application "System Events"
    -- This will trigger the permission dialog
    get windows
end tell`
	cmd := exec.Command("osascript", "-e", script)
	_, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("Accessibility permissions required: %v", err)
	}
	return nil
}

// GetUIElementAttributes retrieves attributes of a UI element
func (a *AccessibilityHelper) GetUIElementAttributes(element string) (map[string]string, error) {
	// AppleScript doesn't directly expose full Accessibility API
	// This is a simplified version
	script := fmt.Sprintf(`tell application "System Events"
    tell process "WeChat"
        get properties of %s
    end tell
end tell`, element)

	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get UI element: %v", err)
	}

	// Parse output into map (simplified)
	attrs := make(map[string]string)
	attrs["raw_output"] = string(output)
	return attrs, nil
}

// GetWindowInfo returns information about the frontmost window of an app
func (a *AccessibilityHelper) GetWindowInfo(bundleID string) (string, error) {
	script := fmt.Sprintf(`tell application "System Events"
    tell process "WeChat"
        get properties of window 1
    end tell
end tell`)

	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to get window info: %v", err)
	}
	return string(output), nil
}
