// Package savefile writes clipboard history entries out as standalone files:
// images as PNG, JPEG or WebP, and text as plain text, Markdown or SVG.
//
// Captured images are always stored as PNG (the capture path converts every
// clipboard image flavour to PNG), so PNG output is the stored bytes written
// unchanged and every other image format is a conversion from them.
//
// The platform half of the package -- the save panel, revealing a saved file
// and remembering access to a chosen folder -- lives in the _darwin and
// _windows files behind build constraints.
package savefile

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/HugoSmits86/nativewebp"
)

// Format names one output a history entry can be saved as.
type Format string

const (
	PNG      Format = "png"
	JPEG     Format = "jpeg"
	WebP     Format = "webp"
	Text     Format = "txt"
	Markdown Format = "md"
	SVG      Format = "svg"
)

// jpegQuality is fixed rather than a preference: 90 keeps screenshots of text
// legible while still producing a file far smaller than the PNG.
const jpegQuality = 90

// ErrUnsupported is returned for a format that does not apply to an entry,
// such as JPEG for a text entry or SVG for text that is not SVG markup.
var ErrUnsupported = errors.New("format not supported for this entry")

// Option is one output offered for an entry. The first option in a list is the
// default, used by the keyboard shortcut.
type Option struct {
	Format    Format `json:"format"`
	Label     string `json:"label"`
	Extension string `json:"extension"`
	// Original marks the output that is the stored bytes written unchanged, so
	// the UI can show that saving it needs no conversion.
	Original bool `json:"original"`
}

// ImageOptions lists the outputs for an image entry, PNG first.
func ImageOptions() []Option {
	return []Option{
		{Format: PNG, Label: "PNG", Extension: Extension(PNG), Original: true},
		{Format: JPEG, Label: "JPEG", Extension: Extension(JPEG)},
		{Format: WebP, Label: "WebP", Extension: Extension(WebP)},
	}
}

// TextOptions lists the outputs for a text entry. Text that is SVG markup
// offers SVG first, because that is almost certainly why it is being saved.
func TextOptions(text string) []Option {
	opts := []Option{
		{Format: Text, Label: "Plain text", Extension: Extension(Text), Original: true},
		{Format: Markdown, Label: "Markdown", Extension: Extension(Markdown), Original: true},
	}
	if IsSVGMarkup(text) {
		svg := Option{Format: SVG, Label: "SVG image", Extension: Extension(SVG), Original: true}
		opts = append([]Option{svg}, opts...)
	}
	return opts
}

// Extension returns the file extension for a format, without the dot.
func Extension(f Format) string {
	if f == JPEG {
		return "jpg"
	}
	return string(f)
}

// IsSVGMarkup reports whether text is a standalone SVG document: well-formed
// XML with a single <svg> root, optionally surrounded by an XML declaration,
// comments, processing instructions or a doctype. Anything looser would offer
// .svg for HTML that merely contains an inline icon, or for a fragment cut off
// mid-document, and no image viewer could open the file.
func IsSVGMarkup(text string) bool {
	// Most text is not markup at all; skip the parser for it.
	if !strings.Contains(text, "<svg") {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(strings.TrimPrefix(text, "\uFEFF")))
	decoder.Strict = true
	// Hand-written SVG often uses HTML entities such as &nbsp; in <text>.
	decoder.Entity = xml.HTMLEntity
	depth := 0
	sawRoot := false
	for {
		tok, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return sawRoot && depth == 0
		}
		if err != nil {
			return false
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if depth == 0 {
				if sawRoot || t.Name.Local != "svg" {
					return false
				}
				sawRoot = true
			}
			depth++
		case xml.EndElement:
			depth--
		case xml.CharData:
			if depth == 0 && len(bytes.TrimSpace(t)) > 0 {
				return false
			}
		}
	}
}

