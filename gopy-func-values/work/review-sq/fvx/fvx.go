// Package fvx uses func types from package sub, and other edge forms.
package fvx

import (
	"github.com/go-python/gopy/_examples/fvx/sub"
	"runtime"
)

type Item struct{ N int }

// MapPtr is a map with pointer values, to compare constructors with.
var MapPtr = map[string]*Item{}

// MapFn is a map with func values.
var MapFn = map[string]func(int) int{}

// UseCb takes a sub.Cb.
func UseCb(f sub.Cb, x int) int { return f(x) }

// MakeCb returns a sub.Cb.
func MakeCb(k int) sub.Cb { return sub.Make(k) }

// IdentCb returns f.
func IdentCb(f sub.Cb) sub.Cb { return f }

// ToSub converts an unnamed func to sub.Cb.
func ToSub(f func(int) int) sub.Cb { return f }

// Pred has a bool result and string param.
type Pred func(s string) bool

// Filter returns the strings p accepts.
func Filter(p Pred, ss []string) []string {
	var r []string
	for _, s := range ss {
		if p(s) {
			r = append(r, s)
		}
	}
	return r
}

// FloatFn has float params.
type FloatFn func(a float64, b float32) float64

func ApplyF(f FloatFn) float64 { return f(1.5, 2.5) }

// UFn has unsigned params.
type UFn func(a uint8, b uint64) uint32

func ApplyU(f UFn) uint32 { return f(200, 5) }

// GC runs the Go GC.
func GC() { runtime.GC(); runtime.GC() }

// Hops passes f through several Go hops.
func Hops(f func(int) int) func(int) int {
	var a sub.Cb = f
	b := func(int) int(a)
	m := map[int]func(int) int{1: b}
	s := []func(int) int{m[1]}
	return s[0]
}
