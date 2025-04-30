package brightness

import (
	"fmt"
	"log"

	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/disintegration/imaging"
)

func init() {
		var t tools.Tool
    tools.RegisterTool(&tools.Tool{
    Runes: []rune{' ','',' ','|',' ','󰃠',' ','|', ' ','',' '},
OnClickFuncs: []func() string{
    func() string { return "" },
    func() string {
        img, err := imaging.Open(t.Path)
        if err != nil {
            log.Fatalf("failed to open image: %v", err)
        }

        eff := imaging.Grayscale(img)
        outPath := "/mnt/data/Karvy/protego totalus/catEdit/test/out_example.jpg"
        err = imaging.Save(eff, outPath)
				if err != nil {
					fmt.Println("error in saving")
				}

        return outPath
    },
    func() string { return "" },
		func() string { return "" }, 
		func() string { return "" },
    func() string { return "" },
    func() string { return "" },
		func() string { return "" }, 
		func() string { return "" },
    func() string { return "" },
    func() string { return "" },
},

})
}



