package notify

import (
	"encoding/xml"
	"reflect"
	"strings"
	"testing"
)

type parsedToast struct {
	Texts []string `xml:"visual>binding>text"`
	Audio struct {
		Src    string `xml:"src,attr"`
		Silent string `xml:"silent,attr"`
	} `xml:"audio"`
}

func parseToast(t *testing.T, doc string) parsedToast {
	t.Helper()
	var got parsedToast
	if err := xml.Unmarshal([]byte(doc), &got); err != nil {
		t.Fatalf("toast is not well-formed: %v\n%s", err, doc)
	}
	return got
}

func TestToastXMLKeepsClipboardTextAsText(t *testing.T) {
	for _, body := range []string{
		`]]></text><audio src="x"/><text>$(calc)`,
		`a < b && "c" > 'd'`,
		"tiếng Việt 🎉",
	} {
		got := parseToast(t, toastXML("Copied", body, true))
		if want := []string{"Copied", body}; !reflect.DeepEqual(got.Texts, want) {
			t.Errorf("texts = %q, want %q", got.Texts, want)
		}
	}
}

// One control character in a copy must not cost the user the notification.
func TestToastXMLReplacesCharactersXMLForbids(t *testing.T) {
	got := parseToast(t, toastXML("Copied", "a\x01b\xffc", false))
	if len(got.Texts) != 2 || strings.ContainsAny(got.Texts[1], "\x01") {
		t.Fatalf("texts = %q", got.Texts)
	}
}

func TestToastXMLSound(t *testing.T) {
	on := parseToast(t, toastXML("Copied", "", true))
	if on.Audio.Src == "" || on.Audio.Silent != "" {
		t.Errorf("sound on: audio = %+v", on.Audio)
	}
	off := parseToast(t, toastXML("Copied", "", false))
	if off.Audio.Silent != "true" || off.Audio.Src != "" {
		t.Errorf("sound off: audio = %+v", off.Audio)
	}
}
