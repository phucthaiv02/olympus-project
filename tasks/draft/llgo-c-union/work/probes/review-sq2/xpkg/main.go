package main

import (
	"fmt"
	"unsafe"

	"github.com/xgo-dev/llgo/_probe/review/xpkg/b"
)

const LLGoFiles = "_wrap/x.c"

//go:linkname sumS C.sumS
func sumS(s b.S) float64

//go:linkname mkS C.mkS
func mkS() b.S

//go:linkname szS C.szS
func szS() uintptr

const sz = unsafe.Sizeof(b.S{})

var local = b.S{K: 7, U: b.U{F: [3]float32{1, 2, 3}}}

type Box[T any] struct {
	X int8
	V T
}

func main() {
	var arr [sz]byte
	fmt.Println("sizes", sz, len(arr), b.SizeU, unsafe.Sizeof(b.U{}), unsafe.Offsetof(b.S{}.Z), szS())
	fmt.Println("G", b.G.K, b.G.U.F[0] != 0, b.G.Z, uint32(b.G.U.I))
	s := b.Make(2.5)
	fmt.Println("sumS", sumS(s))
	r := mkS()
	fmt.Println("mkS", r.K, r.U.F[2], r.Z)
	fmt.Println("local", local.K, local.U.F, local.U.I)
	bx := Box[b.U]{V: b.U{I: 1}}
	fmt.Println("box", unsafe.Sizeof(bx), unsafe.Offsetof(bx.V), bx.V.F[0] != 0)
	// marker: 1
}
