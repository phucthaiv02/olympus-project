package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

// A union declared inside a generic function whose member depends on T.
func f[T any](v T) {
	//llgo:union
	type U struct {
		A T
		B int32
	}
	var u U
	u.A = v
	fmt.Println("sizeof", unsafe.Sizeof(u), "align", unsafe.Alignof(u), "rsize", reflect.TypeOf(u).Size(), "B", u.B)
	arr := [2]U{}
	arr[1].A = v
	fmt.Println("  arr", unsafe.Sizeof(arr), arr[0].B, arr[1].B)
	p := &u
	p.B = 7
	fmt.Println("  after B=7", reflect.ValueOf(u).Field(0).Interface())
}

// Union not depending on T inside a generic function.
func g[T any]() {
	//llgo:union
	type V struct {
		I int32
		D float64
	}
	var v V
	v.D = 1
	fmt.Println("g", unsafe.Sizeof(v), v.I)
}

func main() {
	f[int8](0x11)
	f[[4]float64]([4]float64{1, 2, 3, 4})
	f[int64](0x0102030405060708)
	f[int16](0x0203)
	g[int]()
	g[string]()
}
