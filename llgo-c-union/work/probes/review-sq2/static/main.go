package main

import (
	"fmt"
	"math"
	"unsafe"
)

var fails int

func ck(what string, got, want any) {
	if fmt.Sprint(got) != fmt.Sprint(want) {
		fails++
		fmt.Printf("FAIL %s: got %v want %v\n", what, got, want)
	}
}

//llgo:union
type V struct {
	I  int32
	D  float64
	P  *byte
	B  [8]uint8
	F  float32
	C  complex64
	BL bool
	I8 int8
	U  uint64
}

//llgo:union
type U2 struct {
	A uint16
	C [3]uint8
}

//llgo:union
type Inner struct {
	S struct {
		X int8
		Y int32
	}
	F float32
}

//llgo:union
type Outer struct {
	In  Inner
	Arr [2]U2
	Q   uint64
}

type Odd struct {
	X int8
	U U2
	Y int8
	V V
	Z int8
}

type Named int16

//llgo:union
type WithNamed struct {
	N Named
	B [2]byte
}

var target byte = 42

var (
	gI    = V{I: -2}
	gD    = V{D: 1.5}
	gF    = V{F: -1.25}
	gC    = V{C: complex(1, -2)}
	gBL   = V{BL: true}
	gI8   = V{I8: -1}
	gU    = V{U: math.MaxUint64 - 1}
	gB    = V{B: [8]uint8{1, 2, 3, 4, 5, 6, 7, 8}}
	gBs   = V{B: [8]uint8{3: 9, 7: 1}}
	gP    = V{P: &target}
	gNilP = V{P: nil}
	gZero = V{}
	gOdd  = Odd{X: 1, U: U2{C: [3]uint8{9, 8, 7}}, Y: 2, V: V{D: -0.5}, Z: 3}
	gOut  = Outer{In: Inner{S: struct {
		X int8
		Y int32
	}{X: -1, Y: 0x01020304}}}
	gOutArr = Outer{Arr: [2]U2{{A: 0xFFFF}, {C: [3]uint8{0, 0, 7}}}}
	gNamed  = WithNamed{N: -2}
	gBig    = [5000]Odd{0: {X: 1, U: U2{A: 0x1234}}, 2500: {V: V{D: 2}}, 4999: {U: U2{C: [3]uint8{1, 2, 3}}, Z: 4}}
	gBigU   = [4096]V{1: {I: 1}, 4095: {D: math.Inf(-1)}}
	gArrP   = [3]V{{P: &target}, {I: 3}}
	gConst  = V{D: math.Pi}
	gSlice  = []V{{I: 1}, {D: 1}}
	gPtr    = &V{D: 3}
	gMap    = map[int]V{1: {D: 1}}
)

func main() {
	ck("I", gI.U, uint64(0xfffffffe))
	ck("D", gD.U, math.Float64bits(1.5))
	ck("F", gF.U, uint64(math.Float32bits(-1.25)))
	ck("C", gC.U, uint64(math.Float32bits(1))|uint64(math.Float32bits(-2))<<32)
	ck("BL", gBL.U, 1)
	ck("I8", gI8.U, 0xff)
	ck("U", gU.U, uint64(math.MaxUint64-1))
	ck("B", gB.U, 0x0807060504030201)
	ck("Bs", gBs.U, 0x0100000009000000)
	ck("P", *gP.P, 42)
	ck("P bits", gP.U, uint64(uintptr(unsafe.Pointer(&target))))
	ck("nilP", gNilP.U, 0)
	ck("zero", gZero.U, 0)
	ck("Odd", fmt.Sprint(gOdd.X, gOdd.U.A, gOdd.Y, math.Float64bits(gOdd.V.D) == math.Float64bits(-0.5), gOdd.Z), "1 2057 2 true 3")
	ck("Outer", fmt.Sprintf("%#x %d %#x", gOut.Q, gOut.In.S.X, gOut.In.S.Y), "0x1020304000000ff -1 0x1020304")
	ck("OuterArr", fmt.Sprintf("%#x", gOutArr.Q), "0x700000000ffff")
	ck("Named", gNamed.B, [2]byte{0xfe, 0xff})
	ck("Big", fmt.Sprint(gBig[0].U.A, gBig[0].X, math.Float64bits(gBig[2500].V.D) == math.Float64bits(2), gBig[4999].U.A, gBig[4999].Z, gBig[1].U.A), "4660 1 true 513 4 0")
	ck("BigU", fmt.Sprint(gBigU[1].U, gBigU[4095].U == math.Float64bits(math.Inf(-1)), gBigU[2].U), "1 true 0")
	ck("ArrP", fmt.Sprint(*gArrP[0].P, gArrP[1].I, gArrP[2].U), "42 3 0")
	ck("Const", gConst.U, math.Float64bits(math.Pi))
	ck("Slice", fmt.Sprint(gSlice[0].U, gSlice[1].U == math.Float64bits(1)), "1 true")
	ck("Ptr", gPtr.U, math.Float64bits(3))
	ck("Map", gMap[1].U, math.Float64bits(1))
	fmt.Println("static done, fails =", fails)
}
