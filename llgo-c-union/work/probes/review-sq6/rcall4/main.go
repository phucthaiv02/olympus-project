package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

const LLGoFiles = "_wrap/x.c"

type P12 struct {
	I int32
	F [2]float32
}
type P8 struct {
	I int32
	F float32
}
type P16 struct {
	I int64
	F float64
}
type D16 struct{ A, B float64 }

//go:linkname getB C.getB
func getB(a, i int32) uint8

//go:linkname r7P12 C.r7P12
func r7P12(a, b, c, d, e, f, g P12)

//go:linkname r7P16 C.r7P16
func r7P16(a, b, c, d, e, f, g P16)

//go:linkname r6P16 C.r6P16
func r6P16(a, b, c, d, e, f P16)

//go:linkname r7P8 C.r7P8
func r7P8(a, b, c, d, e, f, g P8)

//go:linkname r5D16 C.r5D16
func r5D16(a, b, c, d, e D16)

func mk[T any](s uint8) T {
	var a T
	b := unsafe.Slice((*uint8)(unsafe.Pointer(&a)), unsafe.Sizeof(a))
	for i := range b {
		b[i] = s + uint8(i)
	}
	return a
}
func bytesOf(n, sz int) [][]uint8 {
	r := make([][]uint8, n)
	for a := range r {
		for i := 0; i < sz; i++ {
			r[a] = append(r[a], getB(int32(a), int32(i)))
		}
	}
	return r
}
func run[T any](name string, n int, fn any, direct func([]T)) {
	var z T
	sz := int(unsafe.Sizeof(z))
	xs := make([]T, n)
	in := make([]reflect.Value, n)
	for i := range xs {
		xs[i] = mk[T](uint8(16 * (i + 1)))
		in[i] = reflect.ValueOf(xs[i])
	}
	direct(xs)
	d := bytesOf(n, sz)
	reflect.ValueOf(fn).Call(in)
	r := bytesOf(n, sz)
	for a := range d {
		if fmt.Sprint(d[a]) != fmt.Sprint(r[a]) {
			fmt.Println("MISMATCH", name, "arg", a, "direct", d[a], "reflect", r[a])
		}
	}
	fmt.Println("done", name)
}

func main() {
	run[P12]("r7P12", 7, r7P12, func(x []P12) { r7P12(x[0], x[1], x[2], x[3], x[4], x[5], x[6]) })
	run[P16]("r7P16", 7, r7P16, func(x []P16) { r7P16(x[0], x[1], x[2], x[3], x[4], x[5], x[6]) })
	run[P16]("r6P16", 6, r6P16, func(x []P16) { r6P16(x[0], x[1], x[2], x[3], x[4], x[5]) })
	run[P8]("r7P8", 7, r7P8, func(x []P8) { r7P8(x[0], x[1], x[2], x[3], x[4], x[5], x[6]) })
	run[D16]("r5D16", 5, r5D16, func(x []D16) { r5D16(x[0], x[1], x[2], x[3], x[4]) })
}
