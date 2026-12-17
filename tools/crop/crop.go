package crop

import (
	"image"

	"github.com/disintegration/imaging"
)

// NormalizeSelection converts two corner points into a canonical rectangle
// clamped to bounds. Dragging in any direction produces the same rectangle.
func NormalizeSelection(p1, p2 image.Point, bounds image.Rectangle) image.Rectangle {
	return image.Rectangle{Min: p1, Max: p2}.Canon().Intersect(bounds)
}

// Crop returns a new image cropped to rect after normalizing and clamping to
// img.Bounds(). If img is nil or the resulting rectangle is empty, img is
// returned unchanged.
func Crop(img image.Image, rect image.Rectangle) image.Image {
	if img == nil {
		return nil
	}
	clamped := rect.Canon().Intersect(img.Bounds())
	if clamped.Empty() {
		return img
	}
	return imaging.Crop(img, clamped)
}
