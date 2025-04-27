package main

import (
    "fmt"
    "github.com/gdamore/tcell/v2"
		"github.com/Karvy-Singh/pixkit/tools"
    "log"
		
)

tools.Widgets = append(tools.Widgets, &tools.Icon{
		Rune: 'A',
		OnClickFunc: func() { fmt.Println("A clicked!") },
})
tools.Widgets = append(tools.Widgets, &tools.Icon{
		Rune: 'B',
		OnClickFunc: func() { fmt.Println("B clicked!") },
})
tools.Widgets = append(tools.Widgets, &tools.Icon{
		Rune: 'C',
		OnClickFunc: func() { fmt.Println("C clicked!") },
})


