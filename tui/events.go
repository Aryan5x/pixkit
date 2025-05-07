package tui

import (
	"fmt"
	"log"
	"os"

	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/gdamore/tcell/v2"
)

func (ir *ImageRenderer) eventLoop() {
	for {
		switch ev := ir.screen.PollEvent().(type) {
		case *tcell.EventResize:
			ir.clearKittyImageAt(ir.offsetXCells, ir.offsetYCells)
			ir.screen.Clear()
			ir.Resize()
			ir.Draw()
			ir.screen.Show()

		case *tcell.EventMouse:
			x, y := ev.Position()

			if ev.Buttons() == tcell.Button1 {
				for _, w := range tools.Widgets {
					if w.Contains(x, y) {
						newpic := w.OnClick(x, y)
						img, format, _ := ir.GetImage(newpic)
						ir.TransitionTo(img, format)
						ir.totalUndoStates++
					}
				}
			}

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
				if err := os.RemoveAll("temp"); err != nil {
					log.Fatalf("failed to delete directory: %v", err)
				}
				return
			}
			if ev.Key() == tcell.KeyCtrlZ {
				ir.TransitionTo(ir.undoState[ir.totalUndoStates-1], ir.format)
				ir.totalUndoStates--
			}
		}
	}
}
