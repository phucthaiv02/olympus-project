package main

import (
	"fmt"
	"reflect"
	_ "unsafe"
)

const LLGoFiles = "_wrap/probe.c"

//llgo:union
type U6 struct {
	F [3]float32
	I int32
}

type S13 struct {
	K int32
	U U6
}

//llgo:union
type U14 struct {
	S struct {
		A float32
		B int32
	}
	F [2]float32
}

type S15 struct {
	A float32
	U U14
	B float32
}

//llgo:union
type UFF struct {
	F float32
	G float32
}

type S16 struct {
	K int32
	U UFF
	D float64
}

type S17 struct {
	A float32
	U UFF
	B, C float32
}

//go:linkname sum13 C.sum13
func sum13(s S13) float64

//go:linkname mk13 C.mk13
func mk13() S13

//go:linkname sum15 C.sum15
func sum15(s S15) float64

//go:linkname mk15 C.mk15
func mk15() S15

//go:linkname sum16 C.sum16
func sum16(s S16) float64

//go:linkname mk16 C.mk16
func mk16() S16

//go:linkname sum17 C.sum17
func sum17(s S17) float64

//go:linkname mk17 C.mk17
func mk17() S17

func gsum13(s S13) float64 { return float64(s.K)*1000 + float64(s.U.F[1])*10 + float64(s.U.F[2]) }
func gmk15(a float32) S15 {
	var s S15
	s.A = a
	s.U.S.A = 2
	s.U.S.B = 3
	s.B = 4
	return s
}

func main() {
	var s13 S13
	s13.K = 1
	s13.U.F = [3]float32{9, 2, 3}
	fmt.Println("sum13", sum13(s13))
	r13 := mk13()
	fmt.Println("mk13", r13.K, r13.U.F)
	var s15 S15
	s15.A = 1
	s15.U.S.A = 2
	s15.U.S.B = 3
	s15.B = 4
	fmt.Println("sum15", sum15(s15))
	r15 := mk15()
	fmt.Println("mk15", r15.A, r15.U.S.A, r15.U.S.B, r15.B)
	fmt.Println("sum16", sum16(S16{K: 5, U: UFF{F: 6}, D: 7}))
	r16 := mk16()
	fmt.Println("mk16", r16.K, r16.U.F, r16.D)
	fmt.Println("sum17", sum17(S17{A: 9, U: UFF{F: 8}, B: 7, C: 6}))
	r17 := mk17()
	fmt.Println("mk17", r17.A, r17.U.F, r17.B, r17.C)
	// reflect.Call goes through libffi
	out := reflect.ValueOf(gsum13).Call([]reflect.Value{reflect.ValueOf(s13)})
	fmt.Println("reflect gsum13", out[0].Float())
	out = reflect.ValueOf(gmk15).Call([]reflect.Value{reflect.ValueOf(float32(1))})
	g := out[0].Interface().(S15)
	fmt.Println("reflect gmk15", g.A, g.U.S.A, g.U.S.B, g.B)
}
