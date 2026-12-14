package brightness

import (
	"image"
	"image/color"
	"testing"
)

func TestApplyChangesBrightness(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	img.SetNRGBA(0, 0, color.NRGBA{R: 100, G: 100, B: 100, A: 255})

	result := Apply(img, 20)
	r, _, _, _ := result.At(0, 0).RGBA()
	if r <= 100*257 {
		t.Fatalf("expected a brighter pixel, got %d", r)
	}
}
