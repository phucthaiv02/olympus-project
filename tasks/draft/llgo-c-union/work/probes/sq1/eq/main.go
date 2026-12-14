package main

import (
	"fmt"
	"math"
)

//llgo:union
type FU struct {
	F float64
	U uint64
}

type KS struct {
	K int32
	X FU
}

type KA struct {
	K int32
	X [2]FU
}

type Wrap struct{ A, B FU }

func main() {
	ks := KS{K: 1, X: FU{F: math.NaN()}}
	ks2 := ks
	m := map[KS]int{}
	m[ks] = 1
	m[ks] = 2
	fmt.Println(ks == ks2, any(ks) == any(ks2), len(m), m[ks])

	ka := KA{K: 1}
	ka.X[1].F = math.NaN()
	ka2 := ka
	ma := map[KA]int{}
	ma[ka] = 1
	ma[ka] = 2
	fmt.Println(ka == ka2, any(ka) == any(ka2), len(ma), ma[ka])

	w := Wrap{A: FU{F: math.NaN()}, B: FU{U: 3}}
	w2 := w
	mw := map[Wrap]int{}
	mw[w] = 1
	mw[w] = 2
	fmt.Println(w == w2, any(w) == any(w2), len(mw), mw[w])

	// different bytes must stay different
	w3 := w
	w3.B.U = 4
	fmt.Println(w == w3, any(w) == any(w3))
	mi := map[any]int{}
	mi[ks] = 5
	mi[ks2] = 6
	fmt.Println(len(mi), mi[ks])
}
