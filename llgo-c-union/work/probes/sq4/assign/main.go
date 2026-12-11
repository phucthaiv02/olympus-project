package main

import (
	"fmt"
	"reflect"
)

//llgo:union
type U struct {
	A int32
	B int64
}

//llgo:union
type One struct {
	S struct {
		F float32
		I int32
	}
}

//go:noinline
func mk() U {
	var u U
	u.B = 0x1122334455667788
	return u
}

func id(o One) One { o.S.F *= 2; o.S.I++; return o }

func main() {
	// assignable: identical underlying type, one side unnamed
	var p struct {
		A int32
		B int64
	} = mk()
	fmt.Printf("%#x %#x\n", p.A, p.B)
	var u U = p
	fmt.Printf("%#x %#x\n", u.A, u.B)
	// single-member union through reflect.Call (libffi)
	var o One
	o.S.F, o.S.I = 1.5, 4
	r := reflect.ValueOf(id).Call([]reflect.Value{reflect.ValueOf(o)})[0].Interface().(One)
	fmt.Println(r.S.F, r.S.I)
}
