package tools

import (
	"image"

	"github.com/gdamore/tcell/v2"
)

type Widget interface {
	Draw(s tcell.Screen)
	Contains(x, y int) bool
	OnClick(x, y int) image.Image
}

var (
	Widgets []Widget
	Tool_   Tool
)

func RegisterTool(w Widget) {
	Widgets = append(Widgets, w)
}

type Tool struct {
	X, Y          int
	Width, Height int
	Runes         []rune
	OnClickFuncs  []func() image.Image
	Img           image.Image
	OutPath       string
	Format        string
}

func (t *Tool) Draw(s tcell.Screen) {
	style := tcell.StyleDefault
	for idx, r := range t.Runes {
		s.SetContent(t.X+idx, t.Y, r, nil, style)
	}
}

func (t *Tool) Contains(x, y int) bool {
	return x >= t.X && x < t.X+t.Width &&
		y >= t.Y && y < t.Y+t.Height
}

func (t *Tool) OnClick(x, y int) image.Image {
	if !t.Contains(x, y) {
		return nil
	}
	idx := x - t.X
	if idx >= 0 && idx < len(t.OnClickFuncs) {
		if t.OnClickFuncs[idx] != nil {
			return t.OnClickFuncs[idx]()
		}
	}
	return nil
}
