package main

import "fmt"

type S struct {
	A [3]int
	N struct{ X int }
}

func (s S) Get() int { return s.A[0] }

func main() {
	var s S
	var i interface{} = s
	s.A[0] = 1
	fmt.Println("box", i.(S).A[0])
	t := i.(S)
	t.A[0] = 5
	fmt.Println("unbox", i.(S).A[0])
	arr := [2]S{}
	for _, v := range arr {
		arr[1].A[0] = 9
		_ = v
	}
	a := [3]int{1, 2, 3}
	for i, v := range a {
		if i == 0 {
			a[2] = 100
		}
		if i == 2 {
			fmt.Println("range arr copy", v)
		}
	}
	f := s.Get
	s.A[0] = 42
	fmt.Println("method value", f())
	ch := make(chan S, 1)
	ch <- s
	s.A[0] = 7
	fmt.Println("chan", (<-ch).A[0])
	m := map[int]S{1: s}
	s.N.X = 3
	fmt.Println("map", m[1].N.X)
	sl := []S{s}
	r := sl[0]
	r.A[1] = 8
	fmt.Println("slice elem", sl[0].A[1])
	defer func(x S) { fmt.Println("defer arg", x.A[0]) }(s)
	s.A[0] = 1000
	var arrs [2][2]int
	b := arrs
	b[0][0] = 1
	fmt.Println("nested arr", arrs[0][0])
	switch v := i.(type) {
	case S:
		v.A[2] = 77
	}
	fmt.Println("typeswitch", i.(S).A[2])
	g := func(xs ...S) { xs[0].A[0] = -1 }
	g(s)
	fmt.Println("variadic", s.A[0])
	ret := func() S { return s }
	rs := ret()
	rs.A[0] = 55
	fmt.Println("ret", s.A[0])
	sel := make(chan S, 1)
	sel <- s
	select {
	case v := <-sel:
		v.A[0] = 3
	}
	fmt.Println("select", s.A[0])
}
