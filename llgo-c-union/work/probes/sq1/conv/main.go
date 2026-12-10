package main

import "fmt"

//llgo:union
type U struct {
	A int32
	B int64
}

type S struct {
	A int32
	B int64
}

//llgo:union
type U2 struct {
	A int32
	B int64
}

//go:noinline
func mk() U {
	var u U
	u.B = 0x1122334455667788
	return u
}

//go:noinline
func mkS() S { return S{A: 0x0a0b0c0d, B: 0x1122334455667788} }

func main() {
	u := mk()
	s := S(u)
	fmt.Printf("%#x %#x\n", s.A, s.B)
	t := struct {
		A int32
		B int64
	}(u)
	fmt.Printf("%#x %#x\n", t.A, t.B)
	u2 := U2(u)
	fmt.Printf("%#x %#x\n", u2.A, u2.B)
	v := U(mkS())
	fmt.Printf("%#x %#x\n", v.A, v.B)
}
