package grayscale

import (
	"fmt"
	"image"

	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/disintegration/imaging"
)

func init() {
	runes := []rune{'|', ' ', '󱡓', ' ', '|'}
	noOp := func() image.Image { return nil }

	handlers := map[rune]func() image.Image{
		'󱡓': func() image.Image {
			eff := imaging.Grayscale(tools.Tool_.Img)
			outPath := tools.Tool_.OutPath + "/temp/out_example." + tools.Tool_.Format
			if err := imaging.Save(eff, outPath); err != nil {
				fmt.Println("error saving:", err)
			}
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
