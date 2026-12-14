package main

import (
	"fmt"
	"unsafe"
)

//llgo:union
type U struct {
	I int32
	D float64
	B [3]byte
}

type S struct {
	C byte
	U U
	T byte
}

var g1 = S{C: 1, U: U{B: [3]byte{1, 2, 3}}, T: 2}
var g2 = [1000]U{0: {I: -1}, 500: {D: -2.5}, 999: {B: [3]byte{9}}}
var g3 = map[U]string{{I: 1}: "a", {D: 1}: "b"}
var x = 7
var g4 = U{I: int32(x)}
var g5 = [3]S{{U: U{I: -3}}, {U: U{D: 1e300}}, {T: 9}}

//go:noinline
func junk() uint64 {
	var a [64]uint64
	for i := range a {
		a[i] = 0xdeadbeefcafebabe
	}
	s := uint64(0)
	for _, v := range a {
		s += v
	}
	return s
}

//go:noinline
func mkI(v int32) U { return U{I: v} }

//go:noinline
func mkB(v byte) U { return U{B: [3]byte{v, v, v}} }

//go:noinline
func mkS(v int32) S { return S{C: 1, U: U{I: v}, T: 2} }

func bits(u U) uint64 { return *(*uint64)(unsafe.Pointer(&u)) }

func main() {
	fmt.Println("g1", g1.C, g1.U.B, g1.U.I, g1.T)
	fmt.Println("g2", g2[0].I, g2[0].D == 0, g2[500].D, g2[999].B, g2[1].I, unsafe.Sizeof(g2))
	fmt.Println("g3", g3[U{I: 1}], g3[U{D: 1}], len(g3))
	fmt.Println("g4", g4.I, bits(g4))
	fmt.Println("g5", g5[0].U.I, g5[1].U.D, g5[2].T)
	junk()
	a := mkI(5)
	junk()
	b := mkI(5)
	fmt.Printf("runtime lit %#x %#x %v\n", bits(a), bits(b), a == b)
	junk()
	c := mkB(1)
	fmt.Printf("byte lit %#x %v\n", bits(c), c == U{B: [3]byte{1, 1, 1}})
	junk()
	s1, s2 := mkS(3), mkS(3)
	fmt.Println("struct w/ union eq", s1 == s2, any(s1) == any(s2))
	m := map[S]int{s1: 1}
	m[s2]++
	fmt.Println("map S", len(m), m[s1])
	// local var, assign field then compare with literal
	var u U
	u.D = 1e300
	u.I = 5
	fmt.Println("residual", u == U{I: 5}, u.D != 0)
}
