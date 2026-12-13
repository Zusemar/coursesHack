package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/skip2/go-qrcode"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

func TestCheckinPNG(t *testing.T) {
	data, err := checkinPNG("lesson-2", "001234")
	if err != nil {
		t.Fatal(err)
	}
	card, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if card.Bounds() != image.Rect(0, 0, checkinCardWidth, checkinCardHeight) {
		t.Fatalf("unexpected dimensions %v", card.Bounds())
	}

	qr, err := qrcode.Encode("itam-checkin:lesson-2:001234", qrcode.Medium, checkinQRSize)
	if err != nil {
		t.Fatal(err)
	}
	want, err := png.Decode(bytes.NewReader(qr))
	if err != nil {
		t.Fatal(err)
	}
	for y := range checkinQRSize {
		for x := range checkinQRSize {
			if color.NRGBAModel.Convert(card.At(checkinQRLeft+x, checkinQRTop+y)) != color.NRGBAModel.Convert(want.At(x, y)) {
				t.Fatalf("QR pixel differs at (%d, %d)", x, y)
			}
		}
	}

	for y := checkinQRTop + checkinQRSize; y < 550; y++ {
		for x := range checkinCardWidth {
			if color.GrayModel.Convert(card.At(x, y)) != (color.Gray{Y: 255}) {
				t.Fatal("expected a white gap below the QR")
			}
		}
	}

	// Six separate spans of ink in the digit row, including both leading zeros.
	spans := 0
	previous := false
	for x := range checkinCardWidth {
		ink := false
		for y := 615; y < 735; y++ {
			if color.GrayModel.Convert(card.At(x, y)) != (color.Gray{Y: 255}) {
				ink = true
				break
			}
		}
		if ink && !previous {
			spans++
		}
		previous = ink
	}
	if spans != 6 {
		t.Fatalf("expected six printed digits, got %d", spans)
	}
}

func TestCheckinCaptionFont(t *testing.T) {
	parsed, err := opentype.Parse(goregular.TTF)
	if err != nil {
		t.Fatal(err)
	}
	face, err := opentype.NewFace(parsed, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer face.Close()
	for _, char := range checkinCaption {
		if _, ok := face.GlyphAdvance(char); !ok {
			t.Errorf("missing glyph %q", char)
		}
	}
}
