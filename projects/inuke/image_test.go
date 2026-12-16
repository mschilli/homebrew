package main

import (
	"bytes"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/disintegration/imaging"
)

func TestSaveRotatedImage(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "photo.jpg")
	src := image.NewNRGBA(image.Rect(0, 0, 1600, 900))
	for y := 0; y < 900; y++ {
		for x := 0; x < 1600; x++ {
			if x < 800 {
				src.SetNRGBA(x, y, color.NRGBA{R: 255, A: 255})
			} else {
				src.SetNRGBA(x, y, color.NRGBA{B: 255, A: 255})
			}
		}
	}
	if err := imaging.Save(src, filename); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filename, 0640); err != nil {
		t.Fatal(err)
	}
	if err := saveRotatedImage(filename, 1); err != nil {
		t.Fatal(err)
	}
	got, err := imaging.Open(filename)
	if err != nil {
		t.Fatal(err)
	}
	if got.Bounds().Dx() != 900 || got.Bounds().Dy() != 1600 {
		t.Fatalf("full-resolution dimensions lost: %v", got.Bounds())
	}
	r, _, b, _ := got.At(450, 100).RGBA()
	if b <= r {
		t.Fatal("expected blue at top after counterclockwise rotation")
	}
	r, _, b, _ = got.At(450, 1500).RGBA()
	if r <= b {
		t.Fatal("expected red at bottom after counterclockwise rotation")
	}
	info, err := os.Stat(filename)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0640 {
		t.Fatalf("permissions changed: %v", info.Mode())
	}
	before, _ := os.ReadFile(filename)
	if err := saveRotatedImage(filename, 0); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filename)
	if !bytes.Equal(before, after) {
		t.Fatal("saving without a pending rotation changed the file")
	}
}

func TestSaveRotatedImageInvalidSource(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "invalid.jpg")
	original := []byte("invalid JPEG")
	if err := os.WriteFile(filename, original, 0600); err != nil {
		t.Fatal(err)
	}
	if err := saveRotatedImage(filename, 1); err == nil {
		t.Fatal("expected a decode error")
	}
	got, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, original) {
		t.Fatal("failed save changed the original")
	}
}
