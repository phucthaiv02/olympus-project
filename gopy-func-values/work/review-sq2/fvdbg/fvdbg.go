// Package fvdbg: synchronous callbacks plus a watchdog that dumps all goroutines.
package fvdbg

import (
	"os"
	"runtime"
	"time"
)

func Apply(f func(int) int, x int) int { return f(x) }

// Watchdog dumps every goroutine's stack to stderr after sec seconds and exits with code 3.
func Watchdog(sec int) {
	go func() {
		time.Sleep(time.Duration(sec) * time.Second)
		buf := make([]byte, 8<<20)
		n := runtime.Stack(buf, true)
		os.Stderr.Write(buf[:n])
		os.Exit(3)
	}()
}
