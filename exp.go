package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"math"
	"os"

	"github.com/gdamore/tcell/v2"
	"golang.org/x/image/draw"
)

type ImageRenderer struct {
	img         image.Image
	resized     *image.RGBA
	screen      tcell.Screen
	termWidth   int
	termHeight  int    // full terminal height
	offsetX     int    // X offset to center the image
	offsetY     int    // Y offset to center the image (cell rows)
	scaleFactor float64
}

func NewImageRenderer(imagePath string) (*ImageRenderer, error) {
	f, err := os.Open(imagePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}

	s, err := tcell.NewScreen()
	if err != nil {
		return nil, err
	}
	if err = s.Init(); err != nil {
		return nil, err
	}
	s.EnableMouse()
	return &ImageRenderer{img: img, screen: s}, nil
}

// DrawMenu paints a static File/Edit menu on row 0
func (ir *ImageRenderer) DrawMenu() {
	style := tcell.StyleDefault.Background(tcell.ColorBlue).Foreground(tcell.ColorWhite)
	items := []string{"File", "Edit"}
	x := 0
	for _, it := range items {
		for _, r := range it {
			ir.screen.SetContent(x, 0, r, nil, style)
			x++
		}
		// space between menu items
		ir.screen.SetContent(x, 0, ' ', nil, style)
		x++
	}
	// fill the rest of the top row
	for ; x < ir.termWidth; x++ {
		ir.screen.SetContent(x, 0, ' ', nil, style)
	}
}

// Resize recomputes resizing & centering, reserving row 0 for the menu
func (ir *ImageRenderer) Resize() {
    // get current terminal size
    ir.termWidth, ir.termHeight = ir.screen.Size()

    // original image dimensions
    imgW := ir.img.Bounds().Dx()
    imgH := ir.img.Bounds().Dy()

    // compute scale but never upsample: cap at 1.0
    wRatio := float64(ir.termWidth) / float64(imgW)
    hRatio := float64(ir.termHeight*2) / float64(imgH)
    scale := math.Min(wRatio, hRatio)
    if scale > 1.0 {
        scale = 1.0
    }
    ir.scaleFactor = scale

    // target dimensions in cells
    tgtW := int(float64(imgW) * ir.scaleFactor)
    tgtH := int(float64(imgH) * ir.scaleFactor)

    // center offsets (cell coordinates)
    ir.offsetX = (ir.termWidth - tgtW) / 2
    ir.offsetY = ((ir.termHeight*2 - tgtH) / 2) / 2

    // allocate and resample image at the computed size
    ir.resized = image.NewRGBA(image.Rect(0, 0, tgtW, tgtH))
    draw.CatmullRom.Scale(
        ir.resized,
        ir.resized.Bounds(),
        ir.img,
        ir.img.Bounds(),
        draw.Over,
        nil,
    )
}

func (ir *ImageRenderer) Draw() {
	ir.screen.Clear()

	// 1. menu bar
	ir.DrawMenu()

	// 2. image
	for y := 0; y < ir.termHeight; y++ {
		for x := 0; x < ir.termWidth; x++ {
			tx := x - ir.offsetX
			ty := y*2 - (ir.offsetY * 2)
			if tx < 0 || ty < 0 || tx >= ir.resized.Bounds().Dx() || ty+1 >= ir.resized.Bounds().Dy() {
				continue
			}
			upper := ir.resized.At(tx, ty)
			lower := ir.resized.At(tx, ty+1)
			ur, ug, ub, _ := upper.RGBA()
			lr, lg, lb, _ := lower.RGBA()
			bg := tcell.NewRGBColor(int32(ur>>8), int32(ug>>8), int32(ub>>8))
			fg := tcell.NewRGBColor(int32(lr>>8), int32(lg>>8), int32(lb>>8))
			style := tcell.StyleDefault.Background(bg).Foreground(fg)
			ir.screen.SetContent(x, y, '▄', nil, style)
		}
	}

	// 3. workspace border around the image
	x0, y0 := ir.offsetX, ir.offsetY
	w := ir.resized.Bounds().Dx()
	h := ir.resized.Bounds().Dy() / 2
	border := tcell.StyleDefault.Foreground(tcell.ColorWhite)
	// corners
	ir.screen.SetContent(x0, y0, '+', nil, border)
	ir.screen.SetContent(x0+w-1, y0, '+', nil, border)
	ir.screen.SetContent(x0, y0+h-1, '+', nil, border)
	ir.screen.SetContent(x0+w-1, y0+h-1, '+', nil, border)
	// top/bottom edges
	for cx := x0 + 1; cx < x0+w-1; cx++ {
		ir.screen.SetContent(cx, y0, '-', nil, border)
		ir.screen.SetContent(cx, y0+h-1, '-', nil, border)
	}
	// side edges
	for ry := y0 + 1; ry < y0+h-1; ry++ {
		ir.screen.SetContent(x0, ry, '|', nil, border)
		ir.screen.SetContent(x0+w-1, ry, '|', nil, border)
	}

	ir.screen.Show()
}

// MapToImage returns the original image pixel under a cell (x,y)
func (ir *ImageRenderer) MapToImage(x, y int) (imgX, imgY int) {
	tx := x - ir.offsetX
	ty := y*2 - (ir.offsetY * 2)
	if tx < 0 || ty < 0 {
		return -1, -1
	}
	imgX = int(float64(tx) / ir.scaleFactor)
	imgY = int(float64(ty) / ir.scaleFactor)
	if imgX >= ir.img.Bounds().Dx() || imgY >= ir.img.Bounds().Dy() {
		return -1, -1
	}
	return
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
			imgX, imgY := ir.MapToImage(x, y)

			// status line at bottom
			w, h := ir.termWidth, ir.termHeight-1
			statusStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)
			for col := 0; col < w; col++ {
				ir.screen.SetContent(col, h, ' ', nil, statusStyle)
			}

			var msg string
			if imgX >= 0 && imgY >= 0 {
				msg = fmt.Sprintf("Pointer over image: (%d, %d)", imgX, imgY)
				if tev.Buttons()&tcell.Button1 != 0 {
					log.Printf("Clicked at image pixel (%d, %d)\n", imgX, imgY)
				}
			} else {
				msg = "Pointer outside image"
			}
			for i, r := range msg {
				if i >= w {
					break
				}
				ir.screen.SetContent(i, h, r, nil, statusStyle)
			}
			ir.screen.Show()

		case *tcell.EventKey:
			if tev.Key() == tcell.KeyEscape || tev.Key() == tcell.KeyCtrlC {
				return
			}
		}
	}
}


