package main

import (
	"fmt"
	"log"

	"github.com/Ayush-Vish/CloudSync/master/internal"
)

func main() {
	fmt.Println(">> CloudSync Master Node Starting...")

	if err := internal.Run(); err != nil {
		log.Fatalf("Server exited with error: %v", err)
	}
}
