package tui

import (
	"fmt"

	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/gdamore/tcell/v2"
)

func (ir *ImageRenderer) eventLoop() {
	for {
		switch ev := ir.screen.PollEvent().(type) {
		case *tcell.EventResize:
			ir.clearKittyImageAt(ir.offsetYCells, ir.offsetXCells)
			ir.screen.Clear()
			ir.Resize()
			ir.Draw()
			ir.screen.Show()

		case *tcell.EventMouse:
			x, y := ev.Position()

			if ev.Buttons()&tcell.Button1 != 0 {
				for _, w := range tools.Widgets {
					if w.Contains(x, y) {
						newpic := w.OnClick(x, y, ir.img)
						if newpic == nil {
							continue
						}
						ir.undoState = append(ir.undoState, ir.img)
						ir.redoState = nil
						if err := ir.TransitionTo(newpic); err != nil {
							continue
						}
						ir.img = newpic
						ir.totalUndoStates++
						ir.Resize()
						ir.Draw()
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
				return
			}
			if ev.Key() == tcell.KeyCtrlS {
				if err := ir.Save(); err != nil {
					continue
				}
			}
			if ev.Key() == tcell.KeyCtrlZ {
				if len(ir.undoState) == 0 {
					continue
				}
				ir.redoState = append(ir.redoState, ir.img)
				previous := ir.undoState[len(ir.undoState)-1]
				ir.undoState = ir.undoState[:len(ir.undoState)-1]
				if err := ir.TransitionTo(previous); err != nil {
					continue
				}
				ir.img = previous
				ir.totalUndoStates--
				ir.Resize()
				ir.Draw()
			}
			if ev.Key() == tcell.KeyCtrlY {
				if len(ir.redoState) == 0 {
					continue
				}
				ir.undoState = append(ir.undoState, ir.img)
				next := ir.redoState[len(ir.redoState)-1]
				ir.redoState = ir.redoState[:len(ir.redoState)-1]
				if err := ir.TransitionTo(next); err != nil {
					continue
				}
				ir.img = next
				ir.totalUndoStates++
				ir.Resize()
				ir.Draw()
			}
		}
	}
}
