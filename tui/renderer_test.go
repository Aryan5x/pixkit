package tui

import (
	"image"
	"path/filepath"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestResizeAfterRotation(t *testing.T) {
	screen := tcell.NewSimulationScreen("")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	screen.SetSize(113, 31)
	ir := ImageRenderer{screen: screen}
	for _, size := range []image.Point{{1200, 600}, {600, 1200}} {
		ir.img = image.NewGray(image.Rectangle{Max: size})
		ir.Resize()
		if ir.cellsW*cellW*size.Y != ir.cellsH*cellH*size.X ||
			ir.offsetXCells+ir.cellsW-1 > 113 || ir.offsetYCells+ir.cellsH-1 > 30 {
			t.Errorf("%v rendered at (%d,%d) with %dx%d cells", size, ir.offsetXCells, ir.offsetYCells, ir.cellsW, ir.cellsH)
		}
	}
}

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
