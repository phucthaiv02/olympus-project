package main

import (
	"fmt"
	"unsafe"
)

const LLGoFiles = "_wrap/m.c"

//go:linkname szZ C.szZ
func szZ() uintptr

//go:linkname alZ C.alZ
func alZ() uintptr

//go:linkname szOuter C.szOuter
func szOuter() uintptr

//go:linkname alOuter C.alOuter
func alOuter() uintptr

//go:linkname szW C.szW
func szW() uintptr

//go:linkname offWt C.offWt
func offWt() uintptr

//go:linkname offWu C.offWu
func offWu() uintptr

//llgo:union
type Z struct {
	A [0]int64
	B [3]uint8
}

//llgo:union
type In struct {
	X int16
	Y [3]uint8
}

//llgo:union
type Outer struct {
	In
	Z int32
	W [5]uint8
}

type W struct {
	K int8
	Outer
	T int8
}

//llgo:union
type Blank struct {
	_ int64
	F float32
}

func (o *Outer) SetZ(z int32) { o.Z = z }

func f1() any {
	//llgo:union
	type L struct {
		A int32
		B int64
	}
	var l L
	l.B = -1
	return l
}

func f2() any {
	type L struct {
		A int32
		B int64
	}
	return L{A: 1, B: 2}
}

func main() {
	var z Z
	fmt.Println("Z", unsafe.Sizeof(z), unsafe.Alignof(z), "clang", szZ(), alZ())
	var o Outer
	fmt.Println("Outer", unsafe.Sizeof(o), unsafe.Alignof(o), "clang", szOuter(), alOuter())
	var w W
	fmt.Println("W", unsafe.Sizeof(w), unsafe.Offsetof(w.Outer), unsafe.Offsetof(w.T), "clang", szW(), offWu(), offWt())
	fmt.Println("promoted offsets", unsafe.Offsetof(w.Z), unsafe.Offsetof(w.X), unsafe.Offsetof(w.Y))
	w.SetZ(0x01020304)
	fmt.Println("promoted via embedded", w.X, w.Y, w.W, w.In.X)
	w.Y[2] = 9
	fmt.Println("after write", fmt.Sprintf("%#x", w.Z))
	var b Blank
	b.F = 1
	b2 := b
	fmt.Println("Blank", unsafe.Sizeof(b), b == b2)
	// two local types with the same name and fields in different functions: one union, one plain struct
	fmt.Printf("local union %+v\n", f1())
	fmt.Printf("local struct %+v\n", f2())
}
