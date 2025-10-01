package main

import (
	"fmt"
	"log"

	"github.com/Ayush-Vish/CloudSync/master/internal"
)

func main() {
	fmt.Println("Hello from server")

	if err := internal.Run(); err != nil {
		log.Fatalf("Server exited with error: %v", err)
	}
	

}
