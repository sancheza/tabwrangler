//go:build darwin

// Package browser provides cross-platform window activation and host automation utilities.
package browser

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/sancheza/tabwrangler/core/types"
)

// ActivateBrowserApplication raises the specified browser application to the very front on macOS,
// ensuring it appears in front of the terminal window.
func ActivateBrowserApplication(b types.BrowserType) {
	activate(b, "")
}

// activateWindow raises the browser window whose title contains titleHint, so macOS shows the
// window (and its Desktop) that holds the focused tab. An empty or unmatched hint raises the
// application's own choice of window.
func activateWindow(b types.BrowserType, titleHint string) {
	activate(b, titleHint)
}

// appleScriptString quotes s as an AppleScript string literal. Control characters become spaces.
func appleScriptString(s string) string {
	var sb strings.Builder
	sb.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '\\' || r == '"':
			sb.WriteByte('\\')
			sb.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			sb.WriteByte(' ')
		default:
			sb.WriteRune(r)
		}
	}
	sb.WriteByte('"')
	return sb.String()
}

func activate(b types.BrowserType, titleHint string) {
	if os.Getenv("CI") != "" {
		return
	}

	var appName string
	switch b {
	case types.BrowserFirefox:
		appName = "Firefox"
	case types.BrowserChrome:
		appName = "Google Chrome"
	case types.BrowserSafari:
		appName = "Safari"
	default:
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// "tell application ... to activate" returns success but leaves the terminal in front
	// when the call comes from a terminal. Setting the process's frontmost flag raises it.
	// Raising the window that holds the tab first makes macOS show that window's Desktop.
	hint := strings.TrimSpace(titleHint)
	raise := ""
	if hint != "" {
		raise = `
        repeat with w in windows
            if name of w contains ` + appleScriptString(hint) + ` then
                perform action "AXRaise" of w
                exit repeat
            end if
        end repeat`
	}
	script := `
tell application "System Events"
    if exists application process "` + appName + `" then
        tell application process "` + appName + `"` + raise + `
            set frontmost to true
        end tell
    end if
end tell
`
	start := time.Now()
	out, err := exec.CommandContext(ctx, "osascript", "-e", script).CombinedOutput()
	Debug("activate %s: osascript finished in %dms, output=%q, error=%v", b, time.Since(start).Milliseconds(), string(out), err)
}
