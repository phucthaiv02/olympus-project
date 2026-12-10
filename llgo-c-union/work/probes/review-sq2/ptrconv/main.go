package main

import (
	"encoding/json"
	"fmt"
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

type H struct {
	U U
	N int64
}

func main() {
	// 1. pointer conversion *U -> *S (legal: identical underlying types)
	var h H
	h.N = 100
	ps := (*S)(&h.U)
	ps.B = 7
	fmt.Println("h.U.B =", h.U.B, "h.N =", h.N, "(want h.N = 100: ps.B must not write past the 8-byte union)")

	// 2. reflection / fmt of a plain struct S in a program that also declares union U
	s := S{A: 1, B: 2}
	fmt.Printf("fmt S: %+v (want {A:1 B:2})\n", s)
	j, _ := json.Marshal(s)
	fmt.Printf("json S: %s (want {\"A\":1,\"B\":2})\n", j)
	var u U
	u.B = 0x1122334455667788
	fmt.Printf("fmt U: %+v (want {A:1432778632 B:1234605616436508552})\n", u)
}
