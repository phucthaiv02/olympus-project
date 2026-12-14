// Package fvr2 probes func values crossing between Go and Python.
package fvr2

import (
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-python/gopy/_examples/fvr2/sub"
)

type IntFn func(int) int

func (f IntFn) Twice(x int) int { return f(f(x)) }

type OtherFn func(int) int

type StrFn func(s string, b bool, f float64, u uint) string
type FloatFn func(s string, b bool, f float64, u uint) float64
type VarFn func(xs ...int) int
type HigherFn func(f IntFn, x int) int
type Pt struct{ X int }
type PtFn func(p *Pt) int
type ErrFn func(x int) (int, error)
type MkFn func(n int) IntFn

func Counter() func() int {
	n := 0
	return func() int { n++; return n }
}

func CounterErr(fail bool) (func() int, error) {
	if fail {
		return nil, errors.New("boom")
	}
	return Counter(), nil
}

type S struct {
	F IntFn
	G func(int) int
	N int
}

func NewS() *S { return &S{F: func(x int) int { return x + 100 }, N: 1} }

func (s *S) Get() IntFn { return s.F }
func (s *S) CallF(x int) int {
	if s.F == nil {
		return -1
	}
	return s.F(x)
}
func (s *S) CallG(x int) int {
	if s.G == nil {
		return -1
	}
	return s.G(x)
}

var V IntFn = func(x int) int { return x * 3 }
var U func(int) int

func CallV(x int) int {
	if V == nil {
		return -1
	}
	return V(x)
}
func CallU(x int) int {
	if U == nil {
		return -1
	}
	return U(x)
}

func Mk(n int) IntFn { return func(x int) int { return x + n } }

func Slice() []IntFn { return []IntFn{Mk(1), nil, Mk(3)} }
func Arr() [2]IntFn  { return [2]IntFn{Mk(10), Mk(20)} }
func Map() map[string]IntFn {
	return map[string]IntFn{"a": Mk(1), "b": Mk(2)}
}

func CallAll(fs []IntFn, x int) int {
	t := 0
	for _, f := range fs {
		if f != nil {
			t += f(x)
		}
	}
	return t
}

func CallMap(m map[string]IntFn, k string, x int) int {
	f := m[k]
	if f == nil {
		return -1
	}
	return f(x)
}

// GiveFunc passes a Go func value to a Python callback.
func GiveFunc(cb func(f IntFn, x int) int, x int) int {
	return cb(func(y int) int { return y * 10 }, x)
}

func Apply(f IntFn, x int) int { return f(x) }
func ApplyU(f func(int) int, x int) int { return f(x) }
func ApplyStr(f StrFn) string { return f("a", true, 1.5, 7) }
func ApplyFloat(f FloatFn) float64 { return f("abc", true, 1.5, 7) }
func ApplyPt(f PtFn) int { return f(&Pt{X: 42}) }
func ApplyHigher(h HigherFn, x int) int { return h(func(y int) int { return y + 1 }, x) }
func ApplyOp(o sub.Op) int { return o(3, 4) }

func Two(f, g IntFn, x int) int { return f(x) + g(x) }
func Three(f IntFn, x int, g func(int) int) int { return f(x) * g(x) }

func GetStr() StrFn {
	return func(s string, b bool, f float64, u uint) string {
		if b {
			return s + "!" + time.Duration(int64(f*1e9)).String() + string(rune('0'+u))
		}
		return s
	}
}
func GetVar() VarFn {
	return func(xs ...int) int {
		t := 0
		for _, x := range xs {
			t += x
		}
		return t
	}
}
func GetHigher() HigherFn { return func(f IntFn, x int) int { return f(x) + 1 } }
func GetErr() ErrFn {
	return func(x int) (int, error) {
		if x < 0 {
			return 0, errors.New("neg")
		}
		return x * 2, nil
	}
}
func GetPt() PtFn  { return func(p *Pt) int { return p.X } }
func GetMk() MkFn  { return Mk }
func GetOp() sub.Op { return sub.Add() }
func NewPt(x int) *Pt { return &Pt{X: x} }

func NilFn() IntFn                          { return nil }
func IsNil(f IntFn) bool                    { return f == nil }
func Identity(f IntFn) IntFn                { return f }
func IdentityU(f func(int) int) func(int) int { return f }
func ToNamed(f func(int) int) IntFn         { return f }
func ToUnnamed(f IntFn) func(int) int       { return f }
func Wrap(f IntFn) IntFn                    { return func(x int) int { return f(x) } }

// --- keep / goroutines ---

var mu sync.Mutex
var kept IntFn

func Keep(f IntFn) { mu.Lock(); kept = f; mu.Unlock() }
func Kept() IntFn  { mu.Lock(); defer mu.Unlock(); return kept }
func DropKept()    { mu.Lock(); kept = nil; mu.Unlock() }
func CallKept(x int) int {
	mu.Lock()
	f := kept
	mu.Unlock()
	return f(x)
}

// CallKeptGoroutine calls the kept func from a new goroutine.
func CallKeptGoroutine(x int) int {
	ch := make(chan int)
	f := Kept()
	go func() { ch <- f(x) }()
	return <-ch
}

// CallKeptMany calls the kept func from n goroutines, m times each, and returns the sum.
func CallKeptMany(n, m int) int64 {
	f := Kept()
	var t int64
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < m; j++ {
				atomic.AddInt64(&t, int64(f(1)))
			}
		}()
	}
	wg.Wait()
	return t
}

var bgCount int64

// StartBackground starts n goroutines that keep calling the kept func forever.
func StartBackground(n int) {
	f := Kept()
	for i := 0; i < n; i++ {
		go func() {
			for {
				f(1)
				atomic.AddInt64(&bgCount, 1)
			}
		}()
	}
}
func BgCount() int64 { return atomic.LoadInt64(&bgCount) }

// Discard takes a func and drops it.
func Discard(f IntFn) {}

func GC() {
	runtime.GC()
	runtime.GC()
	time.Sleep(20 * time.Millisecond)
	runtime.GC()
}

// many kept
var keptMany []IntFn

func KeepAppend(f IntFn) { mu.Lock(); keptMany = append(keptMany, f); mu.Unlock() }
func ClearMany()         { mu.Lock(); keptMany = nil; mu.Unlock() }

// --- KeepAlive race probe ---
var kept2 IntFn
var fireRes = make(chan int, 1)

func Keep2(f IntFn) { kept2 = f }

func fireCall(g IntFn, x int) {
	time.Sleep(50 * time.Millisecond)
	fireRes <- g(x)
}

// Fire drops kept2 and calls it, once, from a goroutine, after a delay.
func Fire(x int) {
	g := kept2
	kept2 = nil
	go fireCall(g, x)
}
func FireResult() int { return <-fireRes }

var churning int32

// StartChurn runs the Go GC every millisecond.
func StartChurn() {
	if !atomic.CompareAndSwapInt32(&churning, 0, 1) {
		return
	}
	go func() {
		for {
			runtime.GC()
			time.Sleep(time.Millisecond)
		}
	}()
}

// Sum is a plain callback taker, as in the pre-existing callbacks example.
func Sum(f func(int) int, n int) int {
	t := 0
	for i := 0; i < n; i++ {
		t += f(i)
	}
	return t
}

// Plain is a function without func values.
func Plain(x int) int { return x + 1 }
