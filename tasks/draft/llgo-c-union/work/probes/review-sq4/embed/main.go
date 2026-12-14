package main

import (
	"fmt"
	"reflect"
	"unsafe"

	"github.com/xgo-dev/llgo/_probe/review4/embed/inner"
)

type Local struct {
	A int16
	B int16
}

//llgo:union
type E1 struct {
	inner.T
	L int64
}

//llgo:union
type E2 struct {
	*inner.T
	L uintptr
}

//llgo:union
type E3 struct {
	Local
	F float32
}

//llgo:union
type E4 struct {
	*Local
	F uintptr
}

//llgo:union
type E5 struct {
	inner.G[int16]
	F int64
}

//llgo:union
type E6 struct {
	G2[uint8]
	F int16
}

type G2[E any] struct {
	V E
	W E
}

// union whose first field is blank
//llgo:union
type E7 struct {
	_ int64
	I int8
}

// union containing a union, both orders
//llgo:union
type Inner struct {
	A int32
	B float32
}

//llgo:union
type E8 struct {
	Inner
	C [3]int16
}

type V = E3     // alias of a union
type W E3       // defined type with union underlying
type Outer struct {
	Pad byte
	E8
	Tail byte
}

type S struct {
	I int32
	D float64
}

//llgo:union
type US struct {
	I int32
	D float64
}

func main() {
	var e1 E1
	e1.L = 0x0000000200000001
	fmt.Println("E1", e1.X, e1.Y, unsafe.Sizeof(e1), reflect.TypeOf(e1).Size())
	t := &inner.T{X: 5}
	e2 := E2{T: t}
	fmt.Println("E2", e2.X, e2.L == uintptr(unsafe.Pointer(t)), unsafe.Sizeof(e2))
	var e3 E3
	e3.F = 1
	fmt.Println("E3", e3.A, e3.B, unsafe.Sizeof(e3), unsafe.Alignof(e3))
	l := &Local{A: 3}
	e4 := E4{Local: l}
	fmt.Println("E4", e4.A, unsafe.Sizeof(e4))
	var e5 E5
	e5.F = 0x0000000700000006
	fmt.Println("E5", e5.V, e5.W, unsafe.Sizeof(e5), unsafe.Alignof(e5))
	var e6 E6
	e6.F = 0x0201
	fmt.Println("E6", e6.V, e6.W, unsafe.Sizeof(e6), unsafe.Alignof(e6))
	var e7 E7
	e7.I = 9
	fmt.Println("E7", unsafe.Sizeof(e7), unsafe.Offsetof(e7.I), reflect.TypeOf(e7).Field(1).Offset)
	var e8 E8
	e8.B = 1
	fmt.Println("E8", e8.A, e8.C, unsafe.Sizeof(e8), unsafe.Alignof(e8))
	var v V
	v.F = 2
	var w W
	w.F = 2
	fmt.Println("alias/defined", v.A, v.B, w.A, w.B, unsafe.Sizeof(w), reflect.TypeOf(w).Size(), w == W(v))
	o := Outer{Pad: 1, Tail: 2}
	o.B = 1
	fmt.Println("Outer", o.Pad, o.A, o.Tail, unsafe.Sizeof(o), unsafe.Offsetof(o.E8), unsafe.Offsetof(o.Tail), unsafe.Offsetof(o.B))
	// pointer conversion between union and identical plain struct
	type Big struct {
		U    US
		Next int64
	}
	var big Big
	big.Next = 42
	ps := (*S)(&big.U)
	ps.D = 1
	fmt.Println("ptrconv Next", big.Next)
}
