package main

import (
	"fmt"
	"math"
	"reflect"
	"unsafe"
)

const LLGoFiles = "_wrap/x.c"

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
type U6 struct {
	D float64
	F [2]float32
}

//llgo:union
type U2 struct {
	S int16
	B [5]uint8
}

//llgo:union
type U1 struct{ B [3]uint8 }

type S4 struct {
	A float32
	U U4
	B float32
	C float32
}

//go:linkname mix C.mix
func mix(a float64, u U6, b float32, v U4, w U3, x U2, y U1, c float64) float64

//go:linkname rS4 C.rS4
func rS4(float32) S4

//go:linkname hS4 C.hS4
func hS4(S4) uint32

func goMix(a float64, u U6, b float32, v U4, w U3, x U2, y U1, c float64) float64 {
	return a + u.D + float64(b) + float64(v.F) + float64(real(w.C)) + float64(imag(w.C)) + float64(x.S) + float64(y.B[2]) + c
}

func goRet(k float32) (S4, U6, U2) {
	s := S4{A: k, B: k + 2, C: k + 3}
	s.U.F = k + 1
	return s, U6{F: [2]float32{k, k * 2}}, U2{B: [5]uint8{1, 0, 0, 0, 9}}
}

type S struct {
	D float64
	F [2]float32
}

func main() {
	u6 := U6{F: [2]float32{1, 2}}
	u4 := U4{F: 3.25}
	u3 := U3{C: complex(1.5, 2.5)}
	var u2 U2
	u2.B[0], u2.B[4] = 1, 5
	u1 := U1{B: [3]uint8{1, 2, 3}}
	args := []reflect.Value{reflect.ValueOf(1.0), reflect.ValueOf(u6), reflect.ValueOf(float32(2)), reflect.ValueOf(u4), reflect.ValueOf(u3), reflect.ValueOf(u2), reflect.ValueOf(u1), reflect.ValueOf(4.0)}
	fmt.Println("direct C", mix(1, u6, 2, u4, u3, u2, u1, 4), "direct Go", goMix(1, u6, 2, u4, u3, u2, u1, 4))
	fmt.Println("reflect C", reflect.ValueOf(mix).Call(args)[0].Float(), "reflect Go", reflect.ValueOf(goMix).Call(args)[0].Float())
	r := reflect.ValueOf(rS4).Call([]reflect.Value{reflect.ValueOf(float32(1))})[0].Interface().(S4)
	fmt.Println("reflect rS4", r.A, r.U.F, r.B, r.C, "hS4", hS4(r), reflect.ValueOf(hS4).Call([]reflect.Value{reflect.ValueOf(r)})[0].Uint())
	out := reflect.ValueOf(goRet).Call([]reflect.Value{reflect.ValueOf(float32(1))})
	s4 := out[0].Interface().(S4)
	fmt.Println("reflect goRet", s4.A, s4.U.F, s4.B, s4.C, out[1].Interface().(U6).F, out[2].Interface().(U2).S, out[2].Interface().(U2).B)
	// MakeFunc with union args/results
	mf := reflect.MakeFunc(reflect.TypeOf(goMix), func(in []reflect.Value) []reflect.Value {
		return []reflect.Value{reflect.ValueOf(goMix(in[0].Float(), in[1].Interface().(U6), float32(in[2].Float()), in[3].Interface().(U4), in[4].Interface().(U3), in[5].Interface().(U2), in[6].Interface().(U1), in[7].Float()))}
	})
	var fn func(float64, U6, float32, U4, U3, U2, U1, float64) float64
	reflect.ValueOf(&fn).Elem().Set(mf)
	fmt.Println("makefunc", fn(1, u6, 2, u4, u3, u2, u1, 4))
	mr := reflect.MakeFunc(reflect.TypeOf(goRet), func(in []reflect.Value) []reflect.Value { return reflect.ValueOf(goRet).Call(in) })
	var fr func(float32) (S4, U6, U2)
	reflect.ValueOf(&fr).Elem().Set(mr)
	a, b, c := fr(1)
	fmt.Println("makefunc ret", a.A, a.U.F, a.B, a.C, b.F, c.S, c.B)
	// reflect Field / Set on union
	v := reflect.ValueOf(&u6).Elem()
	v.Field(1).Index(0).SetFloat(0)
	v.Field(1).Index(1).SetFloat(0)
	v.Field(0).SetFloat(1.5)
	fmt.Println("reflect set", u6.F, v.Field(1).Interface(), v.NumField(), v.Type().Field(1).Offset)
	// reflect.New / Zero / Copy of union arrays
	arr := reflect.New(reflect.ArrayOf(3, reflect.TypeOf(U4{}))).Elem()
	arr.Index(2).Field(1).SetFloat(1)
	fmt.Println("reflect array", arr.Index(2).Field(0).Bool(), arr.Index(2).Interface().(U4).F, arr.Type().Size())
	// StructOf containing union
	st := reflect.StructOf([]reflect.StructField{{Name: "C", Type: reflect.TypeOf(uint8(0))}, {Name: "U", Type: reflect.TypeOf(U2{})}, {Name: "T", Type: reflect.TypeOf(uint8(0))}})
	fmt.Println("structof", st.Size(), st.Field(1).Offset, st.Field(2).Offset, st.Align())
	// old items: Value.Equal and pointer conversion
	x := U6{D: math.NaN()}
	fmt.Println("Equal NaN", x == x, reflect.ValueOf(x).Equal(reflect.ValueOf(x)), reflect.DeepEqual(x, x))
	p, q := U4{F: float32(math.Copysign(0, -1))}, U4{F: 0}
	fmt.Println("Equal -0", p == q, reflect.ValueOf(p).Equal(reflect.ValueOf(q)))
	type Big struct {
		U    U6
		Next int64
	}
	var big Big
	big.Next = 42
	ps := (*S)(unsafe.Pointer(&big.U))
	_ = ps
	pu := (*S)((*S)(nil))
	_ = pu
	fmt.Println("ptrconv-guard", big.Next, unsafe.Sizeof(S{}), unsafe.Sizeof(U6{}))
}
