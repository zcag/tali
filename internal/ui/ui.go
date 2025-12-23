package ui

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/zcag/tali/internal/counter"
)

type UI struct{}

func New() UI { return UI{} }

func ReadLines(r io.Reader) (<-chan string, <-chan error) {
	out := make(chan string, 4096)
	errCh := make(chan error, 1)

	go func() {
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 0, 64*1024), 1024*1024) // up to 1MiB lines
		for sc.Scan() {
			out <- sc.Text()
		}
		close(out)
		errCh <- sc.Err()
	}()

	return out, errCh
}

func (UI) DrawLive(es []counter.Entry, total int) {
	rows := termRows()

	// clear + cursor home
	fmt.Print("\033[H\033[2J")

	if rows <= 1 {
		return
	}

	show := rows - 2
	if show > len(es) {
		show = len(es)
	}

	start := len(es) - show
	if start < 0 {
		start = 0
	}

	shown := 0
	for i := start; i < len(es); i++ {
		shown += es[i].N
	}

	hiddenKeys := start
	if hiddenKeys > 0 {
		fmt.Printf("%7d <others: %d keys>\n", total-shown, hiddenKeys)
	}

	for i := start; i < len(es); i++ {
		fmt.Printf("%7d %s\n", es[i].N, es[i].S)
	}

	if hiddenKeys == 0 {
		fmt.Println()
	}
}


func (UI) PrintFull(es []counter.Entry) {
	for _, e := range es {
		fmt.Printf("%7d %s\n", e.N, e.S)
	}
	_ = os.Stdout.Sync()
}
