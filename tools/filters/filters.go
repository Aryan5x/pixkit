package filters

import (
	"image"

	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/disintegration/imaging"
)

func init() {
	registerButton("[ Blur ]", Blur)
	registerButton("[ Sharpen ]", Sharpen)
}

func registerButton(label string, apply func(image.Image) image.Image) {
	runes := []rune(label)
	handlers := make([]func(image.Image) image.Image, len(runes))
	for i := range handlers {
		handlers[i] = apply
	}
	tools.RegisterTool(&tools.Tool{Runes: runes, OnClickFuncs: handlers})
}

func Blur(img image.Image) image.Image {
	return imaging.Blur(img, 1.5)
}

func Sharpen(img image.Image) image.Image {
	return imaging.Sharpen(img, 1.0)
}
