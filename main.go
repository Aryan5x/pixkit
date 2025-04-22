package main 

import(
	"os"
	"log"

	"github.com/Karvy-Singh/pixkit/tui"
)

func main(){
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run main.go <path/to/image>")
	}
	tui.Render(os.Args)
}
