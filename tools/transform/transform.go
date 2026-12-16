package transform

import (
	"image"

	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/disintegration/imaging"
)

func init() {
	tools.RegisterButton("[Rotate L]", RotateLeft)
	tools.RegisterButton("[Rotate R]", RotateRight)
	tools.RegisterButton("[ Flip H ]", FlipHorizontal)
	tools.RegisterButton("[ Flip V ]", FlipVertical)
}

func RotateLeft(img image.Image) image.Image     { return imaging.Rotate90(img) }
func RotateRight(img image.Image) image.Image    { return imaging.Rotate270(img) }
func FlipHorizontal(img image.Image) image.Image { return imaging.FlipH(img) }
func FlipVertical(img image.Image) image.Image   { return imaging.FlipV(img) }
