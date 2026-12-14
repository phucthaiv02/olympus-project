package main

import (
	"fmt"
	"maps"
	"math"
	"slices"
)

//llgo:union
type U6 struct {
	D float64
	F [2]float32
}

//llgo:union
type Z struct {
	F float32
	I int32
}

type T struct {
	F float64
	U U6
}

type Pair[E any] struct {
	A E
	B E
}

func eq[E comparable](a, b E) bool { return a == b }

func main() {
	n := U6{D: math.NaN()}
	arr := [2]U6{n, n}
	fmt.Println("array", arr == arr, any(arr) == any(arr), eq(arr, arr))
	fmt.Println("generic", eq(n, n), eq(Pair[U6]{n, n}, Pair[U6]{n, n}), any(Pair[U6]{n, n}) == any(Pair[U6]{n, n}))
	t := T{F: 1, U: n}
	fmt.Println("struct float+union", t == t, any(t) == any(t), eq(t, t))
	m := map[[2]U6]int{arr: 1}
	m[arr]++
	mp := map[Pair[U6]]int{{n, n}: 1}
	mp[Pair[U6]{n, n}]++
	fmt.Println("maps", len(m), m[arr], len(mp), mp[Pair[U6]{n, n}])
	neg := Z{F: float32(math.Copysign(0, -1))}
	pos := Z{F: 0}
	fmt.Println("negzero", neg == pos, eq(neg, pos), any(neg) == any(pos), [1]Z{neg} == [1]Z{pos})
	mz := map[Z]int{neg: 1, pos: 2}
	fmt.Println("negzero map", len(mz))
	s := []U6{{D: 1}, n, {D: 2}}
	fmt.Println("slices.Index", slices.Index(s, n), slices.Contains(s, U6{D: 2}))
	keys := slices.Collect(maps.Keys(map[Z]bool{neg: true}))
	fmt.Println("keys", len(keys), keys[0] == neg)
	var ch = make(chan Pair[Z], 1)
	ch <- Pair[Z]{neg, pos}
	p := <-ch
	fmt.Println("chan", p.A == neg, p.A == pos)
	sw := neg
	switch sw {
	case pos:
		fmt.Println("switch pos (wrong)")
	case neg:
		fmt.Println("switch neg")
	}
	var ia any = neg
	switch ia {
	case any(pos):
		fmt.Println("iface switch pos (wrong)")
	default:
		fmt.Println("iface switch default")
	}
}
