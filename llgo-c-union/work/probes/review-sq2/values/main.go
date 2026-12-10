package main

import (
	"fmt"
	"math"
	"unsafe"
)

var fails int

func ck(what string, got, want any) {
	if fmt.Sprint(got) != fmt.Sprint(want) {
		fails++
		fmt.Printf("FAIL %s: got %v want %v\n", what, got, want)
	}
}

//llgo:union
type V struct {
	I int32
	D float64
	P *byte
	B [8]uint8
}

//llgo:union
type U2 struct {
	A uint16
	C [3]uint8
}

type Odd struct {
	X int8
	U U2
	Y int8
	V V
	Z int8
}

type Arr struct {
	K  int8
	Us [3]U2
}

//go:noinline
func mkV(d float64) V {
	var v V
	v.D = d
	return v
}

//go:noinline
func mkOdd() Odd {
	var o Odd
	o.U.C = [3]uint8{1, 2, 3}
	o.V.I = -2
	o.X, o.Y, o.Z = 7, 8, 9
	return o
}

func (v V) Bits() uint64     { return *(*uint64)(unsafe.Pointer(&v.B)) }
func (v *V) SetD(d float64)  { v.D = d }
func (v V) Lo() int32        { return v.I }

type Getter interface{ Lo() int32 }

type Box[T any] struct {
	pad int8
	v   T
}

func ident[T any](x T) T { return x }

func setD[T interface{ ~struct {
	I int32
	D float64
	P *byte
	B [8]uint8
} }](x *T, d float64) {
	(*V)(unsafe.Pointer(x)).D = d
}

func sumI(vs []V) int64 {
	var s int64
	for _, v := range vs { // value copy, Field on value
		s += int64(v.I)
	}
	return s
}

func loopStress() int64 {
	var s int64
	arr := [4]V{mkV(1), mkV(2), mkV(3), mkV(4)}
	for i := 0; i < 20_000_000; i++ {
		v := arr[i&3]
		s += int64(v.B[7])
	}
	return s
}

func local() {
	//llgo:union
	type L struct {
		F float32
		U uint32
	}
	var l L
	l.F = 1
	ck("local type size", unsafe.Sizeof(l), 4)
	ck("local type reinterpret", fmt.Sprintf("%#x", l.U), "0x3f800000")
	ll := []L{{F: 2}, {U: 0x40400000}}
	ck("local slice", fmt.Sprint(ll[0].U == 0x40000000, ll[1].F), "true 3")
}

func localGeneric[T any](x T) uintptr {
	//llgo:union
	type L struct {
		X T
		B uint8
	}
	var l L
	l.X = x
	return unsafe.Sizeof(l)*100 + uintptr(l.B)
}

