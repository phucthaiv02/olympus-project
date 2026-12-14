package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

const LLGoFiles = "_wrap/abi.c"

//go:linkname bufp C.bufp
func bufp() *[256]byte

var gobuf [256]byte
var fails int

func bytesOf[T any](p *T) []byte { return unsafe.Slice((*byte)(unsafe.Pointer(p)), unsafe.Sizeof(*p)) }
func fill(b []byte, seed int) { for i := range b { b[i] = byte(seed + i*37 + 11) } }
func check(what string, got, want []byte, skip [][2]int) {
	for i := range want {
		pad := false
		for _, s := range skip {
			if i >= s[0] && i < s[1] {
				pad = true
			}
		}
		if !pad && got[i] != want[i] {
			fails++
			fmt.Printf("FAIL %s: byte %d got %#x want %#x\n  got  % x\n  want % x\n", what, i, got[i], want[i], got[:len(want)], want)
			return
		}
	}
}
func eqn(what string, got, want uintptr) {
	if got != want {
		fails++
		fmt.Printf("FAIL %s: got %d want %d (clang)\n", what, got, want)
	}
}

//llgo:union
type UIF struct { I int32; F float32 }
//go:linkname st_UIF C.st_UIF
func st_UIF(v UIF)
//go:linkname ld_UIF C.ld_UIF
func ld_UIF() UIF
//go:linkname sz_UIF C.sz_UIF
func sz_UIF() uintptr
//go:linkname al_UIF C.al_UIF
func al_UIF() uintptr
func goSt_UIF(v UIF) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UIF() UIF { var v UIF; copy(bytesOf(&v), gobuf[:]); return v }
func test_UIF(seed int) {
	skip := [][2]int{}
	var x UIF
	eqn("sizeof UIF", unsafe.Sizeof(x), sz_UIF())
	eqn("alignof UIF", unsafe.Alignof(x), al_UIF())
	eqn("reflect size UIF", reflect.TypeOf(x).Size(), sz_UIF())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UIF(x); check("C arg UIF", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UIF(); check("C ret UIF", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UIF).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UIF", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UIF).Call(nil)[0].Interface().(UIF); check("reflect.Call C ret UIF", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UIF).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UIF", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UIF).Call(nil)[0].Interface().(UIF); check("reflect.Call Go ret UIF", bytesOf(&r2), want, skip)
}
//llgo:union
type UFF struct { F float32; G float32 }
//go:linkname st_UFF C.st_UFF
func st_UFF(v UFF)
//go:linkname ld_UFF C.ld_UFF
func ld_UFF() UFF
//go:linkname sz_UFF C.sz_UFF
func sz_UFF() uintptr
//go:linkname al_UFF C.al_UFF
func al_UFF() uintptr
func goSt_UFF(v UFF) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UFF() UFF { var v UFF; copy(bytesOf(&v), gobuf[:]); return v }
func test_UFF(seed int) {
	skip := [][2]int{}
	var x UFF
	eqn("sizeof UFF", unsafe.Sizeof(x), sz_UFF())
	eqn("alignof UFF", unsafe.Alignof(x), al_UFF())
	eqn("reflect size UFF", reflect.TypeOf(x).Size(), sz_UFF())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UFF(x); check("C arg UFF", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UFF(); check("C ret UFF", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UFF).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UFF", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UFF).Call(nil)[0].Interface().(UFF); check("reflect.Call C ret UFF", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UFF).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UFF", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UFF).Call(nil)[0].Interface().(UFF); check("reflect.Call Go ret UFF", bytesOf(&r2), want, skip)
}
//llgo:union
type UDF2 struct { D float64; F [2]float32 }
//go:linkname st_UDF2 C.st_UDF2
func st_UDF2(v UDF2)
//go:linkname ld_UDF2 C.ld_UDF2
func ld_UDF2() UDF2
//go:linkname sz_UDF2 C.sz_UDF2
func sz_UDF2() uintptr
//go:linkname al_UDF2 C.al_UDF2
func al_UDF2() uintptr
func goSt_UDF2(v UDF2) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UDF2() UDF2 { var v UDF2; copy(bytesOf(&v), gobuf[:]); return v }
func test_UDF2(seed int) {
	skip := [][2]int{}
	var x UDF2
	eqn("sizeof UDF2", unsafe.Sizeof(x), sz_UDF2())
	eqn("alignof UDF2", unsafe.Alignof(x), al_UDF2())
	eqn("reflect size UDF2", reflect.TypeOf(x).Size(), sz_UDF2())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UDF2(x); check("C arg UDF2", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UDF2(); check("C ret UDF2", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UDF2).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UDF2", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UDF2).Call(nil)[0].Interface().(UDF2); check("reflect.Call C ret UDF2", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UDF2).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UDF2", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UDF2).Call(nil)[0].Interface().(UDF2); check("reflect.Call Go ret UDF2", bytesOf(&r2), want, skip)
}
//llgo:union
type UF2L struct { F [2]float32; L int64 }
//go:linkname st_UF2L C.st_UF2L
func st_UF2L(v UF2L)
//go:linkname ld_UF2L C.ld_UF2L
func ld_UF2L() UF2L
//go:linkname sz_UF2L C.sz_UF2L
func sz_UF2L() uintptr
//go:linkname al_UF2L C.al_UF2L
func al_UF2L() uintptr
func goSt_UF2L(v UF2L) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UF2L() UF2L { var v UF2L; copy(bytesOf(&v), gobuf[:]); return v }
func test_UF2L(seed int) {
	skip := [][2]int{}
	var x UF2L
	eqn("sizeof UF2L", unsafe.Sizeof(x), sz_UF2L())
	eqn("alignof UF2L", unsafe.Alignof(x), al_UF2L())
	eqn("reflect size UF2L", reflect.TypeOf(x).Size(), sz_UF2L())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UF2L(x); check("C arg UF2L", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UF2L(); check("C ret UF2L", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UF2L).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UF2L", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UF2L).Call(nil)[0].Interface().(UF2L); check("reflect.Call C ret UF2L", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UF2L).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UF2L", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UF2L).Call(nil)[0].Interface().(UF2L); check("reflect.Call Go ret UF2L", bytesOf(&r2), want, skip)
}
//llgo:union
type UF3I struct { F [3]float32; I int32 }
//go:linkname st_UF3I C.st_UF3I
func st_UF3I(v UF3I)
//go:linkname ld_UF3I C.ld_UF3I
func ld_UF3I() UF3I
//go:linkname sz_UF3I C.sz_UF3I
func sz_UF3I() uintptr
//go:linkname al_UF3I C.al_UF3I
func al_UF3I() uintptr
func goSt_UF3I(v UF3I) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UF3I() UF3I { var v UF3I; copy(bytesOf(&v), gobuf[:]); return v }
func test_UF3I(seed int) {
	skip := [][2]int{}
	var x UF3I
	eqn("sizeof UF3I", unsafe.Sizeof(x), sz_UF3I())
	eqn("alignof UF3I", unsafe.Alignof(x), al_UF3I())
	eqn("reflect size UF3I", reflect.TypeOf(x).Size(), sz_UF3I())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UF3I(x); check("C arg UF3I", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UF3I(); check("C ret UF3I", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UF3I).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UF3I", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UF3I).Call(nil)[0].Interface().(UF3I); check("reflect.Call C ret UF3I", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UF3I).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UF3I", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UF3I).Call(nil)[0].Interface().(UF3I); check("reflect.Call Go ret UF3I", bytesOf(&r2), want, skip)
}
//llgo:union
type UF4 struct { F [4]float32; D [2]float64 }
//go:linkname st_UF4 C.st_UF4
func st_UF4(v UF4)
//go:linkname ld_UF4 C.ld_UF4
func ld_UF4() UF4
//go:linkname sz_UF4 C.sz_UF4
func sz_UF4() uintptr
//go:linkname al_UF4 C.al_UF4
func al_UF4() uintptr
func goSt_UF4(v UF4) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UF4() UF4 { var v UF4; copy(bytesOf(&v), gobuf[:]); return v }
func test_UF4(seed int) {
	skip := [][2]int{}
	var x UF4
	eqn("sizeof UF4", unsafe.Sizeof(x), sz_UF4())
	eqn("alignof UF4", unsafe.Alignof(x), al_UF4())
	eqn("reflect size UF4", reflect.TypeOf(x).Size(), sz_UF4())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UF4(x); check("C arg UF4", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UF4(); check("C ret UF4", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UF4).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UF4", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UF4).Call(nil)[0].Interface().(UF4); check("reflect.Call C ret UF4", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UF4).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UF4", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UF4).Call(nil)[0].Interface().(UF4); check("reflect.Call Go ret UF4", bytesOf(&r2), want, skip)
}
//llgo:union
type UF4I struct { F [4]float32; I int32 }
//go:linkname st_UF4I C.st_UF4I
func st_UF4I(v UF4I)
//go:linkname ld_UF4I C.ld_UF4I
func ld_UF4I() UF4I
//go:linkname sz_UF4I C.sz_UF4I
func sz_UF4I() uintptr
//go:linkname al_UF4I C.al_UF4I
func al_UF4I() uintptr
func goSt_UF4I(v UF4I) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UF4I() UF4I { var v UF4I; copy(bytesOf(&v), gobuf[:]); return v }
func test_UF4I(seed int) {
	skip := [][2]int{}
	var x UF4I
	eqn("sizeof UF4I", unsafe.Sizeof(x), sz_UF4I())
	eqn("alignof UF4I", unsafe.Alignof(x), al_UF4I())
	eqn("reflect size UF4I", reflect.TypeOf(x).Size(), sz_UF4I())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UF4I(x); check("C arg UF4I", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UF4I(); check("C ret UF4I", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UF4I).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UF4I", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UF4I).Call(nil)[0].Interface().(UF4I); check("reflect.Call C ret UF4I", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UF4I).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UF4I", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UF4I).Call(nil)[0].Interface().(UF4I); check("reflect.Call Go ret UF4I", bytesOf(&r2), want, skip)
}
//llgo:union
type UC3S struct { C [3]uint8; S uint16 }
//go:linkname st_UC3S C.st_UC3S
func st_UC3S(v UC3S)
//go:linkname ld_UC3S C.ld_UC3S
func ld_UC3S() UC3S
//go:linkname sz_UC3S C.sz_UC3S
func sz_UC3S() uintptr
//go:linkname al_UC3S C.al_UC3S
func al_UC3S() uintptr
func goSt_UC3S(v UC3S) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UC3S() UC3S { var v UC3S; copy(bytesOf(&v), gobuf[:]); return v }
func test_UC3S(seed int) {
	skip := [][2]int{{3,4}}
	var x UC3S
	eqn("sizeof UC3S", unsafe.Sizeof(x), sz_UC3S())
	eqn("alignof UC3S", unsafe.Alignof(x), al_UC3S())
	eqn("reflect size UC3S", reflect.TypeOf(x).Size(), sz_UC3S())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UC3S(x); check("C arg UC3S", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UC3S(); check("C ret UC3S", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UC3S).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UC3S", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UC3S).Call(nil)[0].Interface().(UC3S); check("reflect.Call C ret UC3S", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UC3S).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UC3S", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UC3S).Call(nil)[0].Interface().(UC3S); check("reflect.Call Go ret UC3S", bytesOf(&r2), want, skip)
}
//llgo:union
type UC5 struct { C [5]uint8; B uint8 }
//go:linkname st_UC5 C.st_UC5
func st_UC5(v UC5)
//go:linkname ld_UC5 C.ld_UC5
func ld_UC5() UC5
//go:linkname sz_UC5 C.sz_UC5
func sz_UC5() uintptr
//go:linkname al_UC5 C.al_UC5
func al_UC5() uintptr
func goSt_UC5(v UC5) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UC5() UC5 { var v UC5; copy(bytesOf(&v), gobuf[:]); return v }
func test_UC5(seed int) {
	skip := [][2]int{}
	var x UC5
	eqn("sizeof UC5", unsafe.Sizeof(x), sz_UC5())
	eqn("alignof UC5", unsafe.Alignof(x), al_UC5())
	eqn("reflect size UC5", reflect.TypeOf(x).Size(), sz_UC5())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UC5(x); check("C arg UC5", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UC5(); check("C ret UC5", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UC5).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UC5", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UC5).Call(nil)[0].Interface().(UC5); check("reflect.Call C ret UC5", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UC5).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UC5", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UC5).Call(nil)[0].Interface().(UC5); check("reflect.Call Go ret UC5", bytesOf(&r2), want, skip)
}
//llgo:union
type UC6S struct { C [6]uint8; S uint16 }
//go:linkname st_UC6S C.st_UC6S
func st_UC6S(v UC6S)
//go:linkname ld_UC6S C.ld_UC6S
func ld_UC6S() UC6S
//go:linkname sz_UC6S C.sz_UC6S
func sz_UC6S() uintptr
//go:linkname al_UC6S C.al_UC6S
func al_UC6S() uintptr
func goSt_UC6S(v UC6S) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UC6S() UC6S { var v UC6S; copy(bytesOf(&v), gobuf[:]); return v }
func test_UC6S(seed int) {
	skip := [][2]int{}
	var x UC6S
	eqn("sizeof UC6S", unsafe.Sizeof(x), sz_UC6S())
	eqn("alignof UC6S", unsafe.Alignof(x), al_UC6S())
	eqn("reflect size UC6S", reflect.TypeOf(x).Size(), sz_UC6S())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UC6S(x); check("C arg UC6S", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UC6S(); check("C ret UC6S", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UC6S).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UC6S", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UC6S).Call(nil)[0].Interface().(UC6S); check("reflect.Call C ret UC6S", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UC6S).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UC6S", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UC6S).Call(nil)[0].Interface().(UC6S); check("reflect.Call Go ret UC6S", bytesOf(&r2), want, skip)
}
//llgo:union
type UCX struct { C complex64; D float64 }
//go:linkname st_UCX C.st_UCX
func st_UCX(v UCX)
//go:linkname ld_UCX C.ld_UCX
func ld_UCX() UCX
//go:linkname sz_UCX C.sz_UCX
func sz_UCX() uintptr
//go:linkname al_UCX C.al_UCX
func al_UCX() uintptr
func goSt_UCX(v UCX) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UCX() UCX { var v UCX; copy(bytesOf(&v), gobuf[:]); return v }
func test_UCX(seed int) {
	skip := [][2]int{}
	var x UCX
	eqn("sizeof UCX", unsafe.Sizeof(x), sz_UCX())
	eqn("alignof UCX", unsafe.Alignof(x), al_UCX())
	eqn("reflect size UCX", reflect.TypeOf(x).Size(), sz_UCX())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UCX(x); check("C arg UCX", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UCX(); check("C ret UCX", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UCX).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UCX", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UCX).Call(nil)[0].Interface().(UCX); check("reflect.Call C ret UCX", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UCX).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UCX", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UCX).Call(nil)[0].Interface().(UCX); check("reflect.Call Go ret UCX", bytesOf(&r2), want, skip)
}
//llgo:union
type UC128 struct { Z complex128; I [2]int64 }
//go:linkname st_UC128 C.st_UC128
func st_UC128(v UC128)
//go:linkname ld_UC128 C.ld_UC128
func ld_UC128() UC128
//go:linkname sz_UC128 C.sz_UC128
func sz_UC128() uintptr
//go:linkname al_UC128 C.al_UC128
func al_UC128() uintptr
func goSt_UC128(v UC128) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UC128() UC128 { var v UC128; copy(bytesOf(&v), gobuf[:]); return v }
func test_UC128(seed int) {
	skip := [][2]int{}
	var x UC128
	eqn("sizeof UC128", unsafe.Sizeof(x), sz_UC128())
	eqn("alignof UC128", unsafe.Alignof(x), al_UC128())
	eqn("reflect size UC128", reflect.TypeOf(x).Size(), sz_UC128())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UC128(x); check("C arg UC128", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UC128(); check("C ret UC128", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UC128).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UC128", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UC128).Call(nil)[0].Interface().(UC128); check("reflect.Call C ret UC128", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UC128).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UC128", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UC128).Call(nil)[0].Interface().(UC128); check("reflect.Call Go ret UC128", bytesOf(&r2), want, skip)
}
//llgo:union
type UZF struct { Z complex128; F [4]float32 }
//go:linkname st_UZF C.st_UZF
func st_UZF(v UZF)
//go:linkname ld_UZF C.ld_UZF
func ld_UZF() UZF
//go:linkname sz_UZF C.sz_UZF
func sz_UZF() uintptr
//go:linkname al_UZF C.al_UZF
func al_UZF() uintptr
func goSt_UZF(v UZF) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UZF() UZF { var v UZF; copy(bytesOf(&v), gobuf[:]); return v }
func test_UZF(seed int) {
	skip := [][2]int{}
	var x UZF
	eqn("sizeof UZF", unsafe.Sizeof(x), sz_UZF())
	eqn("alignof UZF", unsafe.Alignof(x), al_UZF())
	eqn("reflect size UZF", reflect.TypeOf(x).Size(), sz_UZF())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UZF(x); check("C arg UZF", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UZF(); check("C ret UZF", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UZF).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UZF", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UZF).Call(nil)[0].Interface().(UZF); check("reflect.Call C ret UZF", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UZF).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UZF", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UZF).Call(nil)[0].Interface().(UZF); check("reflect.Call Go ret UZF", bytesOf(&r2), want, skip)
}
//llgo:union
type UBig struct { A [3]int64; D float64 }
//go:linkname st_UBig C.st_UBig
func st_UBig(v UBig)
//go:linkname ld_UBig C.ld_UBig
func ld_UBig() UBig
//go:linkname sz_UBig C.sz_UBig
func sz_UBig() uintptr
//go:linkname al_UBig C.al_UBig
func al_UBig() uintptr
func goSt_UBig(v UBig) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UBig() UBig { var v UBig; copy(bytesOf(&v), gobuf[:]); return v }
func test_UBig(seed int) {
	skip := [][2]int{}
	var x UBig
	eqn("sizeof UBig", unsafe.Sizeof(x), sz_UBig())
	eqn("alignof UBig", unsafe.Alignof(x), al_UBig())
	eqn("reflect size UBig", reflect.TypeOf(x).Size(), sz_UBig())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UBig(x); check("C arg UBig", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UBig(); check("C ret UBig", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UBig).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UBig", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UBig).Call(nil)[0].Interface().(UBig); check("reflect.Call C ret UBig", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UBig).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UBig", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UBig).Call(nil)[0].Interface().(UBig); check("reflect.Call Go ret UBig", bytesOf(&r2), want, skip)
}
//llgo:union
type UBF struct { B bool; F float32 }
//go:linkname st_UBF C.st_UBF
func st_UBF(v UBF)
//go:linkname ld_UBF C.ld_UBF
func ld_UBF() UBF
//go:linkname sz_UBF C.sz_UBF
func sz_UBF() uintptr
//go:linkname al_UBF C.al_UBF
func al_UBF() uintptr
func goSt_UBF(v UBF) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UBF() UBF { var v UBF; copy(bytesOf(&v), gobuf[:]); return v }
func test_UBF(seed int) {
	skip := [][2]int{}
	var x UBF
	eqn("sizeof UBF", unsafe.Sizeof(x), sz_UBF())
	eqn("alignof UBF", unsafe.Alignof(x), al_UBF())
	eqn("reflect size UBF", reflect.TypeOf(x).Size(), sz_UBF())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UBF(x); check("C arg UBF", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UBF(); check("C ret UBF", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UBF).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UBF", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UBF).Call(nil)[0].Interface().(UBF); check("reflect.Call C ret UBF", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UBF).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UBF", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UBF).Call(nil)[0].Interface().(UBF); check("reflect.Call Go ret UBF", bytesOf(&r2), want, skip)
}
//llgo:union
type UP struct { P *byte; D float64 }
//go:linkname st_UP C.st_UP
func st_UP(v UP)
//go:linkname ld_UP C.ld_UP
func ld_UP() UP
//go:linkname sz_UP C.sz_UP
func sz_UP() uintptr
//go:linkname al_UP C.al_UP
func al_UP() uintptr
func goSt_UP(v UP) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UP() UP { var v UP; copy(bytesOf(&v), gobuf[:]); return v }
func test_UP(seed int) {
	skip := [][2]int{}
	var x UP
	eqn("sizeof UP", unsafe.Sizeof(x), sz_UP())
	eqn("alignof UP", unsafe.Alignof(x), al_UP())
	eqn("reflect size UP", reflect.TypeOf(x).Size(), sz_UP())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UP(x); check("C arg UP", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UP(); check("C ret UP", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UP).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UP", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UP).Call(nil)[0].Interface().(UP); check("reflect.Call C ret UP", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UP).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UP", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UP).Call(nil)[0].Interface().(UP); check("reflect.Call Go ret UP", bytesOf(&r2), want, skip)
}
//llgo:union
type UNest struct { Inner UFF; I int32 }
//go:linkname st_UNest C.st_UNest
func st_UNest(v UNest)
//go:linkname ld_UNest C.ld_UNest
func ld_UNest() UNest
//go:linkname sz_UNest C.sz_UNest
func sz_UNest() uintptr
//go:linkname al_UNest C.al_UNest
func al_UNest() uintptr
func goSt_UNest(v UNest) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UNest() UNest { var v UNest; copy(bytesOf(&v), gobuf[:]); return v }
func test_UNest(seed int) {
	skip := [][2]int{}
	var x UNest
	eqn("sizeof UNest", unsafe.Sizeof(x), sz_UNest())
	eqn("alignof UNest", unsafe.Alignof(x), al_UNest())
	eqn("reflect size UNest", reflect.TypeOf(x).Size(), sz_UNest())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UNest(x); check("C arg UNest", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UNest(); check("C ret UNest", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UNest).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UNest", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UNest).Call(nil)[0].Interface().(UNest); check("reflect.Call C ret UNest", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UNest).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UNest", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UNest).Call(nil)[0].Interface().(UNest); check("reflect.Call Go ret UNest", bytesOf(&r2), want, skip)
}
//llgo:union
type UNest2 struct { A UFF; B [1]float32 }
//go:linkname st_UNest2 C.st_UNest2
func st_UNest2(v UNest2)
//go:linkname ld_UNest2 C.ld_UNest2
func ld_UNest2() UNest2
//go:linkname sz_UNest2 C.sz_UNest2
func sz_UNest2() uintptr
//go:linkname al_UNest2 C.al_UNest2
func al_UNest2() uintptr
func goSt_UNest2(v UNest2) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UNest2() UNest2 { var v UNest2; copy(bytesOf(&v), gobuf[:]); return v }
func test_UNest2(seed int) {
	skip := [][2]int{}
	var x UNest2
	eqn("sizeof UNest2", unsafe.Sizeof(x), sz_UNest2())
	eqn("alignof UNest2", unsafe.Alignof(x), al_UNest2())
	eqn("reflect size UNest2", reflect.TypeOf(x).Size(), sz_UNest2())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UNest2(x); check("C arg UNest2", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UNest2(); check("C ret UNest2", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UNest2).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UNest2", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UNest2).Call(nil)[0].Interface().(UNest2); check("reflect.Call C ret UNest2", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UNest2).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UNest2", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UNest2).Call(nil)[0].Interface().(UNest2); check("reflect.Call Go ret UNest2", bytesOf(&r2), want, skip)
}
//llgo:union
type UDI struct { D float64; I int32 }
//go:linkname st_UDI C.st_UDI
func st_UDI(v UDI)
//go:linkname ld_UDI C.ld_UDI
func ld_UDI() UDI
//go:linkname sz_UDI C.sz_UDI
func sz_UDI() uintptr
//go:linkname al_UDI C.al_UDI
func al_UDI() uintptr
func goSt_UDI(v UDI) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UDI() UDI { var v UDI; copy(bytesOf(&v), gobuf[:]); return v }
func test_UDI(seed int) {
	skip := [][2]int{}
	var x UDI
	eqn("sizeof UDI", unsafe.Sizeof(x), sz_UDI())
	eqn("alignof UDI", unsafe.Alignof(x), al_UDI())
	eqn("reflect size UDI", reflect.TypeOf(x).Size(), sz_UDI())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UDI(x); check("C arg UDI", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UDI(); check("C ret UDI", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UDI).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UDI", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UDI).Call(nil)[0].Interface().(UDI); check("reflect.Call C ret UDI", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UDI).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UDI", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UDI).Call(nil)[0].Interface().(UDI); check("reflect.Call Go ret UDI", bytesOf(&r2), want, skip)
}
//llgo:union
type USP struct { S struct { A float32; B int32 }; F [2]float32 }
//go:linkname st_USP C.st_USP
func st_USP(v USP)
//go:linkname ld_USP C.ld_USP
func ld_USP() USP
//go:linkname sz_USP C.sz_USP
func sz_USP() uintptr
//go:linkname al_USP C.al_USP
func al_USP() uintptr
func goSt_USP(v USP) { copy(gobuf[:], bytesOf(&v)) }
func goLd_USP() USP { var v USP; copy(bytesOf(&v), gobuf[:]); return v }
func test_USP(seed int) {
	skip := [][2]int{}
	var x USP
	eqn("sizeof USP", unsafe.Sizeof(x), sz_USP())
	eqn("alignof USP", unsafe.Alignof(x), al_USP())
	eqn("reflect size USP", reflect.TypeOf(x).Size(), sz_USP())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_USP(x); check("C arg USP", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_USP(); check("C ret USP", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_USP).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg USP", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_USP).Call(nil)[0].Interface().(USP); check("reflect.Call C ret USP", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_USP).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg USP", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_USP).Call(nil)[0].Interface().(USP); check("reflect.Call Go ret USP", bytesOf(&r2), want, skip)
}
//llgo:union
type UFD16 struct { S struct { D float64; F float32 }; G [4]float32 }
//go:linkname st_UFD16 C.st_UFD16
func st_UFD16(v UFD16)
//go:linkname ld_UFD16 C.ld_UFD16
func ld_UFD16() UFD16
//go:linkname sz_UFD16 C.sz_UFD16
func sz_UFD16() uintptr
//go:linkname al_UFD16 C.al_UFD16
func al_UFD16() uintptr
func goSt_UFD16(v UFD16) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UFD16() UFD16 { var v UFD16; copy(bytesOf(&v), gobuf[:]); return v }
func test_UFD16(seed int) {
	skip := [][2]int{}
	var x UFD16
	eqn("sizeof UFD16", unsafe.Sizeof(x), sz_UFD16())
	eqn("alignof UFD16", unsafe.Alignof(x), al_UFD16())
	eqn("reflect size UFD16", reflect.TypeOf(x).Size(), sz_UFD16())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UFD16(x); check("C arg UFD16", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UFD16(); check("C ret UFD16", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UFD16).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UFD16", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UFD16).Call(nil)[0].Interface().(UFD16); check("reflect.Call C ret UFD16", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UFD16).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UFD16", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UFD16).Call(nil)[0].Interface().(UFD16); check("reflect.Call Go ret UFD16", bytesOf(&r2), want, skip)
}
//llgo:union
type UMix16 struct { S struct { A int32; B float32; C float64 }; D [2]float64 }
//go:linkname st_UMix16 C.st_UMix16
func st_UMix16(v UMix16)
//go:linkname ld_UMix16 C.ld_UMix16
func ld_UMix16() UMix16
//go:linkname sz_UMix16 C.sz_UMix16
func sz_UMix16() uintptr
//go:linkname al_UMix16 C.al_UMix16
func al_UMix16() uintptr
func goSt_UMix16(v UMix16) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UMix16() UMix16 { var v UMix16; copy(bytesOf(&v), gobuf[:]); return v }
func test_UMix16(seed int) {
	skip := [][2]int{}
	var x UMix16
	eqn("sizeof UMix16", unsafe.Sizeof(x), sz_UMix16())
	eqn("alignof UMix16", unsafe.Alignof(x), al_UMix16())
	eqn("reflect size UMix16", reflect.TypeOf(x).Size(), sz_UMix16())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UMix16(x); check("C arg UMix16", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UMix16(); check("C ret UMix16", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UMix16).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UMix16", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UMix16).Call(nil)[0].Interface().(UMix16); check("reflect.Call C ret UMix16", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UMix16).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UMix16", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UMix16).Call(nil)[0].Interface().(UMix16); check("reflect.Call Go ret UMix16", bytesOf(&r2), want, skip)
}
//llgo:union
type UFI8 struct { F float32; C [8]int8 }
//go:linkname st_UFI8 C.st_UFI8
func st_UFI8(v UFI8)
//go:linkname ld_UFI8 C.ld_UFI8
func ld_UFI8() UFI8
//go:linkname sz_UFI8 C.sz_UFI8
func sz_UFI8() uintptr
//go:linkname al_UFI8 C.al_UFI8
func al_UFI8() uintptr
func goSt_UFI8(v UFI8) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UFI8() UFI8 { var v UFI8; copy(bytesOf(&v), gobuf[:]); return v }
func test_UFI8(seed int) {
	skip := [][2]int{}
	var x UFI8
	eqn("sizeof UFI8", unsafe.Sizeof(x), sz_UFI8())
	eqn("alignof UFI8", unsafe.Alignof(x), al_UFI8())
	eqn("reflect size UFI8", reflect.TypeOf(x).Size(), sz_UFI8())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UFI8(x); check("C arg UFI8", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UFI8(); check("C ret UFI8", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UFI8).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UFI8", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UFI8).Call(nil)[0].Interface().(UFI8); check("reflect.Call C ret UFI8", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UFI8).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UFI8", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UFI8).Call(nil)[0].Interface().(UFI8); check("reflect.Call Go ret UFI8", bytesOf(&r2), want, skip)
}
//llgo:union
type UF12 struct { F [3]float32 }
//go:linkname st_UF12 C.st_UF12
func st_UF12(v UF12)
//go:linkname ld_UF12 C.ld_UF12
func ld_UF12() UF12
//go:linkname sz_UF12 C.sz_UF12
func sz_UF12() uintptr
//go:linkname al_UF12 C.al_UF12
func al_UF12() uintptr
func goSt_UF12(v UF12) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UF12() UF12 { var v UF12; copy(bytesOf(&v), gobuf[:]); return v }
func test_UF12(seed int) {
	skip := [][2]int{}
	var x UF12
	eqn("sizeof UF12", unsafe.Sizeof(x), sz_UF12())
	eqn("alignof UF12", unsafe.Alignof(x), al_UF12())
	eqn("reflect size UF12", reflect.TypeOf(x).Size(), sz_UF12())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UF12(x); check("C arg UF12", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UF12(); check("C ret UF12", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UF12).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UF12", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UF12).Call(nil)[0].Interface().(UF12); check("reflect.Call C ret UF12", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UF12).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UF12", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UF12).Call(nil)[0].Interface().(UF12); check("reflect.Call Go ret UF12", bytesOf(&r2), want, skip)
}
//llgo:union
type UF1D struct { S struct { A, B, C float32 }; D float64 }
//go:linkname st_UF1D C.st_UF1D
func st_UF1D(v UF1D)
//go:linkname ld_UF1D C.ld_UF1D
func ld_UF1D() UF1D
//go:linkname sz_UF1D C.sz_UF1D
func sz_UF1D() uintptr
//go:linkname al_UF1D C.al_UF1D
func al_UF1D() uintptr
func goSt_UF1D(v UF1D) { copy(gobuf[:], bytesOf(&v)) }
func goLd_UF1D() UF1D { var v UF1D; copy(bytesOf(&v), gobuf[:]); return v }
func test_UF1D(seed int) {
	skip := [][2]int{{12,16}}
	var x UF1D
	eqn("sizeof UF1D", unsafe.Sizeof(x), sz_UF1D())
	eqn("alignof UF1D", unsafe.Alignof(x), al_UF1D())
	eqn("reflect size UF1D", reflect.TypeOf(x).Size(), sz_UF1D())
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_UF1D(x); check("C arg UF1D", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_UF1D(); check("C ret UF1D", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_UF1D).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg UF1D", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_UF1D).Call(nil)[0].Interface().(UF1D); check("reflect.Call C ret UF1D", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_UF1D).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg UF1D", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_UF1D).Call(nil)[0].Interface().(UF1D); check("reflect.Call Go ret UF1D", bytesOf(&r2), want, skip)
}
type S1 struct { A, B int8; U UC3S; F float32 }
//go:linkname st_S1 C.st_S1
func st_S1(v S1)
//go:linkname ld_S1 C.ld_S1
func ld_S1() S1
//go:linkname sz_S1 C.sz_S1
func sz_S1() uintptr
//go:linkname al_S1 C.al_S1
func al_S1() uintptr
//go:linkname off_S1_a C.off_S1_a
func off_S1_a() uintptr
//go:linkname off_S1_b C.off_S1_b
func off_S1_b() uintptr
//go:linkname off_S1_u C.off_S1_u
func off_S1_u() uintptr
//go:linkname off_S1_f C.off_S1_f
func off_S1_f() uintptr
func goSt_S1(v S1) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S1() S1 { var v S1; copy(bytesOf(&v), gobuf[:]); return v }
func test_S1(seed int) {
	skip := [][2]int{{5,8}}
	var x S1
	eqn("sizeof S1", unsafe.Sizeof(x), sz_S1())
	eqn("alignof S1", unsafe.Alignof(x), al_S1())
	eqn("reflect size S1", reflect.TypeOf(x).Size(), sz_S1())
	eqn("offsetof S1.a", unsafe.Offsetof(x.A), off_S1_a())
	{ sf, _ := reflect.TypeOf(x).FieldByName("A"); eqn("reflect offset S1.a", sf.Offset, off_S1_a()) }
	eqn("offsetof S1.b", unsafe.Offsetof(x.B), off_S1_b())
	{ sf, _ := reflect.TypeOf(x).FieldByName("B"); eqn("reflect offset S1.b", sf.Offset, off_S1_b()) }
	eqn("offsetof S1.u", unsafe.Offsetof(x.U), off_S1_u())
	{ sf, _ := reflect.TypeOf(x).FieldByName("U"); eqn("reflect offset S1.u", sf.Offset, off_S1_u()) }
	eqn("offsetof S1.f", unsafe.Offsetof(x.F), off_S1_f())
	{ sf, _ := reflect.TypeOf(x).FieldByName("F"); eqn("reflect offset S1.f", sf.Offset, off_S1_f()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S1(x); check("C arg S1", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S1(); check("C ret S1", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S1).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S1", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S1).Call(nil)[0].Interface().(S1); check("reflect.Call C ret S1", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S1).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S1", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S1).Call(nil)[0].Interface().(S1); check("reflect.Call Go ret S1", bytesOf(&r2), want, skip)
}
type S2 struct { A float32; U UIF }
//go:linkname st_S2 C.st_S2
func st_S2(v S2)
//go:linkname ld_S2 C.ld_S2
func ld_S2() S2
//go:linkname sz_S2 C.sz_S2
func sz_S2() uintptr
//go:linkname al_S2 C.al_S2
func al_S2() uintptr
//go:linkname off_S2_a C.off_S2_a
func off_S2_a() uintptr
//go:linkname off_S2_u C.off_S2_u
func off_S2_u() uintptr
func goSt_S2(v S2) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S2() S2 { var v S2; copy(bytesOf(&v), gobuf[:]); return v }
func test_S2(seed int) {
	skip := [][2]int{}
	var x S2
	eqn("sizeof S2", unsafe.Sizeof(x), sz_S2())
	eqn("alignof S2", unsafe.Alignof(x), al_S2())
	eqn("reflect size S2", reflect.TypeOf(x).Size(), sz_S2())
	eqn("offsetof S2.a", unsafe.Offsetof(x.A), off_S2_a())
	{ sf, _ := reflect.TypeOf(x).FieldByName("A"); eqn("reflect offset S2.a", sf.Offset, off_S2_a()) }
	eqn("offsetof S2.u", unsafe.Offsetof(x.U), off_S2_u())
	{ sf, _ := reflect.TypeOf(x).FieldByName("U"); eqn("reflect offset S2.u", sf.Offset, off_S2_u()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S2(x); check("C arg S2", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S2(); check("C ret S2", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S2).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S2", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S2).Call(nil)[0].Interface().(S2); check("reflect.Call C ret S2", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S2).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S2", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S2).Call(nil)[0].Interface().(S2); check("reflect.Call Go ret S2", bytesOf(&r2), want, skip)
}
type S3 struct { A float32; U UFF; C float64 }
//go:linkname st_S3 C.st_S3
func st_S3(v S3)
//go:linkname ld_S3 C.ld_S3
func ld_S3() S3
//go:linkname sz_S3 C.sz_S3
func sz_S3() uintptr
//go:linkname al_S3 C.al_S3
func al_S3() uintptr
//go:linkname off_S3_a C.off_S3_a
func off_S3_a() uintptr
//go:linkname off_S3_u C.off_S3_u
func off_S3_u() uintptr
//go:linkname off_S3_c C.off_S3_c
func off_S3_c() uintptr
func goSt_S3(v S3) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S3() S3 { var v S3; copy(bytesOf(&v), gobuf[:]); return v }
func test_S3(seed int) {
	skip := [][2]int{}
	var x S3
	eqn("sizeof S3", unsafe.Sizeof(x), sz_S3())
	eqn("alignof S3", unsafe.Alignof(x), al_S3())
	eqn("reflect size S3", reflect.TypeOf(x).Size(), sz_S3())
	eqn("offsetof S3.a", unsafe.Offsetof(x.A), off_S3_a())
	{ sf, _ := reflect.TypeOf(x).FieldByName("A"); eqn("reflect offset S3.a", sf.Offset, off_S3_a()) }
	eqn("offsetof S3.u", unsafe.Offsetof(x.U), off_S3_u())
	{ sf, _ := reflect.TypeOf(x).FieldByName("U"); eqn("reflect offset S3.u", sf.Offset, off_S3_u()) }
	eqn("offsetof S3.c", unsafe.Offsetof(x.C), off_S3_c())
	{ sf, _ := reflect.TypeOf(x).FieldByName("C"); eqn("reflect offset S3.c", sf.Offset, off_S3_c()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S3(x); check("C arg S3", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S3(); check("C ret S3", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S3).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S3", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S3).Call(nil)[0].Interface().(S3); check("reflect.Call C ret S3", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S3).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S3", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S3).Call(nil)[0].Interface().(S3); check("reflect.Call Go ret S3", bytesOf(&r2), want, skip)
}
type S4 struct { K int32; U UF3I }
//go:linkname st_S4 C.st_S4
func st_S4(v S4)
//go:linkname ld_S4 C.ld_S4
func ld_S4() S4
//go:linkname sz_S4 C.sz_S4
func sz_S4() uintptr
//go:linkname al_S4 C.al_S4
func al_S4() uintptr
//go:linkname off_S4_k C.off_S4_k
func off_S4_k() uintptr
//go:linkname off_S4_u C.off_S4_u
func off_S4_u() uintptr
func goSt_S4(v S4) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S4() S4 { var v S4; copy(bytesOf(&v), gobuf[:]); return v }
func test_S4(seed int) {
	skip := [][2]int{}
	var x S4
	eqn("sizeof S4", unsafe.Sizeof(x), sz_S4())
	eqn("alignof S4", unsafe.Alignof(x), al_S4())
	eqn("reflect size S4", reflect.TypeOf(x).Size(), sz_S4())
	eqn("offsetof S4.k", unsafe.Offsetof(x.K), off_S4_k())
	{ sf, _ := reflect.TypeOf(x).FieldByName("K"); eqn("reflect offset S4.k", sf.Offset, off_S4_k()) }
	eqn("offsetof S4.u", unsafe.Offsetof(x.U), off_S4_u())
	{ sf, _ := reflect.TypeOf(x).FieldByName("U"); eqn("reflect offset S4.u", sf.Offset, off_S4_u()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S4(x); check("C arg S4", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S4(); check("C ret S4", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S4).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S4", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S4).Call(nil)[0].Interface().(S4); check("reflect.Call C ret S4", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S4).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S4", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S4).Call(nil)[0].Interface().(S4); check("reflect.Call Go ret S4", bytesOf(&r2), want, skip)
}
type S5 struct { U [2]UFF; X float32 }
//go:linkname st_S5 C.st_S5
func st_S5(v S5)
//go:linkname ld_S5 C.ld_S5
func ld_S5() S5
//go:linkname sz_S5 C.sz_S5
func sz_S5() uintptr
//go:linkname al_S5 C.al_S5
func al_S5() uintptr
//go:linkname off_S5_u C.off_S5_u
func off_S5_u() uintptr
//go:linkname off_S5_x C.off_S5_x
func off_S5_x() uintptr
func goSt_S5(v S5) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S5() S5 { var v S5; copy(bytesOf(&v), gobuf[:]); return v }
func test_S5(seed int) {
	skip := [][2]int{}
	var x S5
	eqn("sizeof S5", unsafe.Sizeof(x), sz_S5())
	eqn("alignof S5", unsafe.Alignof(x), al_S5())
	eqn("reflect size S5", reflect.TypeOf(x).Size(), sz_S5())
	eqn("offsetof S5.u", unsafe.Offsetof(x.U), off_S5_u())
	{ sf, _ := reflect.TypeOf(x).FieldByName("U"); eqn("reflect offset S5.u", sf.Offset, off_S5_u()) }
	eqn("offsetof S5.x", unsafe.Offsetof(x.X), off_S5_x())
	{ sf, _ := reflect.TypeOf(x).FieldByName("X"); eqn("reflect offset S5.x", sf.Offset, off_S5_x()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S5(x); check("C arg S5", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S5(); check("C ret S5", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S5).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S5", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S5).Call(nil)[0].Interface().(S5); check("reflect.Call C ret S5", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S5).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S5", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S5).Call(nil)[0].Interface().(S5); check("reflect.Call Go ret S5", bytesOf(&r2), want, skip)
}
type S6 struct { A float32; U UF2L }
//go:linkname st_S6 C.st_S6
func st_S6(v S6)
//go:linkname ld_S6 C.ld_S6
func ld_S6() S6
//go:linkname sz_S6 C.sz_S6
func sz_S6() uintptr
//go:linkname al_S6 C.al_S6
func al_S6() uintptr
//go:linkname off_S6_a C.off_S6_a
func off_S6_a() uintptr
//go:linkname off_S6_u C.off_S6_u
func off_S6_u() uintptr
func goSt_S6(v S6) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S6() S6 { var v S6; copy(bytesOf(&v), gobuf[:]); return v }
func test_S6(seed int) {
	skip := [][2]int{{4,8}}
	var x S6
	eqn("sizeof S6", unsafe.Sizeof(x), sz_S6())
	eqn("alignof S6", unsafe.Alignof(x), al_S6())
	eqn("reflect size S6", reflect.TypeOf(x).Size(), sz_S6())
	eqn("offsetof S6.a", unsafe.Offsetof(x.A), off_S6_a())
	{ sf, _ := reflect.TypeOf(x).FieldByName("A"); eqn("reflect offset S6.a", sf.Offset, off_S6_a()) }
	eqn("offsetof S6.u", unsafe.Offsetof(x.U), off_S6_u())
	{ sf, _ := reflect.TypeOf(x).FieldByName("U"); eqn("reflect offset S6.u", sf.Offset, off_S6_u()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S6(x); check("C arg S6", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S6(); check("C ret S6", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S6).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S6", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S6).Call(nil)[0].Interface().(S6); check("reflect.Call C ret S6", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S6).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S6", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S6).Call(nil)[0].Interface().(S6); check("reflect.Call Go ret S6", bytesOf(&r2), want, skip)
}
type S7 struct { A int16; U, V UC3S; B int16 }
//go:linkname st_S7 C.st_S7
func st_S7(v S7)
//go:linkname ld_S7 C.ld_S7
func ld_S7() S7
//go:linkname sz_S7 C.sz_S7
func sz_S7() uintptr
//go:linkname al_S7 C.al_S7
func al_S7() uintptr
//go:linkname off_S7_a C.off_S7_a
func off_S7_a() uintptr
//go:linkname off_S7_u C.off_S7_u
func off_S7_u() uintptr
//go:linkname off_S7_v C.off_S7_v
func off_S7_v() uintptr
//go:linkname off_S7_b C.off_S7_b
func off_S7_b() uintptr
func goSt_S7(v S7) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S7() S7 { var v S7; copy(bytesOf(&v), gobuf[:]); return v }
func test_S7(seed int) {
	skip := [][2]int{{5,6},{9,10}}
	var x S7
	eqn("sizeof S7", unsafe.Sizeof(x), sz_S7())
	eqn("alignof S7", unsafe.Alignof(x), al_S7())
	eqn("reflect size S7", reflect.TypeOf(x).Size(), sz_S7())
	eqn("offsetof S7.a", unsafe.Offsetof(x.A), off_S7_a())
	{ sf, _ := reflect.TypeOf(x).FieldByName("A"); eqn("reflect offset S7.a", sf.Offset, off_S7_a()) }
	eqn("offsetof S7.u", unsafe.Offsetof(x.U), off_S7_u())
	{ sf, _ := reflect.TypeOf(x).FieldByName("U"); eqn("reflect offset S7.u", sf.Offset, off_S7_u()) }
	eqn("offsetof S7.v", unsafe.Offsetof(x.V), off_S7_v())
	{ sf, _ := reflect.TypeOf(x).FieldByName("V"); eqn("reflect offset S7.v", sf.Offset, off_S7_v()) }
	eqn("offsetof S7.b", unsafe.Offsetof(x.B), off_S7_b())
	{ sf, _ := reflect.TypeOf(x).FieldByName("B"); eqn("reflect offset S7.b", sf.Offset, off_S7_b()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S7(x); check("C arg S7", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S7(); check("C ret S7", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S7).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S7", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S7).Call(nil)[0].Interface().(S7); check("reflect.Call C ret S7", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S7).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S7", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S7).Call(nil)[0].Interface().(S7); check("reflect.Call Go ret S7", bytesOf(&r2), want, skip)
}
type S8 struct { C UCX; F float32 }
//go:linkname st_S8 C.st_S8
func st_S8(v S8)
//go:linkname ld_S8 C.ld_S8
func ld_S8() S8
//go:linkname sz_S8 C.sz_S8
func sz_S8() uintptr
//go:linkname al_S8 C.al_S8
func al_S8() uintptr
//go:linkname off_S8_c C.off_S8_c
func off_S8_c() uintptr
//go:linkname off_S8_f C.off_S8_f
func off_S8_f() uintptr
func goSt_S8(v S8) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S8() S8 { var v S8; copy(bytesOf(&v), gobuf[:]); return v }
func test_S8(seed int) {
	skip := [][2]int{{12,16}}
	var x S8
	eqn("sizeof S8", unsafe.Sizeof(x), sz_S8())
	eqn("alignof S8", unsafe.Alignof(x), al_S8())
	eqn("reflect size S8", reflect.TypeOf(x).Size(), sz_S8())
	eqn("offsetof S8.c", unsafe.Offsetof(x.C), off_S8_c())
	{ sf, _ := reflect.TypeOf(x).FieldByName("C"); eqn("reflect offset S8.c", sf.Offset, off_S8_c()) }
	eqn("offsetof S8.f", unsafe.Offsetof(x.F), off_S8_f())
	{ sf, _ := reflect.TypeOf(x).FieldByName("F"); eqn("reflect offset S8.f", sf.Offset, off_S8_f()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S8(x); check("C arg S8", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S8(); check("C ret S8", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S8).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S8", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S8).Call(nil)[0].Interface().(S8); check("reflect.Call C ret S8", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S8).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S8", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S8).Call(nil)[0].Interface().(S8); check("reflect.Call Go ret S8", bytesOf(&r2), want, skip)
}
type S9 struct { A float32; U UNest2; B float32 }
//go:linkname st_S9 C.st_S9
func st_S9(v S9)
//go:linkname ld_S9 C.ld_S9
func ld_S9() S9
//go:linkname sz_S9 C.sz_S9
func sz_S9() uintptr
//go:linkname al_S9 C.al_S9
func al_S9() uintptr
//go:linkname off_S9_a C.off_S9_a
func off_S9_a() uintptr
//go:linkname off_S9_u C.off_S9_u
func off_S9_u() uintptr
//go:linkname off_S9_b C.off_S9_b
func off_S9_b() uintptr
func goSt_S9(v S9) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S9() S9 { var v S9; copy(bytesOf(&v), gobuf[:]); return v }
func test_S9(seed int) {
	skip := [][2]int{}
	var x S9
	eqn("sizeof S9", unsafe.Sizeof(x), sz_S9())
	eqn("alignof S9", unsafe.Alignof(x), al_S9())
	eqn("reflect size S9", reflect.TypeOf(x).Size(), sz_S9())
	eqn("offsetof S9.a", unsafe.Offsetof(x.A), off_S9_a())
	{ sf, _ := reflect.TypeOf(x).FieldByName("A"); eqn("reflect offset S9.a", sf.Offset, off_S9_a()) }
	eqn("offsetof S9.u", unsafe.Offsetof(x.U), off_S9_u())
	{ sf, _ := reflect.TypeOf(x).FieldByName("U"); eqn("reflect offset S9.u", sf.Offset, off_S9_u()) }
	eqn("offsetof S9.b", unsafe.Offsetof(x.B), off_S9_b())
	{ sf, _ := reflect.TypeOf(x).FieldByName("B"); eqn("reflect offset S9.b", sf.Offset, off_S9_b()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S9(x); check("C arg S9", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S9(); check("C ret S9", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S9).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S9", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S9).Call(nil)[0].Interface().(S9); check("reflect.Call C ret S9", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S9).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S9", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S9).Call(nil)[0].Interface().(S9); check("reflect.Call Go ret S9", bytesOf(&r2), want, skip)
}
type S10 struct { A uint8; U UC5; S uint16 }
//go:linkname st_S10 C.st_S10
func st_S10(v S10)
//go:linkname ld_S10 C.ld_S10
func ld_S10() S10
//go:linkname sz_S10 C.sz_S10
func sz_S10() uintptr
//go:linkname al_S10 C.al_S10
func al_S10() uintptr
//go:linkname off_S10_a C.off_S10_a
func off_S10_a() uintptr
//go:linkname off_S10_u C.off_S10_u
func off_S10_u() uintptr
//go:linkname off_S10_s C.off_S10_s
func off_S10_s() uintptr
func goSt_S10(v S10) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S10() S10 { var v S10; copy(bytesOf(&v), gobuf[:]); return v }
func test_S10(seed int) {
	skip := [][2]int{}
	var x S10
	eqn("sizeof S10", unsafe.Sizeof(x), sz_S10())
	eqn("alignof S10", unsafe.Alignof(x), al_S10())
	eqn("reflect size S10", reflect.TypeOf(x).Size(), sz_S10())
	eqn("offsetof S10.a", unsafe.Offsetof(x.A), off_S10_a())
	{ sf, _ := reflect.TypeOf(x).FieldByName("A"); eqn("reflect offset S10.a", sf.Offset, off_S10_a()) }
	eqn("offsetof S10.u", unsafe.Offsetof(x.U), off_S10_u())
	{ sf, _ := reflect.TypeOf(x).FieldByName("U"); eqn("reflect offset S10.u", sf.Offset, off_S10_u()) }
	eqn("offsetof S10.s", unsafe.Offsetof(x.S), off_S10_s())
	{ sf, _ := reflect.TypeOf(x).FieldByName("S"); eqn("reflect offset S10.s", sf.Offset, off_S10_s()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S10(x); check("C arg S10", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S10(); check("C ret S10", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S10).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S10", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S10).Call(nil)[0].Interface().(S10); check("reflect.Call C ret S10", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S10).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S10", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S10).Call(nil)[0].Interface().(S10); check("reflect.Call Go ret S10", bytesOf(&r2), want, skip)
}
type S11 struct { U UBig; X int32 }
//go:linkname st_S11 C.st_S11
func st_S11(v S11)
//go:linkname ld_S11 C.ld_S11
func ld_S11() S11
//go:linkname sz_S11 C.sz_S11
func sz_S11() uintptr
//go:linkname al_S11 C.al_S11
func al_S11() uintptr
//go:linkname off_S11_u C.off_S11_u
func off_S11_u() uintptr
//go:linkname off_S11_x C.off_S11_x
func off_S11_x() uintptr
func goSt_S11(v S11) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S11() S11 { var v S11; copy(bytesOf(&v), gobuf[:]); return v }
func test_S11(seed int) {
	skip := [][2]int{{28,32}}
	var x S11
	eqn("sizeof S11", unsafe.Sizeof(x), sz_S11())
	eqn("alignof S11", unsafe.Alignof(x), al_S11())
	eqn("reflect size S11", reflect.TypeOf(x).Size(), sz_S11())
	eqn("offsetof S11.u", unsafe.Offsetof(x.U), off_S11_u())
	{ sf, _ := reflect.TypeOf(x).FieldByName("U"); eqn("reflect offset S11.u", sf.Offset, off_S11_u()) }
	eqn("offsetof S11.x", unsafe.Offsetof(x.X), off_S11_x())
	{ sf, _ := reflect.TypeOf(x).FieldByName("X"); eqn("reflect offset S11.x", sf.Offset, off_S11_x()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S11(x); check("C arg S11", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S11(); check("C ret S11", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S11).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S11", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S11).Call(nil)[0].Interface().(S11); check("reflect.Call C ret S11", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S11).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S11", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S11).Call(nil)[0].Interface().(S11); check("reflect.Call Go ret S11", bytesOf(&r2), want, skip)
}
type S12 struct { A float32; U UFI8 }
//go:linkname st_S12 C.st_S12
func st_S12(v S12)
//go:linkname ld_S12 C.ld_S12
func ld_S12() S12
//go:linkname sz_S12 C.sz_S12
func sz_S12() uintptr
//go:linkname al_S12 C.al_S12
func al_S12() uintptr
//go:linkname off_S12_a C.off_S12_a
func off_S12_a() uintptr
//go:linkname off_S12_u C.off_S12_u
func off_S12_u() uintptr
func goSt_S12(v S12) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S12() S12 { var v S12; copy(bytesOf(&v), gobuf[:]); return v }
func test_S12(seed int) {
	skip := [][2]int{}
	var x S12
	eqn("sizeof S12", unsafe.Sizeof(x), sz_S12())
	eqn("alignof S12", unsafe.Alignof(x), al_S12())
	eqn("reflect size S12", reflect.TypeOf(x).Size(), sz_S12())
	eqn("offsetof S12.a", unsafe.Offsetof(x.A), off_S12_a())
	{ sf, _ := reflect.TypeOf(x).FieldByName("A"); eqn("reflect offset S12.a", sf.Offset, off_S12_a()) }
	eqn("offsetof S12.u", unsafe.Offsetof(x.U), off_S12_u())
	{ sf, _ := reflect.TypeOf(x).FieldByName("U"); eqn("reflect offset S12.u", sf.Offset, off_S12_u()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S12(x); check("C arg S12", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S12(); check("C ret S12", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S12).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S12", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S12).Call(nil)[0].Interface().(S12); check("reflect.Call C ret S12", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S12).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S12", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S12).Call(nil)[0].Interface().(S12); check("reflect.Call Go ret S12", bytesOf(&r2), want, skip)
}
type S13 struct { A float32; U UF12 }
//go:linkname st_S13 C.st_S13
func st_S13(v S13)
//go:linkname ld_S13 C.ld_S13
func ld_S13() S13
//go:linkname sz_S13 C.sz_S13
func sz_S13() uintptr
//go:linkname al_S13 C.al_S13
func al_S13() uintptr
//go:linkname off_S13_a C.off_S13_a
func off_S13_a() uintptr
//go:linkname off_S13_u C.off_S13_u
func off_S13_u() uintptr
func goSt_S13(v S13) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S13() S13 { var v S13; copy(bytesOf(&v), gobuf[:]); return v }
func test_S13(seed int) {
	skip := [][2]int{}
	var x S13
	eqn("sizeof S13", unsafe.Sizeof(x), sz_S13())
	eqn("alignof S13", unsafe.Alignof(x), al_S13())
	eqn("reflect size S13", reflect.TypeOf(x).Size(), sz_S13())
	eqn("offsetof S13.a", unsafe.Offsetof(x.A), off_S13_a())
	{ sf, _ := reflect.TypeOf(x).FieldByName("A"); eqn("reflect offset S13.a", sf.Offset, off_S13_a()) }
	eqn("offsetof S13.u", unsafe.Offsetof(x.U), off_S13_u())
	{ sf, _ := reflect.TypeOf(x).FieldByName("U"); eqn("reflect offset S13.u", sf.Offset, off_S13_u()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S13(x); check("C arg S13", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S13(); check("C ret S13", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S13).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S13", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S13).Call(nil)[0].Interface().(S13); check("reflect.Call C ret S13", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S13).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S13", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S13).Call(nil)[0].Interface().(S13); check("reflect.Call Go ret S13", bytesOf(&r2), want, skip)
}
type S14 struct { U UF1D }
//go:linkname st_S14 C.st_S14
func st_S14(v S14)
//go:linkname ld_S14 C.ld_S14
func ld_S14() S14
//go:linkname sz_S14 C.sz_S14
func sz_S14() uintptr
//go:linkname al_S14 C.al_S14
func al_S14() uintptr
//go:linkname off_S14_u C.off_S14_u
func off_S14_u() uintptr
func goSt_S14(v S14) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S14() S14 { var v S14; copy(bytesOf(&v), gobuf[:]); return v }
func test_S14(seed int) {
	skip := [][2]int{{12,16}}
	var x S14
	eqn("sizeof S14", unsafe.Sizeof(x), sz_S14())
	eqn("alignof S14", unsafe.Alignof(x), al_S14())
	eqn("reflect size S14", reflect.TypeOf(x).Size(), sz_S14())
	eqn("offsetof S14.u", unsafe.Offsetof(x.U), off_S14_u())
	{ sf, _ := reflect.TypeOf(x).FieldByName("U"); eqn("reflect offset S14.u", sf.Offset, off_S14_u()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S14(x); check("C arg S14", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S14(); check("C ret S14", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S14).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S14", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S14).Call(nil)[0].Interface().(S14); check("reflect.Call C ret S14", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S14).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S14", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S14).Call(nil)[0].Interface().(S14); check("reflect.Call Go ret S14", bytesOf(&r2), want, skip)
}
type S15 struct { A int8; U UFF; B float32 }
//go:linkname st_S15 C.st_S15
func st_S15(v S15)
//go:linkname ld_S15 C.ld_S15
func ld_S15() S15
//go:linkname sz_S15 C.sz_S15
func sz_S15() uintptr
//go:linkname al_S15 C.al_S15
func al_S15() uintptr
//go:linkname off_S15_a C.off_S15_a
func off_S15_a() uintptr
//go:linkname off_S15_u C.off_S15_u
func off_S15_u() uintptr
//go:linkname off_S15_b C.off_S15_b
func off_S15_b() uintptr
func goSt_S15(v S15) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S15() S15 { var v S15; copy(bytesOf(&v), gobuf[:]); return v }
func test_S15(seed int) {
	skip := [][2]int{{1,4}}
	var x S15
	eqn("sizeof S15", unsafe.Sizeof(x), sz_S15())
	eqn("alignof S15", unsafe.Alignof(x), al_S15())
	eqn("reflect size S15", reflect.TypeOf(x).Size(), sz_S15())
	eqn("offsetof S15.a", unsafe.Offsetof(x.A), off_S15_a())
	{ sf, _ := reflect.TypeOf(x).FieldByName("A"); eqn("reflect offset S15.a", sf.Offset, off_S15_a()) }
	eqn("offsetof S15.u", unsafe.Offsetof(x.U), off_S15_u())
	{ sf, _ := reflect.TypeOf(x).FieldByName("U"); eqn("reflect offset S15.u", sf.Offset, off_S15_u()) }
	eqn("offsetof S15.b", unsafe.Offsetof(x.B), off_S15_b())
	{ sf, _ := reflect.TypeOf(x).FieldByName("B"); eqn("reflect offset S15.b", sf.Offset, off_S15_b()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S15(x); check("C arg S15", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S15(); check("C ret S15", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S15).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S15", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S15).Call(nil)[0].Interface().(S15); check("reflect.Call C ret S15", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S15).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S15", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S15).Call(nil)[0].Interface().(S15); check("reflect.Call Go ret S15", bytesOf(&r2), want, skip)
}
type S16 struct { A, B, C float32; U UFF }
//go:linkname st_S16 C.st_S16
func st_S16(v S16)
//go:linkname ld_S16 C.ld_S16
func ld_S16() S16
//go:linkname sz_S16 C.sz_S16
func sz_S16() uintptr
//go:linkname al_S16 C.al_S16
func al_S16() uintptr
//go:linkname off_S16_a C.off_S16_a
func off_S16_a() uintptr
//go:linkname off_S16_b C.off_S16_b
func off_S16_b() uintptr
//go:linkname off_S16_c C.off_S16_c
func off_S16_c() uintptr
//go:linkname off_S16_u C.off_S16_u
func off_S16_u() uintptr
func goSt_S16(v S16) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S16() S16 { var v S16; copy(bytesOf(&v), gobuf[:]); return v }
func test_S16(seed int) {
	skip := [][2]int{}
	var x S16
	eqn("sizeof S16", unsafe.Sizeof(x), sz_S16())
	eqn("alignof S16", unsafe.Alignof(x), al_S16())
	eqn("reflect size S16", reflect.TypeOf(x).Size(), sz_S16())
	eqn("offsetof S16.a", unsafe.Offsetof(x.A), off_S16_a())
	{ sf, _ := reflect.TypeOf(x).FieldByName("A"); eqn("reflect offset S16.a", sf.Offset, off_S16_a()) }
	eqn("offsetof S16.b", unsafe.Offsetof(x.B), off_S16_b())
	{ sf, _ := reflect.TypeOf(x).FieldByName("B"); eqn("reflect offset S16.b", sf.Offset, off_S16_b()) }
	eqn("offsetof S16.c", unsafe.Offsetof(x.C), off_S16_c())
	{ sf, _ := reflect.TypeOf(x).FieldByName("C"); eqn("reflect offset S16.c", sf.Offset, off_S16_c()) }
	eqn("offsetof S16.u", unsafe.Offsetof(x.U), off_S16_u())
	{ sf, _ := reflect.TypeOf(x).FieldByName("U"); eqn("reflect offset S16.u", sf.Offset, off_S16_u()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S16(x); check("C arg S16", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S16(); check("C ret S16", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S16).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S16", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S16).Call(nil)[0].Interface().(S16); check("reflect.Call C ret S16", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S16).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S16", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S16).Call(nil)[0].Interface().(S16); check("reflect.Call Go ret S16", bytesOf(&r2), want, skip)
}
type S17 struct { D float64; U UF3I }
//go:linkname st_S17 C.st_S17
func st_S17(v S17)
//go:linkname ld_S17 C.ld_S17
func ld_S17() S17
//go:linkname sz_S17 C.sz_S17
func sz_S17() uintptr
//go:linkname al_S17 C.al_S17
func al_S17() uintptr
//go:linkname off_S17_d C.off_S17_d
func off_S17_d() uintptr
//go:linkname off_S17_u C.off_S17_u
func off_S17_u() uintptr
func goSt_S17(v S17) { copy(gobuf[:], bytesOf(&v)) }
func goLd_S17() S17 { var v S17; copy(bytesOf(&v), gobuf[:]); return v }
func test_S17(seed int) {
	skip := [][2]int{}
	var x S17
	eqn("sizeof S17", unsafe.Sizeof(x), sz_S17())
	eqn("alignof S17", unsafe.Alignof(x), al_S17())
	eqn("reflect size S17", reflect.TypeOf(x).Size(), sz_S17())
	eqn("offsetof S17.d", unsafe.Offsetof(x.D), off_S17_d())
	{ sf, _ := reflect.TypeOf(x).FieldByName("D"); eqn("reflect offset S17.d", sf.Offset, off_S17_d()) }
	eqn("offsetof S17.u", unsafe.Offsetof(x.U), off_S17_u())
	{ sf, _ := reflect.TypeOf(x).FieldByName("U"); eqn("reflect offset S17.u", sf.Offset, off_S17_u()) }
	want := make([]byte, unsafe.Sizeof(x))
	fill(want, seed); fill(bytesOf(&x), seed)
	st_S17(x); check("C arg S17", bufp()[:], want, skip)
	fill(want, seed+1); fill(bufp()[:len(want)], seed+1)
	y := ld_S17(); check("C ret S17", bytesOf(&y), want, skip)
	fill(want, seed+2); fill(bytesOf(&x), seed+2)
	reflect.ValueOf(st_S17).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call C arg S17", bufp()[:], want, skip)
	fill(want, seed+3); fill(bufp()[:len(want)], seed+3)
	r := reflect.ValueOf(ld_S17).Call(nil)[0].Interface().(S17); check("reflect.Call C ret S17", bytesOf(&r), want, skip)
	fill(want, seed+4); fill(bytesOf(&x), seed+4)
	reflect.ValueOf(goSt_S17).Call([]reflect.Value{reflect.ValueOf(x)}); check("reflect.Call Go arg S17", gobuf[:], want, skip)
	fill(want, seed+5); fill(gobuf[:len(want)], seed+5)
	r2 := reflect.ValueOf(goLd_S17).Call(nil)[0].Interface().(S17); check("reflect.Call Go ret S17", bytesOf(&r2), want, skip)
}
//go:linkname st5_UF4 C.st5_UF4
func st5_UF4(a, b, c, d, e UF4)
//go:linkname st4_UC128 C.st4_UC128
func st4_UC128(a, b, c, d UC128)
//go:linkname stmix C.stmix
func stmix(x int8, a UIF, y float64, b S3, c UF3I, z float32, d S6, e UC3S)
func testMulti() {
	var a [5]UF4
	want := make([]byte, 80)
	fill(want, 3)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&a)), 80), want)
	st5_UF4(a[0], a[1], a[2], a[3], a[4]); check("C 5xUF4 args", bufp()[:], want, nil)
	reflect.ValueOf(st5_UF4).Call([]reflect.Value{reflect.ValueOf(a[0]), reflect.ValueOf(a[1]), reflect.ValueOf(a[2]), reflect.ValueOf(a[3]), reflect.ValueOf(a[4])}); check("reflect C 5xUF4 args", bufp()[:], want, nil)
	var b [4]UC128
	want = make([]byte, 64)
	fill(want, 5)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&b)), 64), want)
	st4_UC128(b[0], b[1], b[2], b[3]); check("C 4xUC128 args", bufp()[:], want, nil)
	var ua UIF; var sb S3; var uc UF3I; var sd S6; var ue UC3S
	fill(bytesOf(&ua), 1); fill(bytesOf(&sb), 2); fill(bytesOf(&uc), 3); fill(bytesOf(&sd), 4); fill(bytesOf(&ue), 5)
	y := 2.5
	var z float32 = 7.25
	want = make([]byte, 64)
	want[0] = 0x7f
	copy(want[1:], bytesOf(&ua)); copy(want[5:], bytesOf(&y)); copy(want[13:], bytesOf(&sb)); copy(want[29:], bytesOf(&uc)); copy(want[41:], bytesOf(&z)); copy(want[45:], bytesOf(&sd)); copy(want[61:], bytesOf(&ue)[:3])
	skip := [][2]int{{45 + 4, 45 + 8}}
	stmix(0x7f, ua, y, sb, uc, z, sd, ue); check("C mixed args", bufp()[:], want, skip)
	reflect.ValueOf(stmix).Call([]reflect.Value{reflect.ValueOf(int8(0x7f)), reflect.ValueOf(ua), reflect.ValueOf(y), reflect.ValueOf(sb), reflect.ValueOf(uc), reflect.ValueOf(z), reflect.ValueOf(sd), reflect.ValueOf(ue)}); check("reflect C mixed args", bufp()[:], want, skip)
}
func main() {
	test_UIF(1)
	test_UFF(14)
	test_UDF2(27)
	test_UF2L(40)
	test_UF3I(53)
	test_UF4(66)
	test_UF4I(79)
	test_UC3S(92)
	test_UC5(105)
	test_UC6S(118)
	test_UCX(131)
	test_UC128(144)
	test_UZF(157)
	test_UBig(170)
	test_UBF(183)
	test_UP(196)
	test_UNest(209)
	test_UNest2(222)
	test_UDI(235)
	test_USP(248)
	test_UFD16(261)
	test_UMix16(274)
	test_UFI8(287)
	test_UF12(300)
	test_UF1D(313)
	test_S1(326)
	test_S2(339)
	test_S3(352)
	test_S4(365)
	test_S5(378)
	test_S6(391)
	test_S7(404)
	test_S8(417)
	test_S9(430)
	test_S10(443)
	test_S11(456)
	test_S12(469)
	test_S13(482)
	test_S14(495)
	test_S15(508)
	test_S16(521)
	test_S17(534)
	testMulti()
	fmt.Println("abi done, fails =", fails)
}
