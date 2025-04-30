package brightness

import (
	"github.com/Karvy-Singh/pixkit/tools"
	"github.com/disintegration/imaging"
	"log"
)

func init() {
    tools.RegisterTool(&tools.Tool{
    Runes: []rune{' ','',' ','|',' ','󰃠',' ','|', ' ','',' '},
OnClickFuncs: []func() string{
    func() string { return "" },
    func() string {
        img, err := imaging.Open(tools.Tool.Path)
        if err != nil {
            log.Fatalf("failed to open image: %v", err)
        }

        eff := imaging.Grayscale(img)
        outPath := "../../test/out_example.jpg"
        err = imaging.Save(eff, outPath)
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



