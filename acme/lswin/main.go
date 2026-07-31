package main

// go build

import (
	"fmt"
	"log"

	"9fans.net/go/acme"
)

func main() {
	wins, err := acme.Windows()
	if err != nil {
		log.Fatal(err)
	}
	for _, w := range wins {
		fmt.Printf("%d %s\n", w.ID, w.Name)
	}
}
