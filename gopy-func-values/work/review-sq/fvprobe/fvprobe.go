// Package fvprobe probes Go func values crossing to and from Python.
package fvprobe

import (
	"errors"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
)

// IntFn is a named func type with methods.
type IntFn func(x int) int

// Twice applies f twice.
func (f IntFn) Twice(x int) int { return f(f(x)) }

// IsNilRecv reports whether the receiver is nil.
func (f IntFn) IsNilRecv() bool { return f == nil }

// OtherFn has the same signature as IntFn.
type OtherFn func(x int) int

// StrFn has mixed param kinds.
type StrFn func(s string, b bool, x float64, u uint) string

// VarFn is variadic.
type VarFn func(xs ...int) int

// Hof takes a func value.
type Hof func(f IntFn) int

// ErrFn returns an error too.
type ErrFn func(x int) (int, error)

// MkFn returns a struct pointer.
type MkFn func(name string) *Holder

// Visitor is a callback that receives a func value.
type Visitor func(f IntFn, x int) int

func Counter() func() int {
	n := 0
	return func() int { n++; return n }
}

func CounterErr(fail bool) (func() int, error) {
	if fail {
		return nil, errors.New("no counter")
	}
	return Counter(), nil
}

func NilFn() func() int  { return nil }
func NilNamed() IntFn     { return nil }
func Adder(k int) IntFn   { return func(x int) int { return x + k } }
func AdderU(k int) func(int) int { return func(x int) int { return x + k } }
func Apply(f IntFn, x int) int { return f(x) }
func ApplyU(f func(int) int, x int) int { return f(x) }
func ApplyOther(f OtherFn, x int) int { return f(x) }
func Ident(f IntFn) IntFn { return f }
func IdentU(f func(int) int) func(int) int { return f }
func IsNil(f IntFn) bool { return f == nil }
func ToOther(f IntFn) OtherFn { return OtherFn(f) }

type Holder struct {
	F    IntFn
	G    func() int
	Name string
}

func NewHolder(name string) *Holder { return &Holder{Name: name} }
func (h *Holder) Call(x int) int { return h.F(x) }
func (h *Holder) Get() IntFn     { return h.F }
func (h *Holder) Set(f IntFn)    { h.F = f }
func (h *Holder) CallG() int     { return h.G() }

var V IntFn
var VU func(int) int

func CallV(x int) int  { return V(x) }
func CallVU(x int) int { return VU(x) }
func VIsNil() bool     { return V == nil }

var Slice []IntFn
var Arr [2]IntFn
var Map map[string]IntFn

func CallSlice(i, x int) int     { return Slice[i](x) }
func CallArr(i, x int) int       { return Arr[i](x) }
func CallMap(k string, x int) int { return Map[k](x) }
func MakeSlice() []IntFn         { return []IntFn{Adder(1), Adder(2)} }
func MakeMap() map[string]IntFn  { return map[string]IntFn{"a": Adder(100)} }
func SumSlice(s []IntFn, x int) int {
	t := 0
	for _, f := range s {
		t += f(x)
	}
	return t
}
func CallMapArg(m map[string]IntFn, k string, x int) int { return m[k](x) }

func Visit(v Visitor) int { return v(Adder(10), 5) }

var kept []IntFn
var keptMu sync.Mutex

func Keep(f IntFn) {
	keptMu.Lock()
	kept = append(kept, f)
	keptMu.Unlock()
}
func KeptLast() IntFn {
	keptMu.Lock()
	defer keptMu.Unlock()
	return kept[len(kept)-1]
}
func NumKept() int { keptMu.Lock(); defer keptMu.Unlock(); return len(kept) }
func DropKept()    { keptMu.Lock(); kept = nil; keptMu.Unlock() }

// CallKeptConcurrent calls every kept func from n goroutines, m times each.
func CallKeptConcurrent(n, m int) int {
	keptMu.Lock()
	fs := append([]IntFn(nil), kept...)
	keptMu.Unlock()
	var total int64
	var wg sync.WaitGroup
	for g := 0; g < n; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < m; i++ {
				for _, f := range fs {
					atomic.AddInt64(&total, int64(f(1)))
				}
			}
		}()
	}
	wg.Wait()
	return int(total)
}

// CallKeptLater calls the last kept func from a new goroutine.
func CallKeptLater(x int) int {
	f := KeptLast()
	ch := make(chan int)
	go func() { ch <- f(x) }()
	return <-ch
}

// StartBackground calls the last kept func in a goroutine forever (until stop).
var stop int32

func StartBackground() {
	f := KeptLast()
	go func() {
		for atomic.LoadInt32(&stop) == 0 {
			f(1)
			runtime.Gosched()
		}
	}()
}
func StopBackground() { atomic.StoreInt32(&stop, 1) }

func GC() {
	runtime.GC()
	runtime.GC()
}

func StrApply(f StrFn) string { return f("a", true, 1.5, 7) }
func MakeStr() StrFn {
	return func(s string, b bool, x float64, u uint) string {
		if b {
			return s + "-yes"
		}
		return s + "-no"
	}
}

func MakeVar() VarFn {
	return func(xs ...int) int {
		t := 0
		for _, x := range xs {
			t += x
		}
		return t
	}
}
func ApplyVar(f VarFn) int { return f(1, 2, 3) }

func MakeHof() Hof { return func(f IntFn) int { return f(3) } }

func MakeErrFn() ErrFn {
	return func(x int) (int, error) {
		if x < 0 {
			return 0, errors.New("negative")
		}
		return x * 2, nil
	}
}

func MakeMk() MkFn { return func(name string) *Holder { return &Holder{Name: name} } }

// MakeReflect returns a func value built by reflect.MakeFunc.
func MakeReflect(k int) IntFn {
	var f IntFn
	v := reflect.MakeFunc(reflect.TypeOf(f), func(a []reflect.Value) []reflect.Value {
		return []reflect.Value{reflect.ValueOf(int(a[0].Int()) + k)}
	})
	return v.Interface().(IntFn)
}

// Discard takes f and drops it.
func Discard(f IntFn) {}

// GCThenReflect drops nothing itself; runs GC and then makes many reflect
// funcs, returning the first one whose result is not x+k (none expected).
func GCThenReflect(k int) IntFn {
	runtime.GC()
	return MakeReflect(k)
}

var mem runtime.MemStats

func HeapObjects() int { runtime.ReadMemStats(&mem); return int(mem.HeapObjects) }
