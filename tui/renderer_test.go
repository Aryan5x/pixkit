package tui

import (
	"path/filepath"
	"testing"
)

func TestGetImageSupportsFixtures(t *testing.T) {
	for _, name := range []string{
		"background.png",
		"IT revolution.jpg",
		"gif.gif",
		"1.webp",
	} {
		t.Run(name, func(t *testing.T) {
			img, _, err := (&ImageRenderer{}).GetImage(filepath.Join("..", "test", name))
			if err != nil {
				t.Fatalf("load %q: %v", name, err)
			}
			if img.Bounds().Dx() == 0 || img.Bounds().Dy() == 0 {
				t.Fatalf("loaded %q with empty dimensions", name)
			}
		})
	}
}
