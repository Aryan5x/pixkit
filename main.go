package main 

import(
	"os"

)

func main(){
	if len(os.Args) < 2 {
		log.Fatal("Usage: go run main.go <path/to/image>")
	}

}
