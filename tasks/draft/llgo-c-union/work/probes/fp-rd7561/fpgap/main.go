package main

import (
	"fmt"
	"math"
	"reflect"
	_ "unsafe"
)

const LLGoFiles = "_wrap/g.c"

//llgo:union
type FF struct {
	F [2]float32
	G float32
}

type KF struct {
	K int32
	U FF
}

type FK struct {
	U FF
	K int32
}

//llgo:union
type FT struct {
	F [3]float32
	G float32
}

type KFT struct {
	K int32
	U FT
}

//llgo:union
type SSE8 struct {
	D float64
	F [2]float32
}

//llgo:union
type IntF struct {
	F float32
	I int32
}

//llgo:union
type Twelve struct {
	I int32
	F [3]float32
}

//go:linkname ffSum C.ff_sum
func ffSum(u FF) float64

//go:linkname ffMake C.ff_make
func ffMake(a, b float32) FF

//go:linkname kfSum C.kf_sum
func kfSum(s KF) float64

//go:linkname kfMake C.kf_make
func kfMake(k int32, a, b float32) KF

//go:linkname fkSum C.fk_sum
func fkSum(s FK) float64

//go:linkname kftSum C.kft_sum
func kftSum(s KFT) float64

//go:linkname kftMake C.kft_make
func kftMake(k int32) KFT

//go:linkname ff9 C.ff9
func ff9(a, b, c, d, e, f, g, h, i FF) float64

func gKF(s KF) float64   { return float64(s.K)*100 + float64(s.U.F[0])*10 + float64(s.U.F[1]) }
func gKFmk(k int32) KF   { var s KF; s.K = k; s.U.F = [2]float32{1.5, 2.5}; return s }
func gKFT(s KFT) float64 { return float64(s.K)*1000 + float64(s.U.F[0])*100 + float64(s.U.F[1])*10 + float64(s.U.F[2]) }
func gMulti(a SSE8, b IntF, c Twelve, d SSE8) float64 {
	return a.D + float64(b.I)*10 + float64(c.F[1])*100 + float64(d.F[0])*1000
}
func gMultiRet(x float64) (SSE8, IntF, Twelve) {
	var a SSE8
	a.D = x
	var b IntF
	b.I = int32(x) + 1
	var c Twelve
	c.F = [3]float32{float32(x), float32(x) * 2, float32(x) * 3}
	return a, b, c
}
func gFF9(a, b, c, d, e, f, g, h, i FF) float64 {
	return float64(a.F[0] + b.F[0]*2 + c.F[0]*3 + d.F[0]*4 + e.F[0]*5 + f.F[0]*6 + g.F[0]*7 + h.F[0]*8 + i.F[0]*9 + i.F[1]*1000)
}

func check(name string, got, want any) {
	st := "OK "
	if fmt.Sprint(got) != fmt.Sprint(want) {
		st = "BAD"
	}
	fmt.Printf("%s %s got=%v want=%v\n", st, name, got, want)
}

func call(fn any, args ...any) []reflect.Value {
	in := make([]reflect.Value, len(args))
	for i, a := range args {
		in[i] = reflect.ValueOf(a)
	}
	return reflect.ValueOf(fn).Call(in)
}

func ff(a, b float32) FF { var u FF; u.F = [2]float32{a, b}; return u }

func main() {
	var tf FF
	var tk KF
	var tkt KFT
	_ = tf
	check("sizeof FF", fmt.Sprint(unsafeSizeofFF(), alignofFF()), "8 4")
	check("offset KF.U", offKFU(&tk), 4)
	check("sizeof KF", sizeofKF(), 12)
	check("sizeof KFT", sizeofKFT(&tkt), 16)
	// C ABI
	check("C ff_sum", ffSum(ff(1.5, 2)), 17)
	m := ffMake(3, 4)
	check("C ff_make", m.F, [2]float32{3, 4})
	check("C kf_sum", kfSum(KF{K: 2, U: ff(1.5, 2)}), 217)
	km := kfMake(7, 0.5, 9)
	check("C kf_make", fmt.Sprint(km.K, km.U.F), "7 [0.5 9]")
	check("C fk_sum", fkSum(FK{U: ff(1.5, 2), K: 3}), 317)
	var kt KFT
	kt.K = 4
	kt.U.F = [3]float32{1, 2, 3}
	check("C kft_sum", kftSum(kt), 4123)
	ktm := kftMake(5)
	check("C kft_make", fmt.Sprint(ktm.K, ktm.U.F), "5 [1 2 3]")
	args := []FF{ff(1, 0), ff(2, 0), ff(3, 0), ff(4, 0), ff(5, 0), ff(6, 0), ff(7, 0), ff(8, 0), ff(9, 0.5)}
	want9 := float64(1 + 4 + 9 + 16 + 25 + 36 + 49 + 64 + 81 + 500)
	check("C ff9 (stack)", ff9(args[0], args[1], args[2], args[3], args[4], args[5], args[6], args[7], args[8]), want9)
	// reflect.Call of C and Go functions
	check("reflect C kf_sum", call(kfSum, KF{K: 2, U: ff(1.5, 2)})[0].Float(), 217)
	rk := call(kfMake, int32(7), float32(0.5), float32(9))[0].Interface().(KF)
	check("reflect C kf_make", fmt.Sprint(rk.K, rk.U.F), "7 [0.5 9]")
	check("reflect C kft_sum", call(kftSum, kt)[0].Float(), 4123)
	check("reflect Go gKF", call(gKF, KF{K: 2, U: ff(1.5, 2)})[0].Float(), 217)
	g := call(gKFmk, int32(6))[0].Interface().(KF)
	check("reflect Go gKFmk", fmt.Sprint(g.K, g.U.F), "6 [1.5 2.5]")
	check("reflect Go gKFT", call(gKFT, kt)[0].Float(), 4123)
	var a, d SSE8
	a.D = 0.25
	d.F = [2]float32{3, 0}
	var b IntF
	b.I = 5
	var c Twelve
	c.F = [3]float32{0, 7, 0}
	check("reflect Go gMulti", call(gMulti, a, b, c, d)[0].Float(), gMulti(a, b, c, d))
	out := call(gMultiRet, 2.0)
	ra, rb, rc := out[0].Interface().(SSE8), out[1].Interface().(IntF), out[2].Interface().(Twelve)
	ea, eb, ec := gMultiRet(2)
	check("reflect Go gMultiRet", fmt.Sprint(ra.D, rb.I, rc.F), fmt.Sprint(ea.D, eb.I, ec.F))
	in := make([]any, 9)
	for i := range args {
		in[i] = args[i]
	}
	check("reflect Go gFF9 (stack)", call(gFF9, in...)[0].Float(), want9)
	check("reflect C ff9 (stack)", call(ff9, in...)[0].Float(), want9)
	_ = math.Pi
}
