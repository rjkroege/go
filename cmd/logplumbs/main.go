package main

import (
	"bufio"
	"log"
	"os"
	"strings"

	"9fans.net/go/plan9"
	"9fans.net/go/plumb"
	"github.com/goforj/godump"
)

func main() {
	fid, err := plumb.Open("edit", plan9.OREAD)
	if err != nil {
		log.Fatalf("can't open plumber: %v", err)
	}

	brd := bufio.NewReader(fid)

	for {
		// dumb. don't abuse the GC like this.
		m := new(plumb.Message)
		err := m.Recv(brd)
		if err != nil {
			log.Fatalf("recv: %s", err)
		}

		godump.Dump(m)

		if filename, likelymy := likelymyplumbrequest(m, "/Users/rjkroege/.go-mod/9fans.net/go@v0.0.3/plumb/plumb.go:43"); likelymy {
			log.Printf("filename: %q", filename)
		}

	}
}

// likelymyplumbrequest applies some heuristics to determine if this
// message likely corresponds to the just made plumb edit request and
// returns the filename that the plumber asked Acme to open.
func likelymyplumbrequest(msg *plumb.Message, arg string) (string, bool) {
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("aww shucks! %v", err)
	}
	plumbedfname := string(msg.Data)
	myreq := (msg.Dir == cwd && strings.HasPrefix(arg, plumbedfname))
	return plumbedfname, myreq
}
