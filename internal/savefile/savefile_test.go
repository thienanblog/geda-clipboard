package savefile

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/HugoSmits86/nativewebp"
)

func encodePNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// transparentSquare is a 4x4 image: fully transparent except one opaque red
// pixel at (0, 0).
func transparentSquare() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 4, 4))
	img.Set(0, 0, color.NRGBA{R: 255, A: 255})
	return img
}

func TestEncodeImagePNGIsUnchanged(t *testing.T) {
	src := encodePNG(t, transparentSquare())
	out, err := EncodeImage(PNG, src)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, src) {
		t.Fatal("PNG output should be the stored bytes, unchanged")
	}
}

func TestEncodeImageJPEGFlattensOnWhite(t *testing.T) {
	out, err := EncodeImage(JPEG, encodePNG(t, transparentSquare()))
	if err != nil {
		t.Fatal(err)
	}
	img, err := jpeg.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("output is not a JPEG: %v", err)
	}
	r, g, b, _ := img.At(3, 3).RGBA()
	if r>>8 < 240 || g>>8 < 240 || b>>8 < 240 {
		t.Fatalf("transparent pixel = (%d,%d,%d), want near white", r>>8, g>>8, b>>8)
	}
}

func TestEncodeImageWebPRoundTrips(t *testing.T) {
	src := transparentSquare()
	out, err := EncodeImage(WebP, encodePNG(t, src))
	if err != nil {
		t.Fatal(err)
	}
	img, err := nativewebp.Decode(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("output is not a WebP: %v", err)
	}
	if img.Bounds() != src.Bounds() {
		t.Fatalf("bounds = %v, want %v", img.Bounds(), src.Bounds())
	}
	// Lossless: the opaque pixel and a transparent one survive exactly.
	if got := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA); got != (color.NRGBA{R: 255, A: 255}) {
		t.Fatalf("pixel (0,0) = %v", got)
	}
	if _, _, _, a := img.At(2, 2).RGBA(); a != 0 {
		t.Fatalf("pixel (2,2) alpha = %d, want 0", a)
	}
}

func TestEncodeImageRejectsTextFormats(t *testing.T) {
	if _, err := EncodeImage(Text, encodePNG(t, transparentSquare())); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("err = %v, want ErrUnsupported", err)
	}
}

func TestIsSVGMarkup(t *testing.T) {
	cases := map[string]bool{
		`<svg xmlns="http://www.w3.org/2000/svg"><rect/></svg>`: true,
		"  \n<svg>\n</svg>\n": true,
		`<?xml version="1.0"?><!-- icon --><!DOCTYPE svg><svg viewBox="0 0 1 1"></svg>`: true,
		"\uFEFF<svg/>":                            true,
		`<svgfoo></svgfoo>`:                       false,
		`<div><svg></svg></div>`:                  false,
		`<svg viewBox="0 0 1 1"><path d="M0 0"/>`: false,
		`<svg/></svg>`:                            false,
		`<svg/><!-- generator note -->`:           true,
		`<svg><text>a&nbsp;b</text></svg>`:        true,
		`<svg></svg><svg></svg>`:                  false,
		`<svg viewBox="0 0 1 1">`:                 false,
		`hello <svg></svg>`:                       false,
		``:                                        false,
		`<?xml version="1.0"`:                     false,
	}
	for in, want := range cases {
		if got := IsSVGMarkup(in); got != want {
			t.Errorf("IsSVGMarkup(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestTextOptionsPutSVGFirst(t *testing.T) {
	if got := TextOptions("plain")[0].Format; got != Text {
		t.Fatalf("default for plain text = %q, want txt", got)
	}
	opts := TextOptions("<svg></svg>")
	if opts[0].Format != SVG || len(opts) != 3 {
		t.Fatalf("options for SVG markup = %+v", opts)
	}
}

func TestEncodeText(t *testing.T) {
	out, err := EncodeText(Markdown, "# Title")
	if err != nil || string(out) != "# Title" {
		t.Fatalf("markdown = %q, %v", out, err)
	}
	if _, err := EncodeText(SVG, "not svg"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("svg from plain text err = %v, want ErrUnsupported", err)
	}
	if _, err := EncodeText(PNG, "x"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("png from text err = %v, want ErrUnsupported", err)
	}
}

func TestFileName(t *testing.T) {
	at := time.Date(2026, 11, 30, 14, 32, 5, 0, time.Local)
	if got := FileName(at, Extension(JPEG)); got != "copy-that-20261130-143205.jpg" {
		t.Fatalf("FileName = %q", got)
	}
}

func TestCreateUniqueNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	first, err := CreateUnique(dir, "geda-1.png", []byte("a"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := CreateUnique(dir, "geda-1.png", []byte("b"))
	if err != nil {
		t.Fatal(err)
	}
	third, err := CreateUnique(dir, "geda-1.png", []byte("c"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"geda-1.png", "geda-1-2.png", "geda-1-3.png"}
	for idx, path := range []string{first, second, third} {
		if filepath.Base(path) != want[idx] {
			t.Fatalf("save %d wrote %q, want %q", idx+1, filepath.Base(path), want[idx])
		}
	}
	if data, _ := os.ReadFile(first); string(data) != "a" {
		t.Fatalf("first file was overwritten: %q", data)
	}
}

func TestCreateUniqueReportsMissingFolder(t *testing.T) {
	if _, err := CreateUnique(filepath.Join(t.TempDir(), "gone"), "x.txt", nil); err == nil {
		t.Fatal("expected an error for a missing folder")
	}
}
