package main

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"

	"github.com/skip2/go-qrcode"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	checkinCardWidth  = 640
	checkinCardHeight = 768
	checkinQRSize     = 512
	checkinQRTop      = 24
	checkinQRLeft     = (checkinCardWidth - checkinQRSize) / 2
	checkinCaption    = "Или введите код вручную"
)

func checkinPNG(session, code string) ([]byte, error) {
	qr, err := qrcode.New("itam-checkin:"+session+":"+code, qrcode.Medium)
	if err != nil {
		return nil, err
	}

	card := image.NewRGBA(image.Rect(0, 0, checkinCardWidth, checkinCardHeight))
	draw.Draw(card, card.Bounds(), image.White, image.Point{}, draw.Src)
	// Copy the entire QR image, including the generator's built-in quiet zone.
	qrBounds := image.Rect(0, 0, checkinQRSize, checkinQRSize).Add(image.Pt(checkinQRLeft, checkinQRTop))
	draw.Draw(card, qrBounds, qr.Image(checkinQRSize), image.Point{}, draw.Src)

	if err := drawCheckinText(card, checkinCaption, goregular.TTF, 34, 583); err != nil {
		return nil, err
	}
	if err := drawCheckinText(card, code, gobold.TTF, 112, 711); err != nil {
		return nil, err
	}

	var out bytes.Buffer
	if err := png.Encode(&out, card); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func drawCheckinText(card *image.RGBA, text string, ttf []byte, size float64, baseline int) error {
	parsed, err := opentype.Parse(ttf)
	if err != nil {
		return err
	}
	face, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return err
	}
	defer face.Close()

	drawer := font.Drawer{Dst: card, Src: image.Black, Face: face}
	drawer.Dot = fixed.Point26_6{
		X: (fixed.I(card.Bounds().Dx()) - drawer.MeasureString(text)) / 2,
		Y: fixed.I(baseline),
	}
	drawer.DrawString(text)
	return nil
}
