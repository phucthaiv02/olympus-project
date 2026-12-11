package main

import (
	"fmt"
	"reflect"
	"unsafe"

	"github.com/xgo-dev/llgo/_probe/review4/fcache/dep"
)

func main() {
	r := dep.Big(20)
	fmt.Println(unsafe.Sizeof(r), unsafe.Offsetof(r.T), unsafe.Sizeof(r.U), reflect.TypeOf(r).Size(), reflect.TypeOf(r.U).Size())
	r.U.D = 1
	fmt.Println(r.U.I, r.U.B, r.C, r.T)
}
