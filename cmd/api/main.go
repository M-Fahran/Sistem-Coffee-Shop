package main

import (
	"coffeeshop/cmd/bootstrap"
	"log"
	"os"
)

func main() {
	if err := bootstrap.Run(); err != nil {
		log.Printf("application error: %v", err)
		os.Exit(1)
	}
}
