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

type S struct {
	A int32
	B int64
}

func main() {
	tu, ts := reflect.TypeOf(U{}), reflect.TypeOf(S{})
	fmt.Println("U:", tu.Size(), tu.Field(0).Offset, tu.Field(1).Offset, "S:", ts.Size(), ts.Field(0).Offset, ts.Field(1).Offset)
	fmt.Println("ConvertibleTo U->S", tu.ConvertibleTo(ts), "S->U", ts.ConvertibleTo(tu))
	fmt.Println("ptr ConvertibleTo", reflect.PointerTo(tu).ConvertibleTo(reflect.PointerTo(ts)))
	var u U
	u.B = 0x1122334455667788
	fmt.Printf("%+v\n", reflect.ValueOf(u).Convert(ts).Interface())
	big := [2]U{u, {B: -1}}
	fmt.Printf("%+v\n", reflect.ValueOf(big[0]).Convert(ts).Interface())
}
