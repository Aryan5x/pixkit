package brightness

import (
	"image"

	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/disintegration/imaging"
)

func init() {
	runes := []rune{' ', '', ' ', '|', ' ', '󰃠', ' ', '|', ' ', '', ' '}
	noOp := func(image.Image) image.Image { return nil }

	const brightnessStep = 20.0

	apply := func(amount float64) func(image.Image) image.Image {
		return func(img image.Image) image.Image {
			return Apply(img, amount)
		}
	}
	handlers := map[rune]func(image.Image) image.Image{
		'': apply(brightnessStep),
		'': apply(-brightnessStep),
	}

	funcs := make([]func(image.Image) image.Image, len(runes))
	for i, r := range runes {
		if h, found := handlers[r]; found {
			funcs[i] = h
		} else {
			funcs[i] = noOp
		}
	}

	tools.RegisterTool(&tools.Tool{
		Runes:        runes,
		OnClickFuncs: funcs,
	})
}

func Apply(img image.Image, amount float64) image.Image {
	return imaging.AdjustBrightness(img, amount)
}
