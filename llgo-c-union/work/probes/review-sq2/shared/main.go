package main

import (
	"fmt"
	"reflect"

	"github.com/xgo-dev/llgo/_probe/review/shared/a"
)

// Plain struct, unrelated to a.U except that its fields have the same names and types.
type S struct {
	A int32
	B int64
}

func main() {
	s := S{A: 1, B: 2}
	fmt.Printf("%+v\n", s)
	fmt.Println("S.B offset", reflect.TypeOf(s).Field(1).Offset)
	var u a.U
	u.B = 0x1122334455667788
	fmt.Printf("%+v\n", u)
	fmt.Println("U.B offset", reflect.TypeOf(u).Field(1).Offset)
}
