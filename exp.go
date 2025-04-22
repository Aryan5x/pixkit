// main.go
//
// Display any PNG/JPEG inside kitty.  Large pictures are *shrunk* to fit,
// but if the picture is already smaller than the available space it is
// shown at its **original pixel size**—no up‑scaling and no stretching.
//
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

const cellW = 10 // pixels
const cellH = 20 // pixels


/* ---------------------------------------------------------------- *
 *  ImageRenderer                                                   *
 * ---------------------------------------------------------------- */

type ImageRenderer struct {
	img                        image.Image
	screen                     tcell.Screen
	termWidth, termHeight      int // in cells
	usableHeight               int // rows below the menu
	cellsW, cellsH             int // image footprint in cells
	offsetXCells, offsetYCells int // top‑left corner of the image
	scaleFactor                float64
}

/* ---------------------------------------------------------------- *
 *  Construction                                                    *
 * ---------------------------------------------------------------- */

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

/* ---------------------------------------------------------------- *
 *  Kitty graphics helper                                           *
 * ---------------------------------------------------------------- */

// drawKittyImageFit streams the image to kitty.  If scaleDown==true the
// picture is shrunk to cellsX×cellsY cells (c=…/r=…).  Otherwise it is
// drawn at its full pixel resolution (no c/r parameters).
func drawKittyImageFit(img image.Image, row, col, cellsX, cellsY int, scaleDown bool) error {
	// Move cursor to anchor cell (1‑based)
	fmt.Printf("\x1b[%d;%dH", row, col)

	// Encode the PNG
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

		// First chunk carries geometry (if any)
		if off == 0 {
			if scaleDown {
				fmt.Printf("\x1b_Ga=T,f=100,c=%d,r=%d,m=%d;%s\x1b\\", cellsX, cellsY, more, b64)
			} else {
				fmt.Printf("\x1b_Ga=T,f=100,m=%d;%s\x1b\\", more, b64)
			}
		} else {
			fmt.Printf("\x1b_Gm=%d;%s\x1b\\", more, b64)
		}
	}
	return nil
}

/* ---------------------------------------------------------------- *
 *  Layout helpers                                                  *
 * ---------------------------------------------------------------- */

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

// Resize recalculates how many terminal cells the picture will occupy.
// It never *up‑scales* the picture; if the original fits, it is shown
// at native resolution.
// func (ir *ImageRenderer) Resize() {
// 	ir.termWidth, ir.termHeight = ir.screen.Size()
// 	ir.usableHeight = ir.termHeight - 1 // leave row 0 for the menu
// 
// 	iw, ih := ir.img.Bounds().Dx(), ir.img.Bounds().Dy()
// 
// 	// Will we need to shrink?
// 	needShrinkH := ih > ir.usableHeight
// 	needShrinkW := iw > ir.termWidth
// 
// 	if needShrinkH || needShrinkW {
// 		// Shrink to fit, preserving aspect ratio (c= / r= path)
// 		wScale := float64(ir.termWidth) / float64(iw)
// 		hScale := float64(ir.usableHeight) / float64(ih)
// 		ir.scaleFactor = math.Min(wScale, hScale)
// 
// 		ir.cellsW = int(math.Round(float64(iw) * ir.scaleFactor))
// 		if ir.cellsW < 1 {
// 			ir.cellsW = 1
// 		}
// 		ir.cellsH = int(math.Round(float64(ih) * ir.scaleFactor))
// 		if ir.cellsH < 1 {
// 			ir.cellsH = 1
// 		}
// 	} else {
// 		// No scaling: draw at original pixel size (no c/r path).
// 		// We still need *some* cell footprint for borders & hit testing.
// 		ir.scaleFactor = 1.0
// 		ir.cellsW = iw
// 		if ir.cellsW > ir.termWidth {
// 			ir.cellsW = ir.termWidth
// 		}
// 		ir.cellsH = ih
// 		if ir.cellsH > ir.usableHeight {
// 			ir.cellsH = ir.usableHeight
// 		}
// 	}
// 
// 	ir.offsetXCells = (ir.termWidth - ir.cellsW) / 2
// 	ir.offsetYCells = 1 + (ir.usableHeight-ir.cellsH)/2 // +1 skips menu row
// }
//
func (ir *ImageRenderer) Resize() {
	ir.termWidth, ir.termHeight = ir.screen.Size()
	ir.usableHeight = ir.termHeight - 1

	iw, ih := ir.img.Bounds().Dx(), ir.img.Bounds().Dy()

	// Estimate how many terminal cells we'd need to fit image natively
	nativeCellsW := iw / cellW
	nativeCellsH := ih / cellH

	// Fit to screen if too big
	if nativeCellsW > ir.termWidth || nativeCellsH > ir.usableHeight {
		wRatio := float64(ir.termWidth*cellW) / float64(iw)
		hRatio := float64(ir.usableHeight*cellH) / float64(ih)
		scale := math.Min(wRatio, hRatio)

		ir.scaleFactor = scale
		ir.cellsW = int(float64(iw) * scale / float64(cellW))
		ir.cellsH = int(float64(ih) * scale / float64(cellH))
	} else {
		// Use native pixel size → translated to cell count
		ir.scaleFactor = 1.0
		ir.cellsW = nativeCellsW
		ir.cellsH = nativeCellsH
	}

	ir.offsetXCells = (ir.termWidth - ir.cellsW) / 2
	ir.offsetYCells = 1 + (ir.usableHeight-ir.cellsH)/2
}


func (ir *ImageRenderer) Draw() {
	ir.screen.Clear()
	ir.DrawMenu()

	// Border
	bx, by := ir.offsetXCells, ir.offsetYCells
	bw, bh := ir.cellsW, ir.cellsH
	borderStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite)

	ir.screen.SetContent(bx, by, '+', nil, borderStyle)
	ir.screen.SetContent(bx+bw-1, by, '+', nil, borderStyle)
	ir.screen.SetContent(bx, by+bh-1, '+', nil, borderStyle)
	ir.screen.SetContent(bx+bw-1, by+bh-1, '+', nil, borderStyle)

	for x := bx + 1; x < bx+bw-1; x++ {
		ir.screen.SetContent(x, by, '-', nil, borderStyle)
		ir.screen.SetContent(x, by+bh-1, '-', nil, borderStyle)
	}
	for y := by + 1; y < by+bh-1; y++ {
		ir.screen.SetContent(bx, y, '|', nil, borderStyle)
		ir.screen.SetContent(bx+bw-1, y, '|', nil, borderStyle)
	}
	ir.screen.Show()

	// Draw the image (shrink if scaleFactor<1, else full‑res)
	scaleDown := ir.scaleFactor < 1.0
	if err := drawKittyImageFit(ir.img, by, bx, ir.cellsW, ir.cellsH, scaleDown); err != nil {
		log.Printf("kitty draw error: %v", err)
	}
}

// MapToImage converts a mouse position (cell coords) to source‑image pixels.
func (ir *ImageRenderer) MapToImage(xCell, yCell int) (int, int) {
	if yCell < ir.offsetYCells || yCell >= ir.offsetYCells+ir.cellsH ||
		xCell < ir.offsetXCells || xCell >= ir.offsetXCells+ir.cellsW {
		return -1, -1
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

/* ---------------------------------------------------------------- *
 *  main                                                            *
 * ---------------------------------------------------------------- */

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

			// Clear status line
			w, h := ir.termWidth, ir.termHeight-1
			style := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)
			for col := 0; col < w; col++ {
				ir.screen.SetContent(col, h, ' ', nil, style)
			}
			// Print pointer info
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

