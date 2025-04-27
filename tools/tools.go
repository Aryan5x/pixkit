package tools

import (
	"github.com/gdamore/tcell/v2"
)

type Widget interface {
    Draw(s tcell.Screen)        
		Contains(x, y int) bool     
		OnClick()  
	}

var Widgets []Widget

type Icon struct {
    X, Y int
    Width, Height int
    Rune rune
    OnClickFunc func()
}

func (i *Icon) Draw(s tcell.Screen) {
    style := tcell.StyleDefault
    s.SetContent(i.X+1, i.Y, i.Rune, nil, style) 
}

func (i *Icon) Contains(x, y int) bool {
    return x >= i.X && x < i.X+i.Width &&
           y >= i.Y && y < i.Y+i.Height
}

func (i *Icon) OnClick() {
    if i.OnClickFunc != nil {
        i.OnClickFunc()
    }
}

