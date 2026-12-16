package tui

import (
	"image"
	"time"

	"github.com/disintegration/imaging"
)

func (ir *ImageRenderer) TransitionTo(img image.Image) error {
	// A crossfade in the old rectangle would stretch the rotated image.
	if ir.img.Bounds().Size() != img.Bounds().Size() {
		if err := ir.Encoder(img); err != nil {
			return err
		}
		ir.clearKittyImageAt(ir.offsetYCells, ir.offsetXCells)
		return nil
	}
	wpx := ir.cellsW * cellW
	hpx := ir.cellsH * cellH
	oldScaled := imaging.Resize(ir.img, wpx, hpx, imaging.Lanczos)
	newScaled := imaging.Resize(img, wpx, hpx, imaging.Lanczos)

	const steps = 8
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		frame := imaging.Overlay(oldScaled, newScaled, image.Pt(0, 0), t)

		err := ir.Encoder(frame)
		if err != nil {
			return err
		}

		if err := ir.drawKittyImageFit(ir.offsetYCells, ir.offsetXCells, ir.cellsW, ir.cellsH); err != nil {
			return err
		}
		ir.screen.Show()

		time.Sleep(3 * time.Millisecond)
	}

	err := ir.Encoder(img)
	if err != nil {
		return err
	}

	return nil
}
