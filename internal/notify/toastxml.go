package notify

import (
	"encoding/xml"
	"strings"
)

// toastXML renders the document the Windows Runtime turns into a toast. It has
// no build tag so the escaping can be tested on every platform.
//
// The text comes from the clipboard, so it is untrusted. go-toast's own
// template puts it in a CDATA section unescaped, where a copied "]]>" ends the
// section early and the rest is read as markup. EscapeText also replaces
// characters XML does not allow, which would otherwise make the whole toast
// fail to load.
func toastXML(title, body string, sound bool) string {
	var b strings.Builder
	b.WriteString(`<toast activationType="foreground" duration="short"><visual><binding template="ToastGeneric">`)
	for _, text := range []string{title, body} {
		if text == "" {
			continue
		}
		b.WriteString("<text>")
		// A strings.Builder never returns a write error.
		_ = xml.EscapeText(&b, []byte(text))
		b.WriteString("</text>")
	}
	b.WriteString("</binding></visual>")
	if sound {
		b.WriteString(`<audio src="ms-winsoundevent:Notification.Default"/>`)
	} else {
		b.WriteString(`<audio silent="true"/>`)
	}
	b.WriteString("</toast>")
	return b.String()
}
