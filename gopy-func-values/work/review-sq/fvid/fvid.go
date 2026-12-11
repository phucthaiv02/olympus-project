// Package fvid checks that a Go func value passed through python comes back as the original.
package fvid

import "unsafe"

type Op func(x int) int

func (o Op) DoubleIt(x int) int { return 2 * o(x) }

var orig Op
var origU func(int) int

func addr(f interface{}) uintptr { return (*[2]uintptr)(unsafe.Pointer(&f))[1] }

// MakeOp makes and keeps a func value.
func MakeOp() Op {
	n := 0
	orig = func(x int) int { n++; return x + n }
	return orig
}

// SameOp reports whether f is the kept func value itself.
func SameOp(f Op) bool { return addr(f) == addr(orig) }

// SameAsU reports whether f, received as an unnamed func, is the kept Op.
func SameAsU(f func(int) int) bool { return addr(f) == addr(orig) }

// MakeU makes and keeps an unnamed func value.
func MakeU() func(int) int {
	origU = func(x int) int { return -x }
	return origU
}

// SameU reports whether f, received as Op, is the kept unnamed func.
func SameU(f Op) bool { return addr(f) == addr(origU) }
