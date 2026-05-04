package automation

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// UIElement represents a UI element in WeChat's accessibility tree
type UIElement struct {
	Role        string `json:"role"`
	Description string `json:"description"`
	Value       string `json:"value"`
	Position    string `json:"position"`
	Size        string `json:"size"`
}

// AXUIElementHelper provides precise UI element positioning using Accessibility API
type AXUIElementHelper struct {
	processName string
}

// NewAXUIElementHelper creates a new AXUIElement helper
func NewAXUIElementHelper(processName string) *AXUIElementHelper {
	return &AXUIElementHelper{processName: processName}
}

// ExecuteAXScript executes an Accessibility API script and returns results
func (a *AXUIElementHelper) ExecuteAXScript(script string) (string, error) {
	cmd := exec.Command("osascript", "-e", script)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("AX script error: %v - %s", err, string(output))
	}
	return strings.TrimSpace(string(output)), nil
}

// GetElementByRole returns UI elements matching a specific role
func (a *AXUIElementHelper) GetElementByRole(role string) ([]UIElement, error) {
	script := fmt.Sprintf(`tell application "System Events"
    tell process "%s"
        set elemList to {}
        try
            repeat with elem in every UI element
                if role of elem contains "%s" then
                    set elemInfo to (role of elem as string) & "|" & (description of elem as string) & "|" & (value of elem as string)
                    copy elemInfo to end of elemList
                end if
            end repeat
        on error
            return ""
        end try
        return elemList as string
    end tell
end tell`, a.processName, role)

	output, err := a.ExecuteAXScript(script)
	if err != nil || output == "" {
		return nil, fmt.Errorf("failed to get elements by role: %w", err)
	}

	var elements []UIElement
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if line = strings.TrimSpace(line); line != "" {
			parts := strings.Split(line, "|")
			elem := UIElement{Role: parts[0]}
			if len(parts) > 1 {
				elem.Description = parts[1]
			}
			if len(parts) > 2 {
				elem.Value = parts[2]
			}
			elements = append(elements, elem)
		}
	}

	return elements, nil
}

// GetSearchBox returns the search box element if found
func (a *AXUIElementHelper) GetSearchBox() (*UIElement, error) {
	elements, err := a.GetElementByRole("text field")
	if err != nil {
		return nil, err
	}

	for _, elem := range elements {
		if strings.Contains(strings.ToLower(elem.Description), "search") ||
			strings.Contains(strings.ToLower(elem.Value), "search") {
			return &elem, nil
		}
	}

	// Fallback: return first text field as search box
	if len(elements) > 0 {
		return &elements[0], nil
	}

	return nil, fmt.Errorf("search box not found")
}

// GetChatList returns all chat list items
func (a *AXUIElementHelper) GetChatList() ([]UIElement, error) {
	script := fmt.Sprintf(`tell application "System Events"
    tell process "%s"
        set elemList to {}
        try
            -- Try to get list items from the chat list (left sidebar)
            set windowElements to entire contents of window 1
            repeat with elem in windowElements
                if role of elem is "AXListItem" then
                    set elemInfo to (description of elem as string) & "|" & (value of elem as string)
                    copy elemInfo to end of elemList
                end if
            end repeat
        on error
            return ""
        end try
        return elemList as string
    end tell
end tell`, a.processName)

	output, err := a.ExecuteAXScript(script)
	if err != nil || output == "" {
		return nil, fmt.Errorf("failed to get chat list: %w", err)
	}

	var elements []UIElement
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if line = strings.TrimSpace(line); line != "" {
			parts := strings.Split(line, "|")
			elem := UIElement{}
			if len(parts) > 0 {
				elem.Description = parts[0]
			}
			if len(parts) > 1 {
				elem.Value = parts[1]
			}
			elem.Role = "AXListItem"
			elements = append(elements, elem)
		}
	}

	return elements, nil
}

// GetMessageList returns all messages in the current chat view
func (a *AXUIElementHelper) GetMessageList() ([]UIElement, error) {
	script := fmt.Sprintf(`tell application "System Events"
    tell process "%s"
        set elemList to {}
        try
            -- Get all static text elements in the chat area
            repeat with elem in every static text of scroll area 2 of window 1
                set elemValue to value of elem
                if elemValue is not "" then
                    set elemInfo to (role of elem as string) & "|" & (elemValue as string)
                    copy elemInfo to end of elemList
                end if
            end repeat
        on error
            return ""
        end try
        return elemList as string
    end tell
end tell`, a.processName)

	output, err := a.ExecuteAXScript(script)
	if err != nil || output == "" {
		return nil, fmt.Errorf("failed to get message list: %w", err)
	}

	var elements []UIElement
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if line = strings.TrimSpace(line); line != "" {
			parts := strings.Split(line, "|")
			elem := UIElement{Role: "AXStaticText"}
			if len(parts) > 1 {
				elem.Value = parts[1]
			}
			elements = append(elements, elem)
		}
	}

	return elements, nil
}