func main() {
	d := 1.5
	want := math.Float64bits(d)
	// size/align/offset
	var v V
	ck("sizeof V", unsafe.Sizeof(v), 8)
	ck("alignof V", unsafe.Alignof(v), 8)
	ck("offsets V", fmt.Sprint(unsafe.Offsetof(v.I), unsafe.Offsetof(v.D), unsafe.Offsetof(v.P), unsafe.Offsetof(v.B)), "0 0 0 0")
	var o Odd
	// C: struct { int8 x; union{uint16 a; uint8 c[3];} u; int8 y; union V v; int8 z; }
	ck("Odd layout", fmt.Sprint(unsafe.Sizeof(o), unsafe.Offsetof(o.U), unsafe.Offsetof(o.Y), unsafe.Offsetof(o.V), unsafe.Offsetof(o.Z)), "24 2 6 8 16")
	var a Arr
	ck("Arr layout", fmt.Sprint(unsafe.Sizeof(a), unsafe.Offsetof(a.Us)), "14 2")
	// direct write/read
	v.D = d
	ck("direct", v.Bits(), want)
	ck("direct B", v.B[7], byte(want>>56))
	ck("direct I", uint32(v.I), uint32(want))
	// pointer
	p := &v
	p.I = 0x01020304
	ck("ptr I write then D bits", math.Float64bits(p.D), want&^0xffffffff|0x01020304)
	// value return (getField on value)
	ck("value return field", mkV(d).B[6], byte(want>>48))
	ck("value return I", mkV(-0.0).I, 0)
	ck("value return B neg zero", mkV(math.Copysign(0, -1)).B[7], 0x80)
	// odd offset nested
	oo := mkOdd()
	ck("odd A", oo.U.A, 0x0201)
	ck("odd D bits", fmt.Sprintf("%#x", math.Float64bits(oo.V.D)), "0xfffffffe")
	ck("odd X Y Z", fmt.Sprint(oo.X, oo.Y, oo.Z), "7 8 9")
	po := &oo
	po.V.B[4] = 0xAA
	ck("odd via ptr", fmt.Sprintf("%#x", uint64(po.V.Bits())), "0xaafffffffe")
	// arrays
	a.Us[1].A = 0xBEEF
	a.Us[2].C[2] = 5
	ck("array elems", fmt.Sprint(a.Us[1].C, a.Us[2].C, a.Us[0].A), "[239 190 0] [0 0 5] 0")
	// array of union value semantics
	vs := []V{mkV(1), mkV(2)}
	vs[0].I = 7
	ck("slice sum", sumI(vs), int64(7)+int64(uint32(math.Float64bits(2))))
	// methods
	var g Getter = mkV(d)
	ck("iface method", g.Lo(), int32(uint32(want)))
	v2 := V{}
	v2.SetD(d)
	f := v2.Bits
	ck("method value", f(), want)
	// generics
	b := Box[V]{v: mkV(d)}
	ck("generic box", b.v.B[7], byte(want>>56))
	ck("generic box size", unsafe.Sizeof(b), 16)
	ck("generic ident", ident(mkV(d)).Bits(), want)
	b2 := Box[U2]{}
	b2.v.A = 0x0102
	ck("generic box U2", fmt.Sprint(unsafe.Sizeof(b2), unsafe.Offsetof(b2.v), b2.v.C), "6 2 [2 1 0]")
	var w V
	setD(&w, d)
	ck("generic constraint", w.Bits(), want)
	// interfaces
	var e any = mkV(d)
	ck("iface assert", e.(V).Bits(), want)
	e2 := any(oo)
	ck("iface struct w/ union", e2.(Odd).V.I, -2)
	// maps with union values
	m := map[int]V{1: mkV(d)}
	ck("map value field", m[1].B[7], byte(want>>56))
	mu := map[string]Odd{"a": oo}
	ck("map value odd", mu["a"].U.A, 0x0201)
	// channels
	ch := make(chan Odd, 1)
	ch <- oo
	r := <-ch
	ck("chan", fmt.Sprint(r.U.C, r.V.I, r.Z), "[1 2 3] -2 9")
	// closures, defer, goroutine
	cl := func() uint64 { return v2.Bits() }
	ck("closure", cl(), want)
	done := make(chan uint8)
	go func(x Odd) { done <- x.U.C[2] }(oo)
	ck("goroutine arg", <-done, 3)
	func() {
		defer func(x V) { ck("defer arg", x.B[7], byte(want>>56)) }(mkV(d))
	}()
	// multiple returns
	two := func() (V, Odd) { return mkV(d), oo }
	x1, x2 := two()
	ck("tuple", fmt.Sprint(x1.B[7], x2.U.A), fmt.Sprint(byte(want>>56), 0x0201))
	// composite literals at runtime
	n := int32(5)
	lit := V{I: n}
	ck("runtime literal", lit.B, [8]uint8{5, 0, 0, 0, 0, 0, 0, 0})
	lit2 := Odd{X: 1, U: U2{C: [3]uint8{9, 8, 7}}, V: V{D: d}, Z: 3}
	ck("runtime nested literal", fmt.Sprint(lit2.U.A, lit2.V.Bits() == want, lit2.Z), "2057 true 3")
	arrLit := [3]V{{I: n}, 2: {D: d}}
	ck("runtime array literal", fmt.Sprint(arrLit[0].B[0], arrLit[1].Bits(), arrLit[2].Bits() == want), "5 0 true")
	// copying through assignment
	cp := oo
	cp.V.D = 0
	ck("copy independent", oo.V.I, -2)
	// local types
	local()
	ck("local generic int64", localGeneric[int64](1), 801)
	ck("local generic [3]uint8", localGeneric([3]uint8{4, 5, 6}), 304)
	// loop stress: field read of union value in a hot loop
	ck("loop stress", loopStress(), int64(20_000_000/4)*int64(byte(math.Float64bits(1)>>56)+byte(math.Float64bits(2)>>56)+byte(math.Float64bits(3)>>56)+byte(math.Float64bits(4)>>56)))
	fmt.Println("values done, fails =", fails)
}
