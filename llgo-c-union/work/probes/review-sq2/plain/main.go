package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

const LLGoFiles = "_wrap/p.c"

//go:linkname pbufp C.pbufp
func pbufp() *[64]byte

// Plain struct (no union) with the same layout as S6: float, 4 bytes padding, int64.
type PS6 struct {
	A float32
	L int64
}

//go:linkname st_PS6 C.st_PS6
func st_PS6(v PS6)

func main() {
	v := PS6{A: 1.5, L: 0x1122334455667788}
	st_PS6(v)
	fmt.Printf("direct  A=%v L=%#x\n", *(*float32)(unsafe.Pointer(&pbufp()[0])), *(*int64)(unsafe.Pointer(&pbufp()[8])))
	*pbufp() = [64]byte{}
	reflect.ValueOf(st_PS6).Call([]reflect.Value{reflect.ValueOf(v)})
	fmt.Printf("reflect A=%v L=%#x\n", *(*float32)(unsafe.Pointer(&pbufp()[0])), *(*int64)(unsafe.Pointer(&pbufp()[8])))
}
