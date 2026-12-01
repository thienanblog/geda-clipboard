package main

import (
	"encoding/json"
	"os"
	"regexp"
	"testing"

	"geda-clipboard/internal/savefile"
)

// The product name is spelled out in several places that cannot import one
// another: Go, the frontend bundle, wails.json (which names the .app bundle
// and CFBundleName) and the Windows notifier. A rename that misses one ships
// a bundle, a menu bar and a notification that disagree, and App Review
// rejects a device name that does not match the store listing.
func TestBrandNamesAgree(t *testing.T) {
	raw, err := os.ReadFile("frontend/src/lib/brand.ts")
	if err != nil {
		t.Fatalf("read brand.ts: %v", err)
	}
	tsConst := func(name string) string {
		m := regexp.MustCompile(`export const ` + name + ` = '([^']*)'`).FindSubmatch(raw)
		if m == nil {
			t.Fatalf("brand.ts does not declare %s", name)
		}
		return string(m[1])
	}
	if got := tsConst("APP_NAME"); got != appName {
		t.Errorf("APP_NAME = %q, appName = %q", got, appName)
	}
	// The row menu previews the file name before Go writes it.
	if got := tsConst("SAVED_FILE_PREFIX"); got != savefile.FileNamePrefix {
		t.Errorf("SAVED_FILE_PREFIX = %q, savefile.FileNamePrefix = %q", got, savefile.FileNamePrefix)
	}

	rawConfig, err := os.ReadFile("wails.json")
	if err != nil {
		t.Fatalf("read wails.json: %v", err)
	}
	var config struct {
		Name string `json:"name"`
		Info struct {
			ProductName string `json:"productName"`
		} `json:"info"`
	}
	if err := json.Unmarshal(rawConfig, &config); err != nil {
		t.Fatalf("parse wails.json: %v", err)
	}
	if config.Name != appName || config.Info.ProductName != appName {
		t.Errorf("wails.json name = %q, productName = %q, want both %q", config.Name, config.Info.ProductName, appName)
	}

	notifier, err := os.ReadFile("internal/notify/notify_windows.go")
	if err != nil {
		t.Fatalf("read notify_windows.go: %v", err)
	}
	if !regexp.MustCompile(`const appID = "` + regexp.QuoteMeta(appName) + `"`).Match(notifier) {
		t.Errorf("internal/notify/notify_windows.go appID does not match appName %q", appName)
	}
}
