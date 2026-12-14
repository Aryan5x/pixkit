package grayscale

import (
	"image"

	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/disintegration/imaging"
)

func init() {
	runes := []rune{'|', ' ', '󱡓', ' ', '|'}
	noOp := func() image.Image { return nil }

	handlers := map[rune]func() image.Image{
		'󱡓': func() image.Image {
			eff := Apply(tools.Tool_.Img)
			tools.Tool_.Img = eff
			return eff
		},
	}

	funcs := make([]func() image.Image, len(runes))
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

func Apply(img image.Image) image.Image {
	return imaging.Grayscale(img)
}
