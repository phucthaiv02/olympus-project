# runtime: native programs hang forever instead of reporting `all goroutines are asleep - deadlock!`

(Local issue, written for this task; not posted to GitHub.)

I ported a small worker pool to LLGo and made a mistake in it: the result
channel was never closed, so `main` blocked forever in `for r := range results`.
With `go run` I get the usual crash at once:

```
fatal error: all goroutines are asleep - deadlock!

goroutine 1 [chan receive]:
main.main()
        /tmp/pool/main.go:31 +0x...
exit status 2
```

The same program built with `llgo build` (linux/amd64, native target) just sits
there at 0% CPU until CI kills it after the job timeout, with no output at all.

Minimal reproductions, all of which crash with gc and hang with LLGo:

```go
func main() { ch := make(chan int); <-ch }                  // chan receive
func main() { var mu sync.Mutex; mu.Lock(); mu.Lock() }     // sync.Mutex.Lock
func main() { var wg sync.WaitGroup; wg.Add(1); wg.Wait() } // sync.WaitGroup.Wait
func main() { select {} }                                   // select (no cases)
```

## Why this looks like a bug, not a missing extra

- LLGo already prints exactly this message on its Wasm targets
  (`runtime/internal/runtime/proc_wasm.go`, `proc_wasm_workers.go`,
  `host_events_js.go`), and CI checks it there (`dev/test_wasm_single_worker.sh`,
  case `scheduler-deadlock`).
- On native targets the runtime already keeps a goroutine count and excludes its
  own service goroutines (finalizer, GC worker, timer scheduler) from it, but only
  uses it for the `no goroutines (main called runtime.Goexit) - deadlock!` case.
  When `main` itself is blocked nothing ever checks.
- `testing/synctest` on native targets already knows when every goroutine of a
  bubble is durably blocked (`deadlock: all goroutines in bubble are blocked`),
  so the runtime can tell blocked from running goroutines inside a bubble, just
  not for the whole program.

## Expected behaviour

Same as gc: when every goroutine is blocked forever on a channel operation,
`select`, `sync.Mutex`/`RWMutex` locking, `WaitGroup.Wait` or `Cond.Wait`, the
program prints `fatal error: all goroutines are asleep - deadlock!` to stderr
and exits with status 2. It is a fatal error, not a panic, so deferred calls do
not run and `recover` cannot stop it.

It must not fire while anything can still make progress:

- a goroutine is running, or is inside a system call or a C function (reading
  stdin, `C.sleep`, ...);
- a timer is still waiting to fire (`time.Sleep`, `time.After`,
  `time.AfterFunc`, a running `time.Ticker`).

And it must not fire spuriously in busy programs that hand values back and forth
through channels, mutexes, `WaitGroup` and `Cond` between many goroutines.

## Not asked for

The goroutine dump that gc prints after the first line, and the Wasm targets
(they already report it).
