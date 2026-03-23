package main

// go build

import (
	"flag"
	"io"
	"log"
	"os"
	"path/filepath"

	"9fans.net/go/acme"
)

// - `cmd/logtowin` A simple program to log stdin to a window. Useful in
// shell scripts if the filesystem implementation isn't mounted.

var filename = flag.String("f", "+Log", "the filename in the current directory to update")
var debug = flag.Bool("d", false, "set for verbose debugging")
var hr = flag.Bool("hr", false, "print a horizontal rule before output")

// need a wrapper for win to make it into a writable.

func main() {
	flag.Parse()
	if !*debug {
		log.SetOutput(io.Discard)
	}
	log.Println("hi", flag.Args())

	// have a single arg

	log.Println("filename", *filename)

	cwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("can't get current directory: %v", err)
	}

	targetfile := filepath.Join(cwd, *filename)
	log.Println(targetfile)

	win, err := acme.NewOpen(targetfile)
	if err != nil {
		log.Fatalf("NewOpen failed: %v", err)
	}

	if *hr {
		if err := win.HR('─'); err != nil {
			log.Fatalf("HR failed: %v", err)
		}
	}

	ww := win.NewWriter("body")
	if _, err := io.Copy(ww, os.Stdin); err != nil {
		log.Fatalf("can't copy stdin to %s: %v", targetfile, err)
	}
}
