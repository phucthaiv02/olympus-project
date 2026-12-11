package main

import (
	"fmt"
	"runtime"
)

type big struct {
	v   int
	pad [32]int
}

//llgo:union
type U struct {
	P *big
	Q *big
	R [1]*big
}

type W struct {
	A byte
	U U
}

//go:noinline
func viaQ(n int) *big {
	x := big{v: n}
	var u U
	u.P = &x
	return u.Q
}

//go:noinline
func viaR(n int) *big {
	x := big{v: n}
	var w W
	w.U.Q = &x
	return w.U.R[0]
}

//go:noinline
func viaPtr(n int) *big {
	x := big{v: n}
	u := new(U)
	u.P = &x
	return u.R[0]
}

//go:noinline
func viaCopy(n int) *big {
	x := big{v: n}
	var u U
	u.R[0] = &x
	v := u
	return v.P
}

//go:noinline
func viaSlice(n int) *big {
	x := big{v: n}
	us := make([]U, 2)
	us[1].Q = &x
	return us[1].P
}

//go:noinline
func clobber() int {
	var a [512]int
	for i := range a {
		a[i] = -1
	}
	s := 0
	for _, v := range a {
		s += v
	}
	return s
}

func main() {
	ps := []*big{viaQ(1), viaR(2), viaPtr(3), viaCopy(4), viaSlice(5)}
	clobber()
	runtime.GC()
	for _, p := range ps {
		fmt.Print(p.v, " ", p.pad[31], " ")
	}
	fmt.Println()
}
