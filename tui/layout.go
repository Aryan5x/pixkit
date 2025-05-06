package tui

import (
	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/gdamore/tcell/v2"
)

func LayoutWidgets(scr tcell.Screen) {
	_, h := scr.Size()
	iconW, iconH := 11, 1
	totalH := len(tools.Widgets) * iconH
	startY := (h - totalH) / 2
	startX := 0

	for idx, w := range tools.Widgets {
		if ic, ok := w.(*tools.Tool); ok {
			ic.X = startX
			ic.Y = startY + idx*iconH
			ic.Width = iconW
			ic.Height = iconH
		}
	}
}
