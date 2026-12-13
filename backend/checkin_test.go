package main

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/skip2/go-qrcode"
)

func TestCheckinPNG(t *testing.T) {
	data, err := checkinPNG("lesson-2", "001234")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = png.Decode(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	want, err := qrcode.Encode("itam-checkin:lesson-2:001234", qrcode.Medium, 512)
	if err != nil || !bytes.Equal(data, want) {
		t.Fatal("incorrect session or lost leading zeros")
	}
}
