package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

const LLGoFiles = "_wrap/x.c"

func hb[T any](p *T) uint64 {
	b := unsafe.Slice((*uint8)(unsafe.Pointer(p)), unsafe.Sizeof(*p))
	x := uint64(1469598103934665603)
	for _, c := range b {
		x ^= uint64(c)
		x *= 1099511628211
	}
	return x
}
func mk[T any](s uint8) T {
	var a T
	b := unsafe.Slice((*uint8)(unsafe.Pointer(&a)), unsafe.Sizeof(a))
	for i := range b {
		b[i] = s + uint8(i*7)
	}
	return a
}

//llgo:union
type U12 struct {
	F [3]float32
	I int32
}
type P12 struct {
	I int32
	F [2]float32
}

//llgo:union
type U24 struct {
	D [3]float64
	I int64
}

//llgo:union
type U1 struct {
	B [3]uint8
	C uint8
}

//go:linkname getH C.getH
func getH(int32) uint64

//go:linkname r7U12 C.r7U12
func r7U12(a, b, c, d, e, f, g U12)

//go:linkname r7P12 C.r7P12
func r7P12(a, b, c, d, e, f, g P12)

//go:linkname r6U12tail C.r6U12tail
func r6U12tail(a, b, c, d, e, f U12, m U24, o U1)

//go:linkname rtail C.rtail
func rtail(m U24, o U1)

//go:linkname r7U12U1 C.r7U12U1
func r7U12U1(a, b, c, d, e, f, g U12, o U1)

//go:linkname r7U12U24 C.r7U12U24
func r7U12U24(a, b, c, d, e, f, g U12, m U24)

//go:linkname r7P12U1 C.r7P12U1
func r7P12U1(a, b, c, d, e, f, g P12, o U1)

//go:linkname r6iU12 C.r6iU12
func r6iU12(a, b, c, d, e, f int64, u U12, z float64)

//go:linkname r6iP12 C.r6iP12
func r6iP12(a, b, c, d, e, f int64, u P12, z float64)

func V(x any) reflect.Value { return reflect.ValueOf(x) }
func vals(xs ...any) []reflect.Value {
	r := make([]reflect.Value, len(xs))
	for i, x := range xs {
		r[i] = V(x)
	}
	return r
}
func dump(name string, n int) []uint64 {
	r := make([]uint64, n)
	for i := range r {
		r[i] = getH(int32(i))
	}
	return r
}

var bad int

func cmp(name string, fn any, n int, direct func(), args ...any) {
	direct()
	d := dump(name, n)
	V(fn).Call(vals(args...))
	r := dump(name, n)
	st := "ok"
	for i := range d {
		if d[i] != r[i] {
			st = fmt.Sprintf("MISMATCH arg %d", i)
			bad++
			break
		}
	}
	fmt.Println(st, name, "direct", d, "reflect", r)
}

func main() {
	var t [7]U12
	var p [7]P12
	for i := range t {
		t[i] = mk[U12](uint8(i*29 + 2))
		p[i] = mk[P12](uint8(i*29 + 2))
	}
	m, o := mk[U24](5), mk[U1](6)
	fmt.Print("U12 hashes:")
	for i := range t {
		fmt.Print(" ", hb(&t[i]))
	}
	fmt.Println("\nU24", hb(&m), "U1", hb(&o))
	cmp("r7U12", r7U12, 7, func() { r7U12(t[0], t[1], t[2], t[3], t[4], t[5], t[6]) }, t[0], t[1], t[2], t[3], t[4], t[5], t[6])
	cmp("r7P12", r7P12, 7, func() { r7P12(p[0], p[1], p[2], p[3], p[4], p[5], p[6]) }, p[0], p[1], p[2], p[3], p[4], p[5], p[6])
	cmp("r6U12tail", r6U12tail, 8, func() { r6U12tail(t[0], t[1], t[2], t[3], t[4], t[5], m, o) }, t[0], t[1], t[2], t[3], t[4], t[5], m, o)
	cmp("rtail", rtail, 2, func() { rtail(m, o) }, m, o)
	cmp("r7U12U1", r7U12U1, 8, func() { r7U12U1(t[0], t[1], t[2], t[3], t[4], t[5], t[6], o) }, t[0], t[1], t[2], t[3], t[4], t[5], t[6], o)
	cmp("r7U12U24", r7U12U24, 8, func() { r7U12U24(t[0], t[1], t[2], t[3], t[4], t[5], t[6], m) }, t[0], t[1], t[2], t[3], t[4], t[5], t[6], m)
	cmp("r7P12U1", r7P12U1, 8, func() { r7P12U1(p[0], p[1], p[2], p[3], p[4], p[5], p[6], o) }, p[0], p[1], p[2], p[3], p[4], p[5], p[6], o)
	cmp("r6iU12", r6iU12, 2, func() { r6iU12(1, 2, 3, 4, 5, 6, t[0], 9) }, int64(1), int64(2), int64(3), int64(4), int64(5), int64(6), t[0], 9.0)
	cmp("r6iP12", r6iP12, 2, func() { r6iP12(1, 2, 3, 4, 5, 6, p[0], 9) }, int64(1), int64(2), int64(3), int64(4), int64(5), int64(6), p[0], 9.0)
	fmt.Println("bad", bad)
}
