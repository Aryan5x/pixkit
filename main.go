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
	if err := tui.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
