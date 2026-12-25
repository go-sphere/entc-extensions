package main

import (
	"log"

	"github.com/go-sphere/entc-extensions/entconv"
)

func main() {
	if err := entconv.GenerateConverterFile(entconv.DefaultOptions()); err != nil {
		log.Fatal(err)
	}
}
