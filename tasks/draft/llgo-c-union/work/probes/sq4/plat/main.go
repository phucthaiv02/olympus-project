package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

//llgo:union
type Value struct {
	I int32
	D float64
	P *byte
}

func main() {
	var v Value
	_ = v
	var p struct {
		I int32
		D float64
		P *byte
	}
	p.I = 1
	p.D = 2
	fmt.Println(p.I, p.D, p.P == nil, unsafe.Sizeof(p), reflect.TypeOf(p).Size())
}
