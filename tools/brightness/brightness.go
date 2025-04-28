package brightness

import (
    "fmt"
		"github.com/Karvy-Singh/pixkit/tools"
		
)

func init() {
    tools.RegisterTool(&tools.Tool{
    Runes: []rune{'A', 'B', 'C', 'D'},
    OnClickFuncs: []func(){
        func() { fmt.Println("Clicked A") },
        func() { fmt.Println("Clicked B") },
        nil, // C has no function
        func() { fmt.Println("Clicked D") },
    },
})
}



