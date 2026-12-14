package main

import (
	"fmt"
	"unsafe"
)

const LLGoFiles = "_wrap/x.c"

//llgo:union
type U1 struct{ B [3]uint8 }

//llgo:union
type U2 struct {
	S int16
	B [5]uint8
}

//llgo:union
type U3 struct {
	C complex64
	I int32
}

//llgo:union
type U4 struct {
	B bool
	F float32
}

//llgo:union
type U5 struct {
	F [3]float32
	I int32
}

//llgo:union
type U6 struct {
	D float64
	F [2]float32
}

//llgo:union
type U7 struct {
	S struct {
		A float32
		D float64
	}
	L int64
}

//llgo:union
type U8 struct{ D [3]float64 }

type S2 struct {
	C uint8
	U U2
	T uint8
}
type S6 struct {
	X float32
	U U6
}
type S1 struct {
	C int8
	U U1
	S int16
}
type S4 struct {
	A float32
	U U4
	B float32
	C float32
}
type S3 struct {
	U U3
	F float32
}

//go:linkname hU1 C.hU1
func hU1(U1) uint32

//go:linkname hU2 C.hU2
func hU2(U2) uint32

//go:linkname hU3 C.hU3
func hU3(U3) uint32

//go:linkname hU4 C.hU4
func hU4(U4) uint32

//go:linkname hU5 C.hU5
func hU5(U5) uint32

//go:linkname hU6 C.hU6
func hU6(U6) uint32

//go:linkname hU7 C.hU7
func hU7(U7) uint32

//go:linkname hU8 C.hU8
func hU8(U8) uint32

//go:linkname hS2 C.hS2
func hS2(S2) uint32

//go:linkname hS6 C.hS6
func hS6(S6) uint32

//go:linkname hS1 C.hS1
func hS1(S1) uint32

//go:linkname hS4 C.hS4
func hS4(S4) uint32

//go:linkname hS3 C.hS3
func hS3(S3) uint32

//go:linkname mix C.mix
func mix(a float64, u U6, b float32, v U4, w U3, x U2, y U1, c float64) float64

//go:linkname rU1 C.rU1
func rU1(int32) U1

//go:linkname rU2 C.rU2
func rU2(int32) U2

//go:linkname rU3 C.rU3
func rU3(float32, float32) U3

//go:linkname rU4 C.rU4
func rU4(float32) U4

//go:linkname rU5 C.rU5
func rU5(float32) U5

//go:linkname rU6 C.rU6
func rU6(float32) U6

//go:linkname rU7 C.rU7
func rU7(float64) U7

//go:linkname rU8 C.rU8
func rU8(float64) U8

//go:linkname rS2 C.rS2
func rS2(int32) S2

//go:linkname rS6 C.rS6
func rS6(float32, float64) S6

//go:linkname rS1 C.rS1
func rS1(int32) S1

//go:linkname rS4 C.rS4
func rS4(float32) S4

//go:linkname rS3 C.rS3
func rS3(float32) S3

func main() {
	fmt.Printf("sizes %d/%d %d/%d %d/%d %d/%d %d/%d %d/%d %d/%d %d/%d\n", unsafe.Sizeof(U1{}), unsafe.Alignof(U1{}), unsafe.Sizeof(U2{}), unsafe.Alignof(U2{}), unsafe.Sizeof(U3{}), unsafe.Alignof(U3{}), unsafe.Sizeof(U4{}), unsafe.Alignof(U4{}), unsafe.Sizeof(U5{}), unsafe.Alignof(U5{}), unsafe.Sizeof(U6{}), unsafe.Alignof(U6{}), unsafe.Sizeof(U7{}), unsafe.Alignof(U7{}), unsafe.Sizeof(U8{}), unsafe.Alignof(U8{}))
	var s2 S2
	var s6 S6
	var s1 S1
	fmt.Printf("ssizes %d/%d off %d %d | %d/%d off %d | %d/%d off %d %d | %d %d\n", unsafe.Sizeof(s2), unsafe.Alignof(s2), unsafe.Offsetof(s2.U), unsafe.Offsetof(s2.T), unsafe.Sizeof(s6), unsafe.Alignof(s6), unsafe.Offsetof(s6.U), unsafe.Sizeof(s1), unsafe.Alignof(s1), unsafe.Offsetof(s1.U), unsafe.Offsetof(s1.S), unsafe.Sizeof(S4{}), unsafe.Sizeof(S3{}))
	u1 := U1{B: [3]uint8{1, 2, 3}}
	var u2 U2
	u2.B[0], u2.B[4] = 1, 5
	u3 := U3{C: complex(1.5, 2.5)}
	u4 := U4{F: 3.25}
	u5 := U5{F: [3]float32{1, 2, 3}}
	u6 := U6{F: [2]float32{1, 2}}
	var u7 U7
	u7.S.A, u7.S.D = 1.5, 2.5
	u8 := U8{D: [3]float64{1, 2, 3}}
	fmt.Printf("h %d %d %d %d %d %d %d %d\n", hU1(u1), hU2(u2), hU3(u3), hU4(u4), hU5(u5), hU6(u6), hU7(u7), hU8(u8))
	s2 = S2{C: 1, T: 3}
	s2.U.B[4] = 2
	s6 = S6{X: 1.5}
	s6.U.D = 2.5
	s1 = S1{C: 1, S: 3}
	s1.U.B[2] = 2
	s4 := S4{A: 1, B: 3, C: 4}
	s4.U.F = 2
	s3 := S3{U: U3{C: complex(1, 2)}, F: 3}
	fmt.Printf("hs %d %d %d %d %d\n", hS2(s2), hS6(s6), hS1(s1), hS4(s4), hS3(s3))
	fmt.Printf("mix %g\n", mix(1, u6, 2, u4, u3, u2, u1, 4))
	a, b, c, d, e, f, g, k := rU1(7), rU2(7), rU3(1.5, 2.5), rU4(3.5), rU5(1), rU6(1.5), rU7(4.5), rU8(1)
	fmt.Printf("r %d %d %d | %d %d | %g %g | %g | %g %g %g | %g %g | %g %g | %g %g %g\n", a.B[0], a.B[1], a.B[2], b.B[0], b.B[4], real(c.C), imag(c.C), d.F, e.F[0], e.F[1], e.F[2], f.F[0], f.F[1], g.S.A, g.S.D, k.D[0], k.D[1], k.D[2])
	t2, t6, t1, t4, t3 := rS2(7), rS6(1.5, 2.5), rS1(7), rS4(1), rS3(1)
	fmt.Printf("rs %d %d %d | %g %g | %d %d %d | %g %g %g %g | %g %g %g\n", t2.C, t2.U.B[4], t2.T, t6.X, t6.U.D, t1.C, t1.U.B[2], t1.S, t4.A, t4.U.F, t4.B, t4.C, real(t3.U.C), imag(t3.U.C), t3.F)
}
