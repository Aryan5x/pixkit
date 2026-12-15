package saturation

import (
	"image"
	"image/color"
	"math"

	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/disintegration/imaging"
)

func init() {
	const step = 20
	tools.RegisterTool(&tools.Tool{
		Runes: []rune(" + | S | - "),
		OnClickFuncs: []func(image.Image) image.Image{
			1: func(img image.Image) image.Image { return Apply(img, step) },
			9: func(img image.Image) image.Image { return Apply(img, -step) },
		},
	})
}

// Apply changes HSL saturation by a relative percentage, preserving hue and lightness.
func Apply(img image.Image, amount float64) image.Image {
	factor := max(0, 1+amount/100)
	return imaging.AdjustFunc(img, func(c color.NRGBA) color.NRGBA {
		lo := float64(min(c.R, c.G, c.B))
		hi := float64(max(c.R, c.G, c.B))
		if hi == lo || c.A == 0 {
			return c
		}

		// Limit the spread around lightness so no channel clips independently.
		light := (hi + lo) / 2
		scale := min(factor, min(light, 255-light)/(hi-light))
		adjust := func(v uint8) uint8 {
			return uint8(math.Round(light + (float64(v)-light)*scale))
		}
		return color.NRGBA{R: adjust(c.R), G: adjust(c.G), B: adjust(c.B), A: c.A}
	})
}
