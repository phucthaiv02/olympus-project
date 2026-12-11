// Package parbase calls a python callback from several goroutines before returning.
package parbase

import "sync"

func Par(n int, f func(x int) int) int {
	var mu sync.Mutex
	t := 0
	var wg sync.WaitGroup
	for g := 0; g < n; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				v := f(1)
				mu.Lock()
				t += v
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return t
}
