

// tui.go
package tui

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
	"github.com/Karvy-Singh/pixkit/tools"
)

const (
	cellW = 10 // pixels per terminal cell horizontally
	cellH = 20 // pixels per terminal cell vertically
)

// ImageRenderer handles displaying an image in the terminal and
// drawing/processing any clickable widgets.
type ImageRenderer struct {
	img                        image.Image
	screen                     tcell.Screen
	termWidth, termHeight      int // in cells
	usableHeight               int // rows below the menu/status
	cellsW, cellsH             int // image footprint in cells
	offsetXCells, offsetYCells int // top-left corner of the image
	scaleFactor                float64
}

// NewImageRenderer loads the image at path, initializes tcell, and returns an ImageRenderer.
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

// drawKittyImageFit streams the image to kitty, scaling to cellsX×cellsY if scaleDown.
func drawKittyImageFit(img image.Image, row, col, cellsX, cellsY int, scaleDown bool) error {
	// Move cursor to anchor cell (1-based)
	fmt.Printf("\x1b[%d;%dH", row, col)

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return err
	}
	data := buf.Bytes()

	const chunkSize = 4096
	for off := 0; off < len(data); off += chunkSize {
		end := off + chunkSize
		if end > len(data) {
			end = len(data)
		}
		b64 := base64.StdEncoding.EncodeToString(data[off:end])
		more := 1
		if end == len(data) {
			more = 0
		}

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

// clearKittyImageAt deletes the previously drawn kitty image at the given cell anchor.
func clearKittyImageAt(row, col int) {
	fmt.Printf("\x1b[%d;%dH", row, col)
	fmt.Print("\x1b_Ga=d,d=a\x1b\\")
}

// Resize recalculates how many cells the image should occupy and centers it.
func (ir *ImageRenderer) Resize() {
	ir.termWidth, ir.termHeight = ir.screen.Size()
	ir.usableHeight = ir.termHeight - 1

	iw := ir.img.Bounds().Dx()
	ih := ir.img.Bounds().Dy()

	nativeCellsW := iw / cellW
	nativeCellsH := ih / cellH

	if nativeCellsW > ir.termWidth || nativeCellsH > ir.usableHeight {
		wRatio := float64(ir.termWidth*cellW) / float64(iw)
		hRatio := float64(ir.usableHeight*cellH) / float64(ih)
		scale := math.Min(wRatio, hRatio)
		ir.scaleFactor = scale
		ir.cellsW = int(float64(iw)*scale) / cellW
		ir.cellsH = int(float64(ih)*scale) / cellH
	} else {
		ir.scaleFactor = 1.0
		ir.cellsW = nativeCellsW
		ir.cellsH = nativeCellsH
	}

	ir.offsetXCells = (ir.termWidth - ir.cellsW) / 2
	ir.offsetYCells = 1 + (ir.usableHeight-ir.cellsH)/2
}

// layoutWidgets positions all tools.Widgets vertically centered.
func (ir *ImageRenderer) layoutWidgets() {
	_, h := ir.screen.Size()
	iconW, iconH := 3, 1
	totalH := len(tools.Widgets) * iconH
	startY := (h - totalH) / 2
	startX := 0

	for idx, w := range tools.Widgets {
		if ic, ok := w.(*tools.Icon); ok {
			ic.X = startX
			ic.Y = startY + idx*iconH
			ic.Width = iconW
			ic.Height = iconH
		}
	}
}

// Draw clears the screen, draws widgets, then streams the image.
func (ir *ImageRenderer) Draw() {
	ir.screen.Clear()
	ir.layoutWidgets()
	for _, w := range tools.Widgets {
		w.Draw(ir.screen)
	}

	scaleDown := ir.scaleFactor < 1.0
	if err := drawKittyImageFit(ir.img, ir.offsetYCells, ir.offsetXCells, ir.cellsW, ir.cellsH, scaleDown); err != nil {
		log.Printf("kitty draw error: %v", err)
	}
}

// MapToImage converts a terminal cell (xCell,yCell) to the corresponding image pixel.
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

// Render is the entrypoint: it sets up icons, draws the image, and runs the event loop.
func Render(args []string) {
	ir, err := NewImageRenderer(args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer ir.screen.Fini()

	// Register three clickable icons
	tools.Widgets = nil
	tools.Widgets = append(tools.Widgets, &tools.Icon{
		Rune:        'A',
		OnClickFunc: func() { fmt.Println("A clicked!") },
	})
	tools.Widgets = append(tools.Widgets, &tools.Icon{
		Rune:        'B',
		OnClickFunc: func() { fmt.Println("B clicked!") },
	})
	tools.Widgets = append(tools.Widgets, &tools.Icon{
		Rune:        'C',
		OnClickFunc: func() { fmt.Println("C clicked!") },
	})

	// Initial layout & draw
	ir.Resize()
	ir.Draw()
	ir.screen.Show()

	for {
		switch ev := ir.screen.PollEvent().(type) {
		case *tcell.EventResize:
			clearKittyImageAt(ir.offsetXCells, ir.offsetYCells)
			ir.screen.Clear()
			ir.Resize()
			ir.Draw()
			ir.screen.Show()

		case *tcell.EventMouse:
			x, y := ev.Position()

			// Handle left-clicks on icons
			if ev.Buttons() == tcell.Button1 {
				for _, w := range tools.Widgets {
					if w.Contains(x, y) {
						w.OnClick()
					}
				}
			}

			// Always update status line with pointer info
			ix, iy := ir.MapToImage(x, y)
			w, h := ir.termWidth, ir.termHeight-1
			style := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)
			for col := 0; col < w; col++ {
				ir.screen.SetContent(col, h, ' ', nil, style)
			}
			var msg string
			if ix >= 0 && iy >= 0 {
				msg = fmt.Sprintf("Pointer over image: (%d, %d)", ix, iy)
			} else {
				msg = fmt.Sprintf("Pointer outside image: (%d, %d)", x, y)
			}
			for i, r := range msg {
				if i >= w {
					break
				}
				ir.screen.SetContent(i, h, r, nil, style)
			}
			ir.screen.Show()

		case *tcell.EventKey:
			if ev.Key() == tcell.KeyEscape || ev.Key() == tcell.KeyCtrlC {
				return
			}
		}
	}
}

