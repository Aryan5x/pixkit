package main

import (
	"log"
	"os"

	"github.com/Karvy-Singh/pixkit/tui"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run main.go <path/to/image>")
	}
	tui.Run(os.Args)
}
