package saturation

import (
	"image"
	"image/color"
	"testing"
)

func TestApply(t *testing.T) {
	pixels := []color.NRGBA{
		{150, 100, 50, 128},
		{90, 90, 90, 255},
		{120, 80, 40, 0},
	}
	src := image.NewNRGBA(image.Rect(0, 0, len(pixels), 1))
	for x, pixel := range pixels {
		src.SetNRGBA(x, 0, pixel)
	}
	for _, tc := range []struct {
		amount float64
		want   color.NRGBA
	}{
		{20, color.NRGBA{160, 100, 40, 128}},
		{-20, color.NRGBA{140, 100, 60, 128}},
		{0, pixels[0]},
		{200, color.NRGBA{200, 100, 0, 128}},
		{-100, color.NRGBA{100, 100, 100, 128}},
	} {
		got := Apply(src, tc.amount)
		if got.Bounds() != src.Bounds() {
			t.Fatalf("unexpected bounds %v", got.Bounds())
		}
		for x, original := range pixels {
			want := original
			if x == 0 {
				want = tc.want
			}
			if p := got.At(x, 0); p != want {
				t.Errorf("amount %g, pixel %d: got %v, want %v", tc.amount, x, p, want)
			}
			if src.NRGBAAt(x, 0) != original {
				t.Fatal("source image changed")
			}
		}
	}
}
