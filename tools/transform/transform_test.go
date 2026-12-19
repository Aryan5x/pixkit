package transform

import (
	"image"
	"image/color"
	"testing"
)

func TestTransforms(t *testing.T) {
	// The source rows are 1 2 3 and 4 5 6.
	src := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	for i := range 6 {
		src.SetNRGBA(i%3, i/3, color.NRGBA{R: uint8(i + 1), A: 128})
	}
	for _, tc := range []struct {
		name  string
		apply func(image.Image) image.Image
		width int
		want  [6]uint8
	}{
		{"left", RotateLeft, 2, [6]uint8{3, 6, 2, 5, 1, 4}},
		{"right", RotateRight, 2, [6]uint8{4, 1, 5, 2, 6, 3}},
		{"horizontal", FlipHorizontal, 3, [6]uint8{3, 2, 1, 6, 5, 4}},
		{"vertical", FlipVertical, 3, [6]uint8{4, 5, 6, 1, 2, 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.apply(src)
			if got.Bounds() != image.Rect(0, 0, tc.width, 6/tc.width) {
				t.Fatalf("unexpected bounds %v", got.Bounds())
			}
			for i, r := range tc.want {
				x, y := i%tc.width, i/tc.width
				if p := got.At(x, y); p != (color.NRGBA{R: r, A: 128}) {
					t.Errorf("pixel (%d,%d): got %v, want red %d and alpha 128", x, y, p, r)
				}
			}
		})
	}
}
