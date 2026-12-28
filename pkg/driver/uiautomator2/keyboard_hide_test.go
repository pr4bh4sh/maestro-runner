package uiautomator2

import (
	"errors"
	"strings"
	"testing"

	"github.com/devicelab-dev/maestro-runner/pkg/core"
	"github.com/devicelab-dev/maestro-runner/pkg/flow"
	"github.com/devicelab-dev/maestro-runner/pkg/uiautomator2"
)

// dumpsys output fragments for the keyboard-visibility check.
const (
	kbShownDumpsys  = `mFrame=[0,1584][1080,2400]`
	kbHiddenDumpsys = `mInputShown=false`
)

// closureShell returns whatever its fn produces — lets a test make the
// keyboard-visibility dumpsys depend on what the driver has done so far.
type closureShell struct {
	fn       func(cmd string) (string, error)
	commands []string
}

func (s *closureShell) Shell(cmd string) (string, error) {
	s.commands = append(s.commands, cmd)
	return s.fn(cmd)
}

// TestHideKeyboard_AppiumNoOp_FallsBackToBack is the #42 regression for the
// uiautomator2 driver: on devices where Appium's hide_keyboard is a no-op (e.g.
// Samsung), the keyboard stays up after HideKeyboard() returns success. The
// driver must verify via dumpsys and fall back to KEYCODE_BACK, which closes the
// IME. Here the keyboard is modeled as closing only once BACK is pressed.
func TestHideKeyboard_AppiumNoOp_FallsBackToBack(t *testing.T) {
	client := &MockUIA2Client{}
	shell := &closureShell{fn: func(string) (string, error) {
		// Keyboard stays shown until a BACK key is pressed (Appium call is a no-op).
		for _, kc := range client.pressKeyCalls {
			if kc == uiautomator2.KeyCodeBack {
				return kbHiddenDumpsys, nil
			}
		}
		return kbShownDumpsys, nil
	}}
	d := New(client, &core.PlatformInfo{ScreenWidth: 1080, ScreenHeight: 2400}, shell)

	result := d.hideKeyboard(&flow.HideKeyboardStep{})
	if !result.Success {
		t.Fatalf("expected success, got %v", result.Error)
	}
	if client.hideKeyboardCalls != 1 {
		t.Errorf("expected Appium HideKeyboard tried once, got %d", client.hideKeyboardCalls)
	}
	backs := 0
	for _, kc := range client.pressKeyCalls {
		if kc == uiautomator2.KeyCodeBack {
			backs++
		}
	}
	if backs != 1 {
		t.Errorf("expected exactly one BACK fallback, got %d (keyCalls=%v)", backs, client.pressKeyCalls)
	}
}

// TestHideKeyboard_AppiumWorks_NoStrayBack verifies that when Appium's call
// actually closes the keyboard, the driver does NOT press BACK — so it can't
// trigger the stray back-navigation that was reported on the devicelab driver.
func TestHideKeyboard_AppiumWorks_NoStrayBack(t *testing.T) {
	client := &MockUIA2Client{}
	shell := &closureShell{fn: func(string) (string, error) {
		// Keyboard closes as soon as Appium's hide_keyboard is called.
		if client.hideKeyboardCalls > 0 {
			return kbHiddenDumpsys, nil
		}
		return kbShownDumpsys, nil
	}}
	d := New(client, &core.PlatformInfo{ScreenWidth: 1080, ScreenHeight: 2400}, shell)

	result := d.hideKeyboard(&flow.HideKeyboardStep{})
	if !result.Success {
		t.Fatalf("expected success, got %v", result.Error)
	}
	if client.hideKeyboardCalls != 1 {
		t.Errorf("expected Appium HideKeyboard called once, got %d", client.hideKeyboardCalls)
	}
	if len(client.pressKeyCalls) != 0 {
		t.Errorf("expected NO key-event fallback (no stray BACK), got %v", client.pressKeyCalls)
	}
}

