package grayscale

import (
	"image"
	"image/color"
	"testing"
)

func TestApplyRemovesColor(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, G: 0, B: 0, A: 255})

	result := Apply(img)
	r, g, b, _ := result.At(0, 0).RGBA()
	if r != g || g != b {
		t.Fatalf("expected equal color channels, got %d, %d, %d", r, g, b)
	}
}
