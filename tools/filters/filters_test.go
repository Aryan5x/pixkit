package filters

import (
	"image"
	"image/color"
	"testing"
)

func TestFilters(t *testing.T) {
	for _, size := range []image.Point{{1, 1}, {1, 3}, {3, 1}, {5, 5}} {
		src := image.NewGray(image.Rectangle{Max: size})
		x, y := size.X/2, size.Y/2
		src.SetGray(x, y, color.Gray{Y: 128})
		blurred, sharpened := Blur(src), Sharpen(src)
		for _, result := range []image.Image{blurred, sharpened} {
			if result.Bounds() != src.Bounds() {
				t.Fatalf("size %v: unexpected bounds %v", size, result.Bounds())
			}
		}
		if src.GrayAt(x, y).Y != 128 {
			t.Fatalf("size %v: source pixel changed", size)
		}
		b, _, _, _ := blurred.At(x, y).RGBA()
		s, _, _, _ := sharpened.At(x, y).RGBA()
		const original = 128 * 257
		if size == image.Pt(1, 1) {
			if b != original || s != original {
				t.Error("filters changed a single pixel")
			}
		} else if b >= original || s <= original {
			t.Errorf("size %v: expected blur < %d < sharpen, got %d and %d", size, original, b, s)
		}
	}
}
