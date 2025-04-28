package main

import (
    "fmt"
    "github.com/gdamore/tcell/v2"
		"github.com/Karvy-Singh/pixkit/tools"
    "log"
		
)

tool := &tools.Tool{
    Runes: []rune{'A', 'B', 'C', 'D'},
    OnClickFuncs: []func(){
        func() { fmt.Println("Clicked A") },
        func() { fmt.Println("Clicked B") },
        nil, // C has no function
        func() { fmt.Println("Clicked D") },
    },
}

func init() {
    tools.RegisterTool(tool)
}



