// ///////////////////////////////////////
// overlay.go - Drawable canvas
// Mike Schilli, 2025 (m@perlmeister.com)
// ///////////////////////////////////////
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/disintegration/imaging"
	"image"
	"image/draw"
	"strings"
)

// Keep the blur strength consistent at the displayed image size.
const blurSigma = 8.0

type Overlay struct {
	widget.BaseWidget
	con        *fyne.Container
	markers    []fyne.CanvasObject
	blur       bool
	preview    *image.NRGBA
	rect       *Rect
	inMotion   bool
	zoom       float64
	CmdPressed bool
}

func NewOverlay() *Overlay {
	over := &Overlay{}
	over.ExtendBaseWidget(over)

	over.con = container.NewWithoutLayout()
	over.rect = NewRect()

	return over
}

func (t *Overlay) Bleach() {
	t.rect.Bleach()
}

func (t *Overlay) Red() {
	t.rect.Red()
}

func (t *Overlay) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(t.con)
}

func (t *Overlay) Dragged(e *fyne.DragEvent) {
	if t.inMotion == false {
		// just started
		var rect fyne.CanvasObject = canvas.NewRectangle(t.rect.Color)
		if t.blur {
			rect = canvas.NewImageFromImage(nil)
		}
		if t.CmdPressed {
			t.markers = append(t.markers, rect)
		} else {
			for _, marker := range t.markers {
				t.con.Remove(marker)
			}
			t.markers = []fyne.CanvasObject{rect}
		}

		t.con.Add(rect)
		t.con.Refresh()

		t.inMotion = true
		t.rect.From = e.Position
		return
	}

	t.rect.To = e.Position

	pos, size := t.rect.Dims()
	t.DrawMarker(pos, size)
}

func (t *Overlay) DragEnd() {
	t.inMotion = false
}

func (t *Overlay) DrawMarker(pos fyne.Position, size fyne.Size) {
	lidx := len(t.markers) - 1
	if t.blur && t.preview != nil {
		r := &Rect{From: pos, To: pos.Add(size)}
		bounds := r.AsImage(1).Intersect(t.preview.Bounds())
		if bounds.Empty() {
			t.markers[lidx].Hide()
			return
		}
		marker := t.markers[lidx].(*canvas.Image)
		marker.Image = t.preview.SubImage(bounds)
		pos = fyne.NewPos(float32(bounds.Min.X), float32(bounds.Min.Y))
		size = fyne.NewSize(float32(bounds.Dx()), float32(bounds.Dy()))
		marker.Show()
	}
	t.markers[lidx].Resize(size)
	t.markers[lidx].Move(pos)
	t.con.Refresh()
}

func (t *Overlay) SaveBig(big image.Image, path string) error {
	dimg := imaging.Clone(big)
	var blurred *image.NRGBA
	if t.blur {
		blurred = imaging.Blur(dimg, blurSigma*t.zoom)
	}

	for _, fyRect := range t.markers {
		if !fyRect.Visible() {
			continue
		}
		rect := NewRect()
		rect.From = fyRect.Position()
		rect.To = fyne.NewPos(
			rect.From.X+fyRect.Size().Width,
			rect.From.Y+fyRect.Size().Height,
		)
		r := rect.AsImage(t.zoom)
		if t.blur {
			draw.Draw(dimg, r, blurred, r.Min, draw.Src)
		} else {
			draw.Draw(dimg, r, &image.Uniform{t.rect.Color}, r.Min, draw.Over)
		}
	}

	if strings.HasSuffix(path, ".pdf") {
		err := writePDF(dimg, path)
		if err != nil {
			return err
		}
	} else {
		err := imaging.Save(dimg, path)
		if err != nil {
			return err
		}
	}

	return nil
}

func (t *Overlay) LoadImage(path string) (image.Image, *canvas.Image) {
	var big image.Image
	var err error

	if strings.HasSuffix(path, ".pdf") {
		big, err = openPDF(path, 0)
		if err != nil {
			panic(err)
		}
	} else {
		big, err = imaging.Open(path, imaging.AutoOrientation(true))
		if err != nil {
			panic(err)
		}
	}

	shrunk := imaging.Resize(big, Width, 0, imaging.Lanczos)
	t.zoom = float64(big.Bounds().Dx()) / float64(Width)
	t.preview = nil
	if t.blur {
		t.preview = imaging.Resize(imaging.Blur(big, blurSigma*t.zoom), Width, 0, imaging.Lanczos)
	}
	for _, marker := range t.markers {
		t.con.Remove(marker)
	}
	t.markers = nil
	t.inMotion = false

	img := canvas.NewImageFromImage(shrunk)
	img.FillMode = canvas.ImageFillOriginal
	return big, img
}
