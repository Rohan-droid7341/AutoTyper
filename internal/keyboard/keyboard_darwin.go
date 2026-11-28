//go:build darwin

package keyboard

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type darwinSimulator struct {
	mu            sync.Mutex
	lastFailsafe  time.Time
	failsafeCache bool
}

func newPlatformSimulator() KeySimulator {
	return &darwinSimulator{}
}

func runAppleScript(script string) error {
	cmd := exec.Command("osascript", "-e", script)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return fmt.Errorf("osascript error: %w (%s)", err, msg)
		}
		return fmt.Errorf("osascript error: %w", err)
	}
	return nil
}

func setMacClipboard(text string) error {
	cmd := exec.Command("pbcopy")
	cmd.Stdin = strings.NewReader(text)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("pbcopy error: %w", err)
	}
	return nil
}

func (d *darwinSimulator) WriteRune(r rune) error {
	// Printable ASCII can be sent directly via System Events keystroke.
	if r >= 32 && r <= 126 {
		ch := string(r)
		ch = strings.ReplaceAll(ch, `\`, `\\`)
		ch = strings.ReplaceAll(ch, `"`, `\"`)
		return runAppleScript(fmt.Sprintf(`tell application "System Events" to keystroke "%s"`, ch))
	}

	// Non-ASCII / Unicode / emojis: paste via pbcopy + Cmd+V.
	return d.PasteText(string(r))
}

func (d *darwinSimulator) PressEnter() error {
	return runAppleScript(`tell application "System Events" to key code 36`)
}

func (d *darwinSimulator) PressTab() error {
	return runAppleScript(`tell application "System Events" to key code 48`)
}

func (d *darwinSimulator) PressBackspace() error {
	return runAppleScript(`tell application "System Events" to key code 51`)
}

func (d *darwinSimulator) PressRight() error {
	return runAppleScript(`tell application "System Events" to key code 124`)
}

func (d *darwinSimulator) PressDown() error {
	return runAppleScript(`tell application "System Events" to key code 125`)
}

func (d *darwinSimulator) PressHome() error {
	// Cmd+Left moves to the first non-whitespace / start of line in macOS editors.
	return runAppleScript(`tell application "System Events" to key code 123 using command down`)
}

func (d *darwinSimulator) PressEnd() error {
	// Cmd+Right moves to the end of the line in macOS editors.
	return runAppleScript(`tell application "System Events" to key code 124 using command down`)
}

func (d *darwinSimulator) PasteText(text string) error {
	if err := setMacClipboard(text); err != nil {
		return err
	}
	time.Sleep(20 * time.Millisecond)
	return runAppleScript(`tell application "System Events" to keystroke "v" using command down`)
}

func (d *darwinSimulator) CheckFailsafe() bool {
	d.mu.Lock()
	if time.Since(d.lastFailsafe) < 800*time.Millisecond {
		res := d.failsafeCache
		d.mu.Unlock()
		return res
	}
	d.lastFailsafe = time.Now()
	d.mu.Unlock()

	jxa := `ObjC.import('AppKit');
var p = $.NSEvent.mouseLocation;
var s = $.NSScreen.mainScreen.frame;
var w = s.size.width, h = s.size.height;
var t = 10;
var corner = (p.x <= t && p.y <= t) || (p.x >= w - t && p.y <= t) || (p.x <= t && p.y >= h - t) || (p.x >= w - t && p.y >= h - t);
corner ? "1" : "0";`

	out, err := exec.Command("osascript", "-l", "JavaScript", "-e", jxa).Output()
	triggered := err == nil && strings.TrimSpace(string(out)) == "1"

	d.mu.Lock()
	d.failsafeCache = triggered
	d.mu.Unlock()
	return triggered
}