// TestHideKeyboard_NotVisible_NoOp verifies that when the keyboard isn't shown,
// the driver does nothing — no Appium call, no BACK — so a hideKeyboard step on
// a screen with no keyboard can never navigate back.
func TestHideKeyboard_NotVisible_NoOp(t *testing.T) {
	client := &MockUIA2Client{}
	shell := &closureShell{fn: func(string) (string, error) { return kbHiddenDumpsys, nil }}
	d := New(client, &core.PlatformInfo{ScreenWidth: 1080, ScreenHeight: 2400}, shell)

	result := d.hideKeyboard(&flow.HideKeyboardStep{})
	if !result.Success {
		t.Fatalf("expected success, got %v", result.Error)
	}
	if client.hideKeyboardCalls != 0 {
		t.Errorf("expected no Appium call when keyboard already hidden, got %d", client.hideKeyboardCalls)
	}
	if len(client.pressKeyCalls) != 0 {
		t.Errorf("expected no key events when keyboard already hidden, got %v", client.pressKeyCalls)
	}
	if len(shell.commands) < 2 {
		t.Errorf("expected hidden confirmed by a second read, got %d reads", len(shell.commands))
	}
}

// errHideKeyboard404 is what Appium answers when it thinks no keyboard is shown.
var errHideKeyboard404 = errors.New("HTTP 404: Soft keyboard not present, cannot hide keyboard")

// keyboardSequenceShell replays reads in order (repeating the last) until BACK is
// pressed, after which the keyboard reads hidden.
func keyboardSequenceShell(client *MockUIA2Client, reads ...string) *closureShell {
	n := 0
	return &closureShell{fn: func(string) (string, error) {
		for _, kc := range client.pressKeyCalls {
			if kc == uiautomator2.KeyCodeBack {
				return kbHiddenDumpsys, nil
			}
		}
		out := reads[min(n, len(reads)-1)]
		n++
		return out, nil
	}}
}

func backPresses(client *MockUIA2Client) int {
	backs := 0
	for _, kc := range client.pressKeyCalls {
		if kc == uiautomator2.KeyCodeBack {
			backs++
		}
	}
	return backs
}

// A read taken while the keyboard is still coming up says hidden, and so does
// Appium's 404. Neither may stand alone: the next read sees the keyboard, so the
// driver must fall back to BACK instead of leaving it over the next target.
func TestHideKeyboard_HiddenThenVisible_SendsBack(t *testing.T) {
	client := &MockUIA2Client{hideKeyboardErr: errHideKeyboard404}
	shell := keyboardSequenceShell(client, kbHiddenDumpsys, kbShownDumpsys, kbHiddenDumpsys, kbShownDumpsys)
	d := New(client, &core.PlatformInfo{ScreenWidth: 1080, ScreenHeight: 2400}, shell)

	result := d.hideKeyboard(&flow.HideKeyboardStep{})
	if !result.Success {
		t.Fatalf("expected success, got %v", result.Error)
	}
	if client.hideKeyboardCalls != 1 {
		t.Errorf("expected Appium HideKeyboard tried once, got %d", client.hideKeyboardCalls)
	}
	if backs := backPresses(client); backs != 1 {
		t.Errorf("expected exactly one BACK, got %d (keyCalls=%v)", backs, client.pressKeyCalls)
	}
	if result.Message != "Keyboard hidden (via back key)" {
		t.Errorf("unexpected message %q", result.Message)
	}
}

// Appium answers 404 while the keyboard is plainly up: BACK closes it.
func TestHideKeyboard_Appium404KeyboardVisible_SendsBack(t *testing.T) {
	client := &MockUIA2Client{hideKeyboardErr: errHideKeyboard404}
	shell := keyboardSequenceShell(client, kbShownDumpsys)
	d := New(client, &core.PlatformInfo{ScreenWidth: 1080, ScreenHeight: 2400}, shell)

	result := d.hideKeyboard(&flow.HideKeyboardStep{})
	if !result.Success {
		t.Fatalf("expected success, got %v", result.Error)
	}
	if backs := backPresses(client); backs != 1 {
		t.Errorf("expected exactly one BACK, got %d (keyCalls=%v)", backs, client.pressKeyCalls)
	}
}

