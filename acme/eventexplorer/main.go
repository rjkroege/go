// Eventexplorer attaches to an existing acme window and logs, in a
// readable form, every message acme sends on that window's event file.
//
// Usage:
//
//	eventexplorer [-q] [-x] [winid]
//
// If winid is omitted, $winid is used, so running eventexplorer from a
// win(1) window or via a middle click in a tag explores that window.
//
// Opening a window's event file takes over button 2 and button 3 actions
// in that window (see acme(4)). To keep the window behaving normally,
// eventexplorer writes every execute (X, x) and look (L, l) event back to
// acme, which then performs the default action. Insert and delete events
// (I, i, D, d) are notifications of changes acme has already made and
// need no reply.
//
// Known limitation: acme's event write-back interface has no way to pass
// a chorded (2-1) argument, so a chorded execute is replayed without its
// argument. This is a limitation of acme, not of eventexplorer.
//
// Acme allows only one reader of a window's event file at a time, so
// eventexplorer cannot attach to a window that another program (such as
// win or Watch) is already managing.
//
// Interrupt eventexplorer (or delete the window) to stop. Closing the
// event file returns the window to its ordinary behaviour.
package main // import "9fans.net/go/acme/eventexplorer"

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"9fans.net/go/acme"
)

var (
	quiet   = flag.Bool("q", false, "omit insert/delete events from the log")
	noFetch = flag.Bool("x", false, "do not fetch elided text (>=256 chars) of body events from the window")
)

func usage() {
	fmt.Fprintf(os.Stderr, "usage: eventexplorer [-q] [-x] [winid]\n")
	flag.PrintDefaults()
	os.Exit(2)
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("eventexplorer: ")
	flag.Usage = usage
	flag.Parse()

	var idstr string
	switch flag.NArg() {
	case 0:
		idstr = os.Getenv("winid")
		if idstr == "" {
			log.Print("no window id given and $winid not set")
			usage()
		}
	case 1:
		idstr = flag.Arg(0)
	default:
		usage()
	}
	id, err := strconv.Atoi(idstr)
	if err != nil {
		log.Fatalf("bad window id %q", idstr)
	}

	win, err := acme.Open(id, nil)
	if err != nil {
		log.Fatalf("open window %d: %v", id, err)
	}
	if err := win.OpenEvent(); err != nil {
		log.Fatalf("open window %d event file (is another program using it?): %v", id, err)
	}

	name := fmt.Sprint(id)
	if tag, err := win.ReadAll("tag"); err == nil {
		if f := strings.Fields(string(tag)); len(f) > 0 {
			name = fmt.Sprintf("%d %s", id, f[0])
		}
	}
	fmt.Printf("eventexplorer: attached to window %s\n", name)

	ex := &explorer{win: win, out: os.Stdout}
	for {
		e, err := win.ReadEvent()
		if err != nil {
			fmt.Printf("eventexplorer: detached (%v)\n", err)
			return
		}
		ex.handle(e)
	}
}

type explorer struct {
	win *acme.Win
	out io.Writer
}

// handle logs e and, if it is an execute or look event, writes it back so
// that acme performs the action it would have performed without us.
func (x *explorer) handle(e *acme.Event) {
	needsReply := strings.ContainsRune("xXlL", e.C2)
	if *quiet && !needsReply {
		return
	}
	x.log(e)
	if !needsReply {
		return
	}
	if err := x.win.WriteEvent(e); err != nil {
		fmt.Fprintf(x.out, "%14s ! write-back failed: %v\n", "", err)
		return
	}
	note := "written back; acme performs default action"
	if e.Flag&8 != 0 {
		note += " (chorded argument not forwarded)"
	}
	fmt.Fprintf(x.out, "%14s → %s\n", "", note)
}

var origins = map[rune]string{
	'E': "write to body/tag file",
	'F': "write to other window file",
	'K': "keyboard",
	'M': "mouse",
}

var kinds = map[rune]string{
	'D': "delete  body",
	'd': "delete  tag",
	'I': "insert  body",
	'i': "insert  tag",
	'L': "look    body",
	'l': "look    tag",
	'X': "execute body",
	'x': "execute tag",
}

func (x *explorer) log(e *acme.Event) {
	ts := time.Now().Format("15:04:05.000")
	origin := origins[e.C1]
	if origin == "" {
		origin = "?"
	}
	kind := kinds[e.C2]
	if kind == "" {
		kind = "unknown"
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%s  %c%c  %-13s %-26s #%d,#%d", ts, e.C1, e.C2, kind, origin, e.Q0, e.Q1)
	if e.OrigQ0 != e.Q0 || e.OrigQ1 != e.Q1 {
		fmt.Fprintf(&b, " (clicked #%d,#%d)", e.OrigQ0, e.OrigQ1)
	}
	if fl := flagNames(e); fl != "" {
		fmt.Fprintf(&b, "  flag=%d[%s]", e.Flag, fl)
	}
	fmt.Fprintln(&b)

	text, src := string(e.Text), ""
	if e.Nr == 0 && e.Q1 > e.Q0 && e.C2 != 'D' && e.C2 != 'd' {
		// acme elides text of 256 or more characters.
		text, src = x.fetch(e)
	}
	if text != "" || src != "" {
		fmt.Fprintf(&b, "%14s text%s: %s\n", "", src, quote(text))
	}
	if e.Flag&8 != 0 {
		fmt.Fprintf(&b, "%14s arg:  %s\n", "", quote(string(e.Arg)))
		fmt.Fprintf(&b, "%14s loc:  %s\n", "", quote(string(e.Loc)))
	}
	io.WriteString(x.out, b.String())
}

// fetch reads elided text for a body event from the window.
// Tag text cannot be addressed, so it is reported as elided.
func (x *explorer) fetch(e *acme.Event) (string, string) {
	n := e.Q1 - e.Q0
	if *noFetch || (e.C2 != 'I' && e.C2 != 'L' && e.C2 != 'X') {
		return "", fmt.Sprintf(" (%d chars elided)", n)
	}
	if err := x.win.Addr("#%d,#%d", e.Q0, e.Q1); err != nil {
		return "", fmt.Sprintf(" (%d chars elided; addr: %v)", n, err)
	}
	data, err := x.win.ReadAll("xdata")
	if err != nil {
		return "", fmt.Sprintf(" (%d chars elided; xdata: %v)", n, err)
	}
	return string(data), fmt.Sprintf(" (%d chars, fetched from window)", n)
}

func flagNames(e *acme.Event) string {
	var names []string
	add := func(bit int, name string) {
		if e.Flag&bit != 0 {
			names = append(names, name)
		}
	}
	switch e.C2 {
	case 'X', 'x':
		add(1, "builtin")
		add(2, "expanded")
		add(8, "chorded-arg")
	case 'L', 'l':
		add(1, "acme-can-handle")
		add(2, "expanded")
		add(4, "file-or-window")
	}
	if rest := e.Flag &^ 0xF; rest != 0 || (len(names) == 0 && e.Flag != 0) {
		names = append(names, fmt.Sprintf("unknown:%#x", e.Flag))
	}
	return strings.Join(names, ",")
}

// quote renders text on one line, truncating very long text for the log.
func quote(s string) string {
	const max = 400
	if r := []rune(s); len(r) > max {
		return strconv.Quote(string(r[:max])) + fmt.Sprintf("… (+%d chars)", len(r)-max)
	}
	return strconv.Quote(s)
}
