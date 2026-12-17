package transform

import (
	"image"

	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/disintegration/imaging"
)

func init() {
	registerButton("[Rotate L]", RotateLeft)
	registerButton("[Rotate R]", RotateRight)
	registerButton("[ Flip H ]", FlipHorizontal)
	registerButton("[ Flip V ]", FlipVertical)
}

func registerButton(label string, apply func(image.Image) image.Image) {
	runes := []rune(label)
	handlers := make([]func(image.Image) image.Image, len(runes))
	for i := range handlers {
		handlers[i] = apply
	}
	tools.RegisterTool(&tools.Tool{Runes: runes, OnClickFuncs: handlers})
}

func RotateLeft(img image.Image) image.Image     { return imaging.Rotate90(img) }
func RotateRight(img image.Image) image.Image    { return imaging.Rotate270(img) }
func FlipHorizontal(img image.Image) image.Image { return imaging.FlipH(img) }
func FlipVertical(img image.Image) image.Image   { return imaging.FlipV(img) }
