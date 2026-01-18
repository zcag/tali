package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zcag/tali/internal/counter"
	"github.com/zcag/tali/internal/ui"
)

func main() {
	lines, errCh := ui.ReadLines(os.Stdin)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	c := counter.New()
	u := ui.New()

	for {
		select {
		case line, ok := <-lines:
			if !ok {
				if err := <-errCh; err != nil {
					fmt.Fprintln(os.Stderr, err)
					os.Exit(1)
				}
				u.PrintFull(c.Sorted())
				return
			}
			c.Add(line)

		case <-ticker.C:
			u.DrawLive(c.Sorted(), c.Total())

		case <-sigCh:
			u.PrintFull(c.Sorted())
			return
		}
	}
}
