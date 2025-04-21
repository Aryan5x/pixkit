// main.go
//
// Show any PNG/JPEG crisply inside the terminal using Kitty graphics protocol.
// Usage:  go run main.go path/to/image.png
package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"math"
	"os"

	"github.com/gdamore/tcell/v2"
)

// ImageRenderer handles sizing, drawing, and hit‑testing.
type ImageRenderer struct {
	img                        image.Image
	screen                     tcell.Screen
	termWidth, termHeight      int
	usableHeight               int // rows below the menu (row 0)
	cellsW, cellsH             int // image footprint in cell units
	offsetXCells, offsetYCells int // top‑left corner of the image in cell units
	scaleFactor                float64
}

func NewImageRenderer(path string) (*ImageRenderer, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}

	scr, err := tcell.NewScreen()
	if err != nil {
		return nil, err
	}
	if err := scr.Init(); err != nil {
		return nil, err
	}
	scr.EnableMouse()

	return &ImageRenderer{img: img, screen: scr}, nil
}

// drawKittyImageFit streams the *full‑resolution* PNG and lets Kitty scale
// it to cellsX×cellsY cells starting at (row, col) (1‑based).
func drawKittyImageFit(img image.Image, row, col, cellsX, cellsY int) error {
	// Move cursor to anchor cell
	fmt.Printf("\x1b[%d;%dH", row, col)

	// Encode PNG
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return err
	}
	data := buf.Bytes()

	const chunk = 4096
	for off := 0; off < len(data); off += chunk {
		end := off + chunk
		if end > len(data) {
			end = len(data)
		}
		b64 := base64.StdEncoding.EncodeToString(data[off:end])
		more := 1
		if end == len(data) {
			more = 0
		}
		if off == 0 {
			// First chunk includes geometry.
			fmt.Printf("\x1b_Ga=T,f=100,c=%d,r=%d,m=%d;%s\x1b\\", cellsX, cellsY, more, b64)
		} else {
			fmt.Printf("\x1b_Gm=%d;%s\x1b\\", more, b64)
		}
	}
	return nil
}

func (ir *ImageRenderer) DrawMenu() {
	style := tcell.StyleDefault.Background(tcell.ColorBlue).Foreground(tcell.ColorWhite)
	items := []string{"File", "Edit"}
	x := 0
	for _, it := range items {
		for _, r := range it {
			ir.screen.SetContent(x, 0, r, nil, style)
			x++
		}
		ir.screen.SetContent(x, 0, ' ', nil, style)
		x++
	}
	for ; x < ir.termWidth; x++ {
		ir.screen.SetContent(x, 0, ' ', nil, style)
	}
}

func (ir *ImageRenderer) Resize() {
	ir.termWidth, ir.termHeight = ir.screen.Size()
	ir.usableHeight = ir.termHeight - 1 // reserve row 0 for menu

	iw, ih := ir.img.Bounds().Dx(), ir.img.Bounds().Dy()

	wScale := float64(ir.termWidth) / float64(iw)
	hScale := float64(ir.usableHeight) / float64(ih)
	ir.scaleFactor = math.Min(wScale, hScale)
	if ir.scaleFactor > 1.0 {
		ir.scaleFactor = 1.0 // never upscale in terminal
	}
	ir.cellsW = int(math.Round(float64(iw) * ir.scaleFactor))
	if ir.cellsW < 1 {
		ir.cellsW = 1
	}
	ir.cellsH = int(math.Round(float64(ih) * ir.scaleFactor))
	if ir.cellsH < 1 {
		ir.cellsH = 1
	}

	ir.offsetXCells = (ir.termWidth - ir.cellsW) / 2
	ir.offsetYCells = 1 + (ir.usableHeight-ir.cellsH)/2 // +1 skips menu row
}

func (ir *ImageRenderer) Draw() {
	ir.screen.Clear()
	ir.DrawMenu()

	// Draw border
	bx, by := ir.offsetXCells, ir.offsetYCells
	bw, bh := ir.cellsW, ir.cellsH
	border := tcell.StyleDefault.Foreground(tcell.ColorWhite)

	// Corners
	ir.screen.SetContent(bx, by, '+', nil, border)
	ir.screen.SetContent(bx+bw-1, by, '+', nil, border)
	ir.screen.SetContent(bx, by+bh-1, '+', nil, border)
	ir.screen.SetContent(bx+bw-1, by+bh-1, '+', nil, border)
	// Edges
	for cx := bx + 1; cx < bx+bw-1; cx++ {
		ir.screen.SetContent(cx, by, '-', nil, border)
		ir.screen.SetContent(cx, by+bh-1, '-', nil, border)
	}
	for ry := by + 1; ry < by+bh-1; ry++ {
		ir.screen.SetContent(bx, ry, '|', nil, border)
		ir.screen.SetContent(bx+bw-1, ry, '|', nil, border)
	}
	ir.screen.Show()

	// Paint the image
	if err := drawKittyImageFit(ir.img, by, bx, ir.cellsW, ir.cellsH); err != nil {
		log.Printf("kitty draw error: %v", err)
	}
}

// MapToImage converts a mouse position in cells to source‑image pixels.
func (ir *ImageRenderer) MapToImage(xCell, yCell int) (int, int) {
	if yCell < ir.offsetYCells || yCell >= ir.offsetYCells+ir.cellsH ||
		xCell < ir.offsetXCells || xCell >= ir.offsetXCells+ir.cellsW {
		return -1, -1 // outside displayed image
	}

	relX := xCell - ir.offsetXCells
	relY := yCell - ir.offsetYCells
	ix := int(float64(relX) / ir.scaleFactor)
	iy := int(float64(relY) / ir.scaleFactor)

	if ix >= ir.img.Bounds().Dx() || iy >= ir.img.Bounds().Dy() {
		return -1, -1
	}
	return ix, iy
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run main.go <path/to/image>")
	}
	ir, err := NewImageRenderer(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer ir.screen.Fini()

	ir.Resize()
	ir.Draw()

	for {
		ev := ir.screen.PollEvent()
		switch tev := ev.(type) {
		case *tcell.EventResize:
			ir.Resize()
			ir.Draw()

		case *tcell.EventMouse:
			x, y := tev.Position()
			ix, iy := ir.MapToImage(x, y)

			// clear status line (last row)
			w, h := ir.termWidth, ir.termHeight-1
			style := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)
			for col := 0; col < w; col++ {
				ir.screen.SetContent(col, h, ' ', nil, style)
			}
			// write pointer info
			var msg string
			if ix >= 0 && iy >= 0 {
				msg = fmt.Sprintf("Pointer over image: (%d, %d)", ix, iy)
			} else {
				msg = "Pointer outside image"
			}
			for i, r := range msg {
				if i >= w {
					break
				}
				ir.screen.SetContent(i, h, r, nil, style)
			}
			ir.screen.Show()

		case *tcell.EventKey:
			if tev.Key() == tcell.KeyEscape || tev.Key() == tcell.KeyCtrlC {
				return
			}
		}
	}
}

