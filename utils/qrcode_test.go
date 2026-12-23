package utils

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func writeLogo(t *testing.T, name string, encode func(io.Writer, image.Image) error) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	for y := 0; y < 40; y++ {
		for x := 0; x < 40; x++ {
			img.Set(x, y, color.RGBA{R: 200, G: 30, B: 30, A: 255})
		}
	}
	p := filepath.Join(t.TempDir(), name)
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestGenerateQRCodeWithLogoPNGAndJPEG(t *testing.T) {
	pngLogo := writeLogo(t, "logo.png", png.Encode)
	jpgLogo := writeLogo(t, "logo.jpg", func(f io.Writer, img image.Image) error {
		return jpeg.Encode(f, img, nil)
	})

	for _, logo := range []string{pngLogo, jpgLogo} {
		data, err := GenerateQRCodeWithLogo("https://example.com/logo-test", logo, 128)
		if err != nil {
			t.Fatalf("logo %s: %v", logo, err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("decode output png: %v", err)
		}
		if img.Bounds().Dx() != 128 || img.Bounds().Dy() != 128 {
			t.Fatalf("unexpected size: %v", img.Bounds())
		}
	}
}