// EncodeImage converts a stored PNG to the requested image format. PNG is
// returned unchanged, so saving the original never re-encodes it.
func EncodeImage(f Format, pngBytes []byte) ([]byte, error) {
	switch f {
	case PNG:
		return pngBytes, nil
	case JPEG, WebP:
	default:
		return nil, ErrUnsupported
	}

	src, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}

	var buf bytes.Buffer
	if f == JPEG {
		// JPEG has no alpha channel. Without flattening, the encoder drops alpha
		// and transparent pixels come out as whatever colour they stored --
		// usually black, which turns a transparent screenshot into a black box.
		if err := jpeg.Encode(&buf, flatten(src), &jpeg.Options{Quality: jpegQuality}); err != nil {
			return nil, fmt.Errorf("encode jpeg: %w", err)
		}
		return buf.Bytes(), nil
	}
	if err := nativewebp.Encode(&buf, src, nil); err != nil {
		return nil, fmt.Errorf("encode webp: %w", err)
	}
	return buf.Bytes(), nil
}

// flatten composites an image over white.
func flatten(src image.Image) image.Image {
	b := src.Bounds()
	dst := image.NewRGBA(b)
	draw.Draw(dst, b, image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(dst, b, src, b.Min, draw.Over)
	return dst
}

// EncodeText returns the bytes to write for a text entry. Text, Markdown and
// SVG all hold the stored characters unchanged: the history keeps plain text
// only, so the format chooses the extension rather than converting anything.
func EncodeText(f Format, text string) ([]byte, error) {
	switch f {
	case Text, Markdown:
		return []byte(text), nil
	case SVG:
		if !IsSVGMarkup(text) {
			return nil, ErrUnsupported
		}
		return []byte(text), nil
	default:
		return nil, ErrUnsupported
	}
}

// FileNamePrefix starts every saved file name. SAVED_FILE_PREFIX in
// frontend/src/lib/brand.ts previews the same name before the save, and a
// root-package test keeps the two equal.
const FileNamePrefix = "copy-that-"

// FileName returns the default name for a file saved at t, such as
// "copy-that-20261130-143205.png". The timestamp keeps names unique across saves
// and sorts them chronologically in a folder listing.
func FileName(t time.Time, ext string) string {
	return FileNamePrefix + t.Format("20060102-150405") + "." + ext
}

// maxSuffix bounds the search for a free name. Reaching it means something
// other than a burst of saves is occupying the names, so failing is better
// than looping.
const maxSuffix = 999

// CreateUnique writes data to name inside dir without replacing an existing
// file: if name is taken it tries "name-2.ext", "name-3.ext" and so on. It
// returns the path written. Creation is exclusive, so two saves in the same
// second can never overwrite each other.
func CreateUnique(dir, name string, data []byte) (string, error) {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for n := 1; n <= maxSuffix; n++ {
		candidate := name
		if n > 1 {
			candidate = base + "-" + strconv.Itoa(n) + ext
		}
		path := filepath.Join(dir, candidate)
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if _, err := f.Write(data); err != nil {
			f.Close()
			os.Remove(path)
			return "", err
		}
		if err := f.Close(); err != nil {
			os.Remove(path)
			return "", err
		}
		return path, nil
	}
	return "", fmt.Errorf("no free file name for %s in %s", name, dir)
}

// WriteChosen writes data to a path the user picked in a save panel. The panel
// has already asked about replacing an existing file. It writes in place
// rather than through a temporary sibling: a sandboxed app is granted the
// chosen file only, not the folder around it.
func WriteChosen(path string, data []byte) error {
	return os.WriteFile(path, data, 0o644)
}

// ChoosePath shows the system save panel with defaultName filled in and only
// files with extension ext allowed. It returns the chosen path, or "" when the
// user cancels. Callers hide the popup first: the panel is a standalone window
// rather than a sheet, because the popup is hidden while it is open.
func ChoosePath(title, defaultName, ext string) (string, error) {
	return choosePath(title, defaultName, ext)
}

// Reveal shows a saved file selected in Finder or Explorer.
func Reveal(path string) error { return reveal(path) }

// FolderBookmark returns an opaque token that restores write access to a
// folder the user picked, across launches. It returns "" where the platform
// needs no such token.
func FolderBookmark(path string) (string, error) { return folderBookmark(path) }
