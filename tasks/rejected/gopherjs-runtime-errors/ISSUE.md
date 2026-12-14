# Run-time panics in GopherJS programs don't match the errors gc produces

(Local issue, written for this task; not posted to GitHub.)

I have a small job runner that compiles to both native Go and GopherJS. Each job
runs under `defer func() { if r := recover(); r != nil { ... } }()`; the handler
checks `r.(runtime.Error)`, logs `err.Error()` and moves on to the next job. The
log lines are compared between the two builds in CI. Under GopherJS several
failures either don't panic at all, panic with a value that is not a
`runtime.Error`, or panic with a different message.

## Examples (GopherJS @ c60e599, read from the compiler and prelude; gc = `go run`, Go 1.21)

```go
s := "abc"
i := 5
_ = s[i]          // gc: panics, runtime error with index and length
                  // GopherJS: no panic, the value is NaN converted to a byte
                  // (compiler/expressions.go: string index is `s.charCodeAt(i)`, no bounds check)

a := []int{1, 2, 3}
_ = a[i]          // gc: message says which index and which length
                  // GopherJS: "runtime error: index out of range" only (compiler/utils.go rangeCheck)
_ = a[1:i]        // gc: says which bound, the value and the capacity
                  // GopherJS: "runtime error: slice bounds out of range" (prelude $subslice / $substring)

n := -1
_ = 1 << n        // gc: panics (negative shift amount)
                  // GopherJS: no panic, 32-bit and 64-bit paths both treat the count as unsigned

var c chan int
close(c)          // gc: panics (close of nil channel)
                  // GopherJS: no panic; the shared nil channel object is marked closed,
                  // so a later send on *any* nil channel panics "send on closed channel"

var m map[string]int
m["x"] = 1        // gc: recover() gives a runtime.Error whose text has no "runtime error: " prefix
                  // GopherJS: same text but with the prefix (all channel/map messages go through one helper)

k := map[any]int{}
k[[]int{1}] = 1   // gc: runtime error, hash of unhashable type
                  // GopherJS: JavaScript TypeError (keyFor is undefined), recovered as *js.Error

var x any = "s"
_ = x.(int)       // gc: message names the static interface type
                  // GopherJS: the interface is always printed as "interface" (types.js $assertType passes nil)

var e error
f := e.Error      // gc: panics here (nil pointer dereference)
                  // GopherJS: no panic until f is called ($methodVal binds the nil-interface stub)
```

Also: the slice-to-array-pointer conversion uses one text in `$sliceToGoArray`
and a different text in the array conversion path; nil-interface method calls made
through a type parameter give a different message (gorepo known failure
`typeparam/issue51521.go`, issue #563).

## Expected

Every run-time error of the Go spec panics at the operation that causes it, and
`recover()` returns a value that satisfies `runtime.Error` with exactly the same
`Error()` text as gc. After recovering, the program prints the same as with gc.

## Why this is expected

- The Go spec defines these as run-time panics; `runtime.Error` is the documented
  type of such values; programs and the Go test suite (`test/recover2.go`,
  `fixedbugs/issue30116.go`, `issue19113.go`, `typeparam/issue51521.go`, all listed
  as known failures in `tests/gorepo/run.go`) check the text.
- GopherJS already ports `runtime.TypeAssertionError`, `PanicNilError` and the
  `errorString` type, and already reproduces gc's texts for divide by zero, nil
  pointer dereference, comparing uncomparable interfaces and `makeslice`. The
  remaining cases are the gaps above.
- A maintainer on #563: "it's not correct behavior according to the Go spec ...
  There may be Go code that relies on the above behavior triggering a panic and
  then recovering it, such a program would behave incorrectly."
