package brightness

import (
	"fmt"
	"log"

	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/disintegration/imaging"
)

func init() {
	runes := []rune{' ', '', ' ', '|', ' ', '󰃠', ' ', '|', ' ', '', ' '}
	noOp := func() string { return "" }

	const brightnessStep = 20.0

	handlers := map[rune]func() string{
		// Increase brightness
		'': func() string {
			img, err := imaging.Open(tools.Tool_.Path)
			if err != nil {
				log.Fatalf("failed to open image: %v", err)
			}
			eff := imaging.AdjustBrightness(img, brightnessStep)
			outPath := tools.Tool_.OutPath + "/temp/out_example." + tools.Tool_.Format
			if err := imaging.Save(eff, outPath); err != nil {
				fmt.Println("error saving:", err)
			}
			return outPath
		},

		// Decrease brightness
		'': func() string {
			img, err := imaging.Open(tools.Tool_.Path)
			if err != nil {
				log.Fatalf("failed to open image: %v", err)
			}
			eff := imaging.AdjustBrightness(img, -brightnessStep)
			outPath := tools.Tool_.OutPath + "/temp/out_example." + tools.Tool_.Format
			if err := imaging.Save(eff, outPath); err != nil {
				fmt.Println("error saving:", err)
			}
			return outPath
		},
	}

	funcs := make([]func() string, len(runes))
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
