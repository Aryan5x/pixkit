package tui

import (
	"image"
	"time"

	"github.com/disintegration/imaging"
)

func (ir *ImageRenderer) TransitionTo(img image.Image, format string) error {
	ir.undoState = append(ir.undoState, ir.img)

	wpx := ir.cellsW * cellW
	hpx := ir.cellsH * cellH
	oldScaled := imaging.Resize(ir.img, wpx, hpx, imaging.Lanczos)
	newScaled := imaging.Resize(img, wpx, hpx, imaging.Lanczos)

	const steps = 8
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		frame := imaging.Overlay(oldScaled, newScaled, image.Pt(0, 0), t)

		err := ir.Encoder(frame, format)
		if err != nil {
			return err
		}

		if err := ir.drawKittyImageFit(ir.offsetYCells, ir.offsetXCells, ir.cellsW, ir.cellsH, false); err != nil {
			return err
		}
		ir.screen.Show()

		time.Sleep(3 * time.Millisecond)
	}
	ir.img = img

	err := ir.Encoder(newScaled, format)
	if err != nil {
		return err
	}

	return nil
}
