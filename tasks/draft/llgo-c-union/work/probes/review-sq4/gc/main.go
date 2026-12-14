package main

import (
	"fmt"
	"runtime"
)

type node struct {
	v   int
	pad [64]byte
}

//llgo:union
type U struct {
	S struct {
		N int64
		P *node
	}
	X [2]int64
}

//llgo:union
type Small struct {
	B [3]byte
	P *node
}

type Holder struct {
	Tag byte
	U   U
	S   [2]Small
}

var freed int

func mk(v int) *node {
	n := &node{v: v}
	runtime.SetFinalizer(n, func(*node) { freed++ })
	return n
}

func main() {
	hs := make([]Holder, 64)
	m := map[int]U{}
	ch := make(chan Small, 64)
	var ifs []any
	for i := range hs {
		hs[i].U.S.P = mk(i)
		hs[i].S[1].P = mk(1000 + i)
		var u U
		u.S.P = mk(2000 + i)
		m[i] = u
		ch <- Small{P: mk(3000 + i)}
		ifs = append(ifs, U{S: struct {
			N int64
			P *node
		}{P: mk(4000 + i)}})
	}
	for r := 0; r < 20; r++ {
		junk := make([][]byte, 0)
		for k := 0; k < 2000; k++ {
			junk = append(junk, make([]byte, 256))
		}
		_ = junk
		runtime.GC()
	}
	sum := 0
	for i := range hs {
		sum += hs[i].U.S.P.v + hs[i].S[1].P.v + m[i].S.P.v
		sum += ifs[i].(U).S.P.v
	}
	for i := 0; i < 64; i++ {
		sum += (<-ch).P.v
	}
	fmt.Println("sum", sum, "freed", freed)
}
