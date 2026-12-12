//go:build windows

package notify

import (
	"fmt"
	"strings"

	"git.sr.ht/~jackmordaunt/go-toast/wintoast"
)

// appID is the name Windows shows on each toast. Keep it in step with
// appName in the root package, which this package cannot import.
const appID = "Copy That"

func requestPermission() {
	// Windows toasts need no per-app permission grant.
}

func permission() Status { return StatusUnknown }

func openSettings() error {
	// Notifications are configured per-app under Settings > System >
	// Notifications; there is no reliable deep link, so this is a no-op and the
	// UI never offers the button (permission() never reports denied).
	return nil
}

func send(n Notification) error {
	// Windows toasts have a single body, so fold the subtitle in.
	body := n.Body
	if n.Subtitle != "" {
		if body == "" {
			body = n.Subtitle
		} else {
			body = n.Subtitle + " — " + body
		}
	}

	title := n.Title
	if title == "" {
		title = appID
	}

	if err := wintoast.SetAppData(wintoast.AppData{AppID: appID}); err != nil {
		return fmt.Errorf("register toast app: %w", err)
	}
	// Push is called without wintoast.PowershellFallback on purpose. That
	// fallback pastes the toast into a PowerShell string that expands $(...),
	// so copied text could run as a command. A missed notification is the
	// better failure.
	doc := toastXML(title, strings.TrimSpace(body), n.Sound)
	if err := wintoast.Push(doc); err == nil {
		return nil
	}
	// wintoast reports an error the first time it runs on a thread where COM is
	// already initialised, although the runtime is usable from then on. An
	// error means nothing was shown, so a second attempt cannot duplicate it.
	return wintoast.Push(doc)
}
