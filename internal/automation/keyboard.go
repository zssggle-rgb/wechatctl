package automation

import (
	"fmt"
	"os/exec"
	"time"
)

// KeyboardSimulator handles keyboard input simulation
type KeyboardSimulator struct {
	delay time.Duration
}

// NewKeyboardSimulator creates a new keyboard simulator
func NewKeyboardSimulator() *KeyboardSimulator {
	return &KeyboardSimulator{
		delay: 50 * time.Millisecond,
	}
}

// TypeText types a string of text
func (k *KeyboardSimulator) TypeText(text string) error {
	cmd := exec.Command("osascript", "-e", fmt.Sprintf(`tell application "System Events"
    keystroke "%s"
end tell`, text))
	_, err := cmd.CombinedOutput()
	return err
}

// PressKey presses a single key
func (k *KeyboardSimulator) PressKey(keyCode string) error {
	cmd := exec.Command("osascript", "-e", fmt.Sprintf(`tell application "System Events"
    keystroke "%s"
end tell`, keyCode))
	_, err := cmd.CombinedOutput()
	return err
}

// PressKeyWithModifier presses a key with modifier (cmd, shift, opt, ctrl)
func (k *KeyboardSimulator) PressKeyWithModifier(keyCode, modifier string) error {
	script := fmt.Sprintf(`tell application "System Events"
    keystroke "%s" using %s down
end tell`, keyCode, modifier)
	cmd := exec.Command("osascript", "-e", script)
	_, err := cmd.CombinedOutput()
	return err
}

// KeyCode constants for special keys
const (
	KeyCodeReturn    = "return"
	KeyCodeEnter     = "enter"
	KeyCodeTab       = "tab"
	KeyCodeSpace     = " "
	KeyCodeDelete    = "delete"
	KeyCodeEscape    = "escape"
	KeyCodeUp        = "up arrow"
	KeyCodeDown      = "down arrow"
	KeyCodeLeft      = "left arrow"
	KeyCodeRight     = "right arrow"
	KeyCodeHome      = "home"
	KeyCodeEnd       = "end"
	KeyCodePageUp    = "page up"
	KeyCodePageDown  = "page down"
)

// Modifier constants
const (
	ModifierCommand = "command"
	ModifierShift   = "shift"
	ModifierOption  = "option"
	ModifierControl = "control"
)
