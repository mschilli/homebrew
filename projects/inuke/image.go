// ///////////////////////////////////////
// image.go - image handling routines
// Mike Schilli, 2021 (m@perlmeister.com)
// ///////////////////////////////////////
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/storage"
	"github.com/disintegration/imageorient"
	"github.com/disintegration/imaging"
	"github.com/nfnt/resize"
	"image"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const DspWidth = 1200
const DspHeight = 800

// Serialize background preloads with saves so stale pixels cannot be recached.
var imageCacheMu sync.Mutex

func dispDim(w, h int) (dw, dh int) {
	if w > h {
		// landscape
		return DspWidth, DspHeight
	}

	// portrait
	return DspHeight, DspWidth
}

func isImage(file fyne.URI) bool {
	ext :=
		strings.ToLower(file.Extension())

	if ext != ".jpg" && ext != ".jpeg" {
		return false
	}

	return true
}

func scaleImage(
	img image.Image) image.Image {
	dw, dh := dispDim(img.Bounds().Max.X,
		img.Bounds().Max.Y)
	return resize.Thumbnail(uint(dw),
		uint(dh), img, resize.Lanczos3)
}

func preloadImage(file fyne.URI) {
	if Cache.Contains(file) {
		return
	}
	go func() {
		imageCacheMu.Lock()
		defer imageCacheMu.Unlock()
		img, err := loadImage(file)
		if err != nil {
			log.Printf("Unabled to load %s: %v\n", file, err)
			return
		}
		Cache.Add(file, img)
	}()
}

func showImage(
	img *canvas.Image, file fyne.URI, rotation int) {
	e, ok := Cache.Get(file)
	var nimg *canvas.Image
	if ok {
		nimg = e.(*canvas.Image)
	} else {
		var err error
		nimg, err = loadImage(file)
		if err != nil {
			log.Printf("Unabled to load %s: %v\n", file, err)
			return
		}
		Cache.Add(file, nimg)
	}
	img.Image = rotateImage(nimg.Image, rotation)

	img.FillMode = canvas.ImageFillOriginal

	img.Refresh()
}

func rotateImage(img image.Image, rotation int) image.Image {
	switch rotation {
	case 1:
		return imaging.Rotate90(img)
	case 2:
		return imaging.Rotate180(img)
	case 3:
		return imaging.Rotate270(img)
	}
	return img
}

// Save the full-resolution photo via a temporary file so failed writes leave
// the original intact. JPEG encoding does not retain the original EXIF metadata.
func saveRotatedImage(filename string, rotation int) error {
	if rotation == 0 {
		return nil
	}
	filename, err := filepath.EvalSymlinks(filename)
	if err != nil {
		return err
	}
	info, err := os.Stat(filename)
	if err != nil {
		return err
	}
	source, err := os.Open(filename)
	if err != nil {
		return err
	}
	raw, _, err := imageorient.Decode(source)
	source.Close()
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(filename), ".inuke-rotation-*.jpg")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if err := tmp.Chmod(info.Mode().Perm()); err != nil {
		return err
	}
	if err := imaging.Encode(tmp, rotateImage(raw, rotation), imaging.JPEG, imaging.JPEGQuality(95)); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filename)
}

func loadImage(
	file fyne.URI) (*canvas.Image, error) {
	img := canvas.NewImageFromResource(nil)

	read, err :=
		storage.OpenFileFromURI(file)
	if err != nil {
		return nil, err
	}

	defer read.Close()
	raw, _, err := imageorient.Decode(read)
	if err != nil {
		return nil, err
	}

	img.Image = scaleImage(raw)

	return img, nil
}
