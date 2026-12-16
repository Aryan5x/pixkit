package filters

import (
	"image"

	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/disintegration/imaging"
)

func init() {
	tools.RegisterButton("[ Blur ]", Blur)
	tools.RegisterButton("[ Sharpen ]", Sharpen)
}

func Blur(img image.Image) image.Image {
	return imaging.Blur(img, 1.5)
}

func Sharpen(img image.Image) image.Image {
	return imaging.Sharpen(img, 1.0)
}
