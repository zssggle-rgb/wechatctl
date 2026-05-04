package automation

import (
	"fmt"
	"os/exec"
	"strconv"
	"time"
)

// MouseSimulator handles mouse input simulation using cliclick
type MouseSimulator struct {
	cliclickPath string
	delay       time.Duration
}

// NewMouseSimulator creates a new mouse simulator
func NewMouseSimulator() *MouseSimulator {
	return &MouseSimulator{
		cliclickPath: "/opt/homebrew/bin/cliclick",
		delay:       100 * time.Millisecond,
	}
}

// IsCliclickAvailable checks if cliclick is installed
func (m *MouseSimulator) IsCliclickAvailable() bool {
	cmd := exec.Command(m.cliclickPath, "version")
	return cmd.Run() == nil
}

// Click clicks at the specified coordinates
func (m *MouseSimulator) Click(x, y int) error {
	if !m.IsCliclickAvailable() {
		return fmt.Errorf("cliclick not found at %s. Install with: brew install cliclick", m.cliclickPath)
	}

	cmd := exec.Command(m.cliclickPath, "c:"+strconv.Itoa(x)+","+strconv.Itoa(y))
	time.Sleep(m.delay)
	return cmd.Run()
}

// DoubleClick performs a double click
func (m *MouseSimulator) DoubleClick(x, y int) error {
	if !m.IsCliclickAvailable() {
		return fmt.Errorf("cliclick not found")
	}

	cmd := exec.Command(m.cliclickPath, "dc:"+strconv.Itoa(x)+","+strconv.Itoa(y))
	time.Sleep(m.delay)
	return cmd.Run()
}

// RightClick performs a right click
func (m *MouseSimulator) RightClick(x, y int) error {
	if !m.IsCliclickAvailable() {
		return fmt.Errorf("cliclick not found")
	}

	cmd := exec.Command(m.cliclickPath, "rc:"+strconv.Itoa(x)+","+strconv.Itoa(y))
	time.Sleep(m.delay)
	return cmd.Run()
}

// Move moves the mouse to the specified coordinates
func (m *MouseSimulator) Move(x, y int) error {
	if !m.IsCliclickAvailable() {
		return fmt.Errorf("cliclick not found")
	}

	cmd := exec.Command(m.cliclickPath, "m:"+strconv.Itoa(x)+","+strconv.Itoa(y))
	return cmd.Run()
}

// Drag performs a drag operation from one point to another
func (m *MouseSimulator) Drag(fromX, fromY, toX, toY int) error {
	if !m.IsCliclickAvailable() {
		return fmt.Errorf("cliclick not found")
	}

	cmd := exec.Command(m.cliclickPath,
		"dd:"+strconv.Itoa(fromX)+","+strconv.Itoa(fromY),
		"du:"+strconv.Itoa(toX)+","+strconv.Itoa(toY))
	time.Sleep(m.delay)
	return cmd.Run()
}

// Scroll scrolls the mouse wheel
func (m *MouseSimulator) Scroll(deltaX, deltaY int) error {
	if !m.IsCliclickAvailable() {
		return fmt.Errorf("cliclick not found")
	}

	cmd := exec.Command(m.cliclickPath,
		"sc:"+strconv.Itoa(deltaX)+","+strconv.Itoa(deltaY))
	return cmd.Run()
}

// ClickText clicks on UI element containing text (using macOS OCR fallback)
func (m *MouseSimulator) ClickText(text string) error {
	// This would require Accessibility API to find element by text
	// For now, return an error indicating this needs implementation
	return fmt.Errorf("ClickText requires Accessibility API implementation")
}