// GetElementPosition returns the position (x,y) and size (w,h) of an element
func (a *AXUIElementHelper) GetElementPosition(description string) (x, y, w, h int, err error) {
	script := fmt.Sprintf(`tell application "System Events"
    tell process "%s"
        try
            set targetElem to first UI element whose description contains "%s"
            set elemPos to position of targetElem
            set elemSize to size of targetElem
            return (item 1 of elemPos as string) & "," & (item 2 of elemPos as string) & "," & (item 1 of elemSize as string) & "," & (item 2 of elemSize as string)
        on error
            return ""
        end try
    end tell
end tell`, a.processName, description)

	output, err := a.ExecuteAXScript(script)
	if err != nil || output == "" {
		return 0, 0, 0, 0, fmt.Errorf("element not found: %s", description)
	}

	parts := strings.Split(output, ",")
	if len(parts) != 4 {
		return 0, 0, 0, 0, fmt.Errorf("invalid position format: %s", output)
	}

	x, _ = strconv.Atoi(parts[0])
	y, _ = strconv.Atoi(parts[1])
	w, _ = strconv.Atoi(parts[2])
	h, _ = strconv.Atoi(parts[3])

	return x, y, w, h, nil
}

// ClickElement clicks on an element by its description
func (a *AXUIElementHelper) ClickElement(description string) error {
	x, y, _, _, err := a.GetElementPosition(description)
	if err != nil {
		return err
	}

	// Use cliclick to click at the position
	cliclickPath := "/opt/homebrew/bin/cliclick"
	cmd := exec.Command(cliclickPath, fmt.Sprintf("c:%d,%d", x, y))
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("cliclick failed: %w", err)
	}

	return nil
}

// FocusElement focuses on an element by sending keyboard focus
func (a *AXUIElementHelper) FocusElement(description string) error {
	script := fmt.Sprintf(`tell application "System Events"
    tell process "%s"
        try
            set targetElem to first UI element whose description contains "%s"
            set focused of targetElem to true
        on error
            return ""
        end try
    end tell
end tell`, a.processName, description)

	_, err := a.ExecuteAXScript(script)
	return err
}

// ScrollDown scrolls down in the current view
func (a *AXUIElementHelper) ScrollDown() error {
	script := fmt.Sprintf(`tell application "System Events"
    tell process "%s"
        try
            -- Press Page Down to scroll
            keystroke (ASCII character 12)
        end try
    end tell
end tell`)

	_, err := a.ExecuteAXScript(script)
	return err
}

// GetFriendRequestBadge checks if there are pending friend requests
func (a *AXUIElementHelper) GetFriendRequestBadge() (bool, int, error) {
	script := fmt.Sprintf(`tell application "System Events"
    tell process "%s"
        try
            -- Look for "新的好友" or "New Friends" element with badge
            set newFriendsBtn to first UI element whose description contains "新的好友"
            if newFriendsBtn exists then
                set btnValue to value of newFriendsBtn
                if btnValue is not "" and btnValue is not 0 then
                    return "true|" & (btnValue as string)
                end if
            end if
            return "false|0"
        on error
            return "false|0"
        end try
    end tell
end tell`, a.processName)

	output, err := a.ExecuteAXScript(script)
	if err != nil {
		return false, 0, nil
	}

	parts := strings.Split(output, "|")
	if len(parts) != 2 {
		return false, 0, nil
	}

	hasBadge := parts[0] == "true"
	count, _ := strconv.Atoi(parts[1])

	return hasBadge, count, nil
}

// GetWindowTitle returns the title of the frontmost window
func (a *AXUIElementHelper) GetWindowTitle() (string, error) {
	script := fmt.Sprintf(`tell application "System Events"
    tell process "%s"
        try
            return title of window 1
        on error
            return ""
        end try
    end tell
end tell`, a.processName)

	return a.ExecuteAXScript(script)
}
