package main

import (
	"image"
	"image/color"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"github.com/disintegration/imaging"
)

func TestSaveBlurSelections(t *testing.T) {
	original := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			v := uint8(0)
			if (x+y)%2 == 0 {
				v = 255
			}
			original.SetNRGBA(x, y, color.NRGBA{R: v, G: v, B: v, A: 255})
		}
	}
	selections := []image.Rectangle{image.Rect(8, 8, 32, 32), image.Rect(24, 24, 48, 48), image.Rect(56, 56, 72, 72)}
	ov := &Overlay{blur: true, zoom: 2, rect: NewRect()}
	for _, r := range selections {
		marker := canvas.NewRectangle(color.White)
		marker.Move(fyne.NewPos(float32(r.Min.X)/2, float32(r.Min.Y)/2))
		marker.Resize(fyne.NewSize(float32(r.Dx())/2, float32(r.Dy())/2))
		ov.markers = append(ov.markers, marker)
	}
	filename := filepath.Join(t.TempDir(), "blur.png")
	if err := ov.SaveBig(original, filename); err != nil {
		t.Fatal(err)
	}
	saved, err := imaging.Open(filename)
	if err != nil {
		t.Fatal(err)
	}
	expectedBlur := imaging.Blur(original, 16)
	changed := false
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			point := image.Pt(x, y)
			selected := false
			for _, r := range selections {
				selected = selected || point.In(r)
			}
			want := original.NRGBAAt(x, y)
			if selected {
				want = expectedBlur.NRGBAAt(x, y)
			}
			got := color.NRGBAModel.Convert(saved.At(x, y)).(color.NRGBA)
			if got != want {
				t.Fatalf("pixel (%d,%d): got %v, want %v", x, y, got, want)
			}
			changed = changed || got != original.NRGBAAt(x, y)
		}
	}
	if !changed {
		t.Fatal("blur did not change any pixels")
	}
	if original.NRGBAAt(8, 8).R != 255 {
		t.Fatal("source image was modified")
	}
}