// An explicit strategy uses only that one mechanism, and fails when the
// keyboard stays open.
func TestHideKeyboard_Strategy(t *testing.T) {
	const esc, back = "input keyevent 111", "input keyevent 4"
	for name, tc := range map[string]struct {
		strategy string
		closesOn string // "appium" or a key command; empty never closes
		hidden   bool
		wantOK   bool
		wantSent string // everything sent to close the keyboard
		wantMsg  string
	}{
		"appium":                 {strategy: "appium", closesOn: "appium", wantOK: true, wantSent: "appium", wantMsg: "via Appium"},
		"appium, keyboard stays": {strategy: "appium", closesOn: back, wantSent: "appium", wantMsg: "Appium endpoint failed"},
		"escape":                 {strategy: "escape", closesOn: esc, wantOK: true, wantSent: esc, wantMsg: "via KEYCODE_ESCAPE"},
		"esc, any case":          {strategy: " ESC ", closesOn: esc, wantOK: true, wantSent: esc, wantMsg: "via KEYCODE_ESCAPE"},
		"escape, keyboard stays": {strategy: "escape", closesOn: back, wantSent: esc, wantMsg: "KEYCODE_ESCAPE failed"},
		"back":                   {strategy: "back", closesOn: back, wantOK: true, wantSent: back, wantMsg: "via BACK"},
		"back, keyboard stays":   {strategy: "back", closesOn: esc, wantSent: back, wantMsg: "BACK key failed"},
		"unknown":                {strategy: "swipe", closesOn: back, wantMsg: `Unknown hideKeyboard strategy: "swipe"`},
		"back, no keyboard":      {strategy: "back", hidden: true, wantOK: true, wantMsg: "Keyboard not visible"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel() // a keyboard that stays open takes the full wait
			client := &MockUIA2Client{}
			var sent []string
			shell := &closureShell{fn: func(cmd string) (string, error) {
				if strings.HasPrefix(cmd, "input keyevent") {
					sent = append(sent, cmd)
					return "", nil
				}
				if tc.hidden || (tc.closesOn == "appium" && client.hideKeyboardCalls > 0) || (len(sent) > 0 && sent[0] == tc.closesOn) {
					return kbHiddenDumpsys, nil
				}
				return kbShownDumpsys, nil
			}}
			d := New(client, &core.PlatformInfo{ScreenWidth: 1080, ScreenHeight: 2400}, shell)

			res := d.Execute(&flow.HideKeyboardStep{Strategy: tc.strategy})
			if res.Success != tc.wantOK || !strings.Contains(res.Message, tc.wantMsg) {
				t.Errorf("success=%v message %q, want %v and %q", res.Success, res.Message, tc.wantOK, tc.wantMsg)
			}
			for range client.hideKeyboardCalls {
				sent = append(sent, "appium")
			}
			if got := strings.Join(sent, ", "); got != tc.wantSent || len(client.pressKeyCalls) != 0 {
				t.Errorf("sent %q and keys %v, want only %q", got, client.pressKeyCalls, tc.wantSent)
			}
		})
	}
}

// Extended orientations write user_rotation and then wait for `dumpsys
// display` to report the rotation, so the next hierarchy read is not taken
// mid-turn. Here the display turns on the second look.
func TestSetOrientation_WaitsForDisplayToReportRotation(t *testing.T) {
	dumps := 0
	shell := &closureShell{fn: func(cmd string) (string, error) {
		if cmd == "dumpsys display" {
			dumps++
			if dumps == 1 {
				return "mCurrentOrientation=0", nil
			}
			return "mCurrentOrientation=1", nil
		}
		return "", nil
	}}
	d := New(&MockUIA2Client{}, &core.PlatformInfo{ScreenWidth: 1080, ScreenHeight: 2400}, shell)

	result := d.setOrientation(&flow.SetOrientationStep{Orientation: "LANDSCAPE_LEFT"})
	if !result.Success {
		t.Fatalf("expected success, got %v", result.Error)
	}
	if dumps != 2 {
		t.Errorf("expected the display to be read until it reported rotation 1, read %d times", dumps)
	}
	var wroteRotation bool
	for _, c := range shell.commands {
		if c == "settings put system user_rotation 1" {
			wroteRotation = true
		}
	}
	if !wroteRotation {
		t.Errorf("user_rotation 1 was not written; commands: %v", shell.commands)
	}
	if strings.Contains(result.Message, "still reports") {
		t.Errorf("a display that turned should not be reported as stuck: %q", result.Message)
	}
}
