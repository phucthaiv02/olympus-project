package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

const LLGoFiles = "_wrap/x.c"

func hb[T any](p *T) uint64 { b := unsafe.Slice((*uint8)(unsafe.Pointer(p)), unsafe.Sizeof(*p)); x := uint64(1469598103934665603); for _, c := range b { x ^= uint64(c); x *= 1099511628211 }; return x }
func fill[T any](p *T, s uint8) { b := unsafe.Slice((*uint8)(unsafe.Pointer(p)), unsafe.Sizeof(*p)); for i := range b { b[i] = s + uint8(i*7) } }
func mk[T any](s uint8) T { var a T; fill(&a, s); return a }
var bad int
func eq(name, what string, got, want uint64) { if got != want { bad++; fmt.Println("MISMATCH", name, what, got, want) } }

//llgo:union
type U1 struct{ B [3]uint8; C uint8 }
//go:linkname cU1 C.cU1
func cU1(U1) uint64
//go:linkname rU1 C.rU1
func rU1(uint8) U1
//go:linkname c2U1 C.c2U1
func c2U1(float64, U1, int32, U1) uint64
func gU1(a U1) uint64 { return hb(&a) }
func qU1(s uint8) U1 { return mk[U1](s) }
func g2U1(x float64, a U1, k int32, b U1) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
//llgo:union
type U2 struct{ S int16; B [5]uint8 }
//go:linkname cU2 C.cU2
func cU2(U2) uint64
//go:linkname rU2 C.rU2
func rU2(uint8) U2
//go:linkname c2U2 C.c2U2
func c2U2(float64, U2, int32, U2) uint64
func gU2(a U2) uint64 { return hb(&a) }
func qU2(s uint8) U2 { return mk[U2](s) }
func g2U2(x float64, a U2, k int32, b U2) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
//llgo:union
type U2b struct{ B [7]uint8; S int16 }
//go:linkname cU2b C.cU2b
func cU2b(U2b) uint64
//go:linkname rU2b C.rU2b
func rU2b(uint8) U2b
//go:linkname c2U2b C.c2U2b
func c2U2b(float64, U2b, int32, U2b) uint64
func gU2b(a U2b) uint64 { return hb(&a) }
func qU2b(s uint8) U2b { return mk[U2b](s) }
func g2U2b(x float64, a U2b, k int32, b U2b) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
//llgo:union
type UF4 struct{ F float32; G float32 }
//go:linkname cUF4 C.cUF4
func cUF4(UF4) uint64
//go:linkname rUF4 C.rUF4
func rUF4(uint8) UF4
//go:linkname c2UF4 C.c2UF4
func c2UF4(float64, UF4, int32, UF4) uint64
func gUF4(a UF4) uint64 { return hb(&a) }
func qUF4(s uint8) UF4 { return mk[UF4](s) }
func g2UF4(x float64, a UF4, k int32, b UF4) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
//llgo:union
type U4m struct{ F float32; I int32 }
//go:linkname cU4m C.cU4m
func cU4m(U4m) uint64
//go:linkname rU4m C.rU4m
func rU4m(uint8) U4m
//go:linkname c2U4m C.c2U4m
func c2U4m(float64, U4m, int32, U4m) uint64
func gU4m(a U4m) uint64 { return hb(&a) }
func qU4m(s uint8) U4m { return mk[U4m](s) }
func g2U4m(x float64, a U4m, k int32, b U4m) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
//llgo:union
type U8m struct{ F [2]float32; L int64 }
//go:linkname cU8m C.cU8m
func cU8m(U8m) uint64
//go:linkname rU8m C.rU8m
func rU8m(uint8) U8m
//go:linkname c2U8m C.c2U8m
func c2U8m(float64, U8m, int32, U8m) uint64
func gU8m(a U8m) uint64 { return hb(&a) }
func qU8m(s uint8) U8m { return mk[U8m](s) }
func g2U8m(x float64, a U8m, k int32, b U8m) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
//llgo:union
type U8f struct{ D float64; F [2]float32 }
//go:linkname cU8f C.cU8f
func cU8f(U8f) uint64
//go:linkname rU8f C.rU8f
func rU8f(uint8) U8f
//go:linkname c2U8f C.c2U8f
func c2U8f(float64, U8f, int32, U8f) uint64
func gU8f(a U8f) uint64 { return hb(&a) }
func qU8f(s uint8) U8f { return mk[U8f](s) }
func g2U8f(x float64, a U8f, k int32, b U8f) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
//llgo:union
type U12 struct{ F [3]float32; I int32 }
//go:linkname cU12 C.cU12
func cU12(U12) uint64
//go:linkname rU12 C.rU12
func rU12(uint8) U12
//go:linkname c2U12 C.c2U12
func c2U12(float64, U12, int32, U12) uint64
func gU12(a U12) uint64 { return hb(&a) }
func qU12(s uint8) U12 { return mk[U12](s) }
func g2U12(x float64, a U12, k int32, b U12) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
//llgo:union
type U16f struct{ D [2]float64; F [4]float32 }
//go:linkname cU16f C.cU16f
func cU16f(U16f) uint64
//go:linkname rU16f C.rU16f
func rU16f(uint8) U16f
//go:linkname c2U16f C.c2U16f
func c2U16f(float64, U16f, int32, U16f) uint64
func gU16f(a U16f) uint64 { return hb(&a) }
func qU16f(s uint8) U16f { return mk[U16f](s) }
func g2U16f(x float64, a U16f, k int32, b U16f) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
//llgo:union
type U16m struct{ D [2]float64; I int32 }
//go:linkname cU16m C.cU16m
func cU16m(U16m) uint64
//go:linkname rU16m C.rU16m
func rU16m(uint8) U16m
//go:linkname c2U16m C.c2U16m
func c2U16m(float64, U16m, int32, U16m) uint64
func gU16m(a U16m) uint64 { return hb(&a) }
func qU16m(s uint8) U16m { return mk[U16m](s) }
func g2U16m(x float64, a U16m, k int32, b U16m) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
//llgo:union
type U24 struct{ D [3]float64; I int64 }
//go:linkname cU24 C.cU24
func cU24(U24) uint64
//go:linkname rU24 C.rU24
func rU24(uint8) U24
//go:linkname c2U24 C.c2U24
func c2U24(float64, U24, int32, U24) uint64
func gU24(a U24) uint64 { return hb(&a) }
func qU24(s uint8) U24 { return mk[U24](s) }
func g2U24(x float64, a U24, k int32, b U24) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
//llgo:union
type UST struct{ S struct{ A float32; B int32 }; D float64 }
//go:linkname cUST C.cUST
func cUST(UST) uint64
//go:linkname rUST C.rUST
func rUST(uint8) UST
//go:linkname c2UST C.c2UST
func c2UST(float64, UST, int32, UST) uint64
func gUST(a UST) uint64 { return hb(&a) }
func qUST(s uint8) UST { return mk[UST](s) }
func g2UST(x float64, a UST, k int32, b UST) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
//llgo:union
type UN struct{ U UF4; I int8 }
//go:linkname cUN C.cUN
func cUN(UN) uint64
//go:linkname rUN C.rUN
func rUN(uint8) UN
//go:linkname c2UN C.c2UN
func c2UN(float64, UN, int32, UN) uint64
func gUN(a UN) uint64 { return hb(&a) }
func qUN(s uint8) UN { return mk[UN](s) }
func g2UN(x float64, a UN, k int32, b UN) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
//llgo:union
type UC struct{ C [2]float32; D float64 }
//go:linkname cUC C.cUC
func cUC(UC) uint64
//go:linkname rUC C.rUC
func rUC(uint8) UC
//go:linkname c2UC C.c2UC
func c2UC(float64, UC, int32, UC) uint64
func gUC(a UC) uint64 { return hb(&a) }
func qUC(s uint8) UC { return mk[UC](s) }
func g2UC(x float64, a UC, k int32, b UC) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
type S1 struct{ C int8; U U1; D int8 }
//go:linkname cS1 C.cS1
func cS1(S1) uint64
//go:linkname rS1 C.rS1
func rS1(uint8) S1
//go:linkname c2S1 C.c2S1
func c2S1(float64, S1, int32, S1) uint64
func gS1(a S1) uint64 { return hb(&a) }
func qS1(s uint8) S1 { return mk[S1](s) }
func g2S1(x float64, a S1, k int32, b S1) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
type S2 struct{ C int16; U U2 }
//go:linkname cS2 C.cS2
func cS2(S2) uint64
//go:linkname rS2 C.rS2
func rS2(uint8) S2
//go:linkname c2S2 C.c2S2
func c2S2(float64, S2, int32, S2) uint64
func gS2(a S2) uint64 { return hb(&a) }
func qS2(s uint8) S2 { return mk[S2](s) }
func g2S2(x float64, a S2, k int32, b S2) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
type S4 struct{ A float32; U UF4; B, C float32 }
//go:linkname cS4 C.cS4
func cS4(S4) uint64
//go:linkname rS4 C.rS4
func rS4(uint8) S4
//go:linkname c2S4 C.c2S4
func c2S4(float64, S4, int32, S4) uint64
func gS4(a S4) uint64 { return hb(&a) }
func qS4(s uint8) S4 { return mk[S4](s) }
func g2S4(x float64, a S4, k int32, b S4) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
type S4d struct{ A int32; U UF4; D float64 }
//go:linkname cS4d C.cS4d
func cS4d(S4d) uint64
//go:linkname rS4d C.rS4d
func rS4d(uint8) S4d
//go:linkname c2S4d C.c2S4d
func c2S4d(float64, S4d, int32, S4d) uint64
func gS4d(a S4d) uint64 { return hb(&a) }
func qS4d(s uint8) S4d { return mk[S4d](s) }
func g2S4d(x float64, a S4d, k int32, b S4d) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
type S12 struct{ A [3]float32; U UF4 }
//go:linkname cS12 C.cS12
func cS12(S12) uint64
//go:linkname rS12 C.rS12
func rS12(uint8) S12
//go:linkname c2S12 C.c2S12
func c2S12(float64, S12, int32, S12) uint64
func gS12(a S12) uint64 { return hb(&a) }
func qS12(s uint8) S12 { return mk[S12](s) }
func g2S12(x float64, a S12, k int32, b S12) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
type S12m struct{ A [3]float32; U U4m }
//go:linkname cS12m C.cS12m
func cS12m(S12m) uint64
//go:linkname rS12m C.rS12m
func rS12m(uint8) S12m
//go:linkname c2S12m C.c2S12m
func c2S12m(float64, S12m, int32, S12m) uint64
func gS12m(a S12m) uint64 { return hb(&a) }
func qS12m(s uint8) S12m { return mk[S12m](s) }
func g2S12m(x float64, a S12m, k int32, b S12m) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
type S8u struct{ A, B float32; U U8f }
//go:linkname cS8u C.cS8u
func cS8u(S8u) uint64
//go:linkname rS8u C.rS8u
func rS8u(uint8) S8u
//go:linkname c2S8u C.c2S8u
func c2S8u(float64, S8u, int32, S8u) uint64
func gS8u(a S8u) uint64 { return hb(&a) }
func qS8u(s uint8) S8u { return mk[S8u](s) }
func g2S8u(x float64, a S8u, k int32, b S8u) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
type S24 struct{ U U16f; F float32; I int32 }
//go:linkname cS24 C.cS24
func cS24(S24) uint64
//go:linkname rS24 C.rS24
func rS24(uint8) S24
//go:linkname c2S24 C.c2S24
func c2S24(float64, S24, int32, S24) uint64
func gS24(a S24) uint64 { return hb(&a) }
func qS24(s uint8) S24 { return mk[S24](s) }
func g2S24(x float64, a S24, k int32, b S24) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
type SA struct{ U [2]UF4; V [1]U2; W int16 }
//go:linkname cSA C.cSA
func cSA(SA) uint64
//go:linkname rSA C.rSA
func rSA(uint8) SA
//go:linkname c2SA C.c2SA
func c2SA(float64, SA, int32, SA) uint64
func gSA(a SA) uint64 { return hb(&a) }
func qSA(s uint8) SA { return mk[SA](s) }
func g2SA(x float64, a SA, k int32, b SA) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
type A2 = [2]UF4
func gA2(a A2) uint64 { return hb(&a) }
func qA2(s uint8) A2 { return mk[A2](s) }
func g2A2(x float64, a A2, k int32, b A2) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
type A3 = [3]U2
func gA3(a A3) uint64 { return hb(&a) }
func qA3(s uint8) A3 { return mk[A3](s) }
func g2A3(x float64, a A3, k int32, b A3) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
type A1 = [1]U16m
func gA1(a A1) uint64 { return hb(&a) }
func qA1(s uint8) A1 { return mk[A1](s) }
func g2A1(x float64, a A1, k int32, b A1) uint64 { return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }
func V(x any) reflect.Value { return reflect.ValueOf(x) }
func main() {
	{ a, b := mk[U1](3), mk[U1](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("U1", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("U1", "go direct", gU1(a), w); eq("U1", "go reflect", V(gU1).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U1", "go2 direct", g2U1(1.5, a, 7, b), w2); eq("U1", "go2 reflect", V(g2U1).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qU1(3); eq("U1", "go ret direct", hb(&r), w); rr := V(qU1).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U1); eq("U1", "go ret reflect", hb(&rr), w)
		eq("U1", "C direct", cU1(a), w); eq("U1", "C reflect", V(cU1).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U1", "C2 direct", c2U1(1.5, a, 7, b), w2); eq("U1", "C2 reflect", V(c2U1).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rU1(3); eq("U1", "C ret direct", hb(&cr), w); crr := V(rU1).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U1); eq("U1", "C ret reflect", hb(&crr), w)
		var mf func(float64, U1, int32, U1) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(U1), in[3].Interface().(U1); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("U1", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) U1; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[U1](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("U1", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U1); eq("U1", "reflect call of makefunc ret", hb(&mrr), w)
		eq("U1", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[U2](3), mk[U2](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("U2", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("U2", "go direct", gU2(a), w); eq("U2", "go reflect", V(gU2).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U2", "go2 direct", g2U2(1.5, a, 7, b), w2); eq("U2", "go2 reflect", V(g2U2).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qU2(3); eq("U2", "go ret direct", hb(&r), w); rr := V(qU2).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U2); eq("U2", "go ret reflect", hb(&rr), w)
		eq("U2", "C direct", cU2(a), w); eq("U2", "C reflect", V(cU2).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U2", "C2 direct", c2U2(1.5, a, 7, b), w2); eq("U2", "C2 reflect", V(c2U2).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rU2(3); eq("U2", "C ret direct", hb(&cr), w); crr := V(rU2).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U2); eq("U2", "C ret reflect", hb(&crr), w)
		var mf func(float64, U2, int32, U2) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(U2), in[3].Interface().(U2); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("U2", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) U2; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[U2](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("U2", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U2); eq("U2", "reflect call of makefunc ret", hb(&mrr), w)
		eq("U2", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[U2b](3), mk[U2b](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("U2b", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("U2b", "go direct", gU2b(a), w); eq("U2b", "go reflect", V(gU2b).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U2b", "go2 direct", g2U2b(1.5, a, 7, b), w2); eq("U2b", "go2 reflect", V(g2U2b).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qU2b(3); eq("U2b", "go ret direct", hb(&r), w); rr := V(qU2b).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U2b); eq("U2b", "go ret reflect", hb(&rr), w)
		eq("U2b", "C direct", cU2b(a), w); eq("U2b", "C reflect", V(cU2b).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U2b", "C2 direct", c2U2b(1.5, a, 7, b), w2); eq("U2b", "C2 reflect", V(c2U2b).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rU2b(3); eq("U2b", "C ret direct", hb(&cr), w); crr := V(rU2b).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U2b); eq("U2b", "C ret reflect", hb(&crr), w)
		var mf func(float64, U2b, int32, U2b) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(U2b), in[3].Interface().(U2b); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("U2b", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) U2b; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[U2b](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("U2b", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U2b); eq("U2b", "reflect call of makefunc ret", hb(&mrr), w)
		eq("U2b", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[UF4](3), mk[UF4](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("UF4", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("UF4", "go direct", gUF4(a), w); eq("UF4", "go reflect", V(gUF4).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("UF4", "go2 direct", g2UF4(1.5, a, 7, b), w2); eq("UF4", "go2 reflect", V(g2UF4).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qUF4(3); eq("UF4", "go ret direct", hb(&r), w); rr := V(qUF4).Call([]reflect.Value{V(uint8(3))})[0].Interface().(UF4); eq("UF4", "go ret reflect", hb(&rr), w)
		eq("UF4", "C direct", cUF4(a), w); eq("UF4", "C reflect", V(cUF4).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("UF4", "C2 direct", c2UF4(1.5, a, 7, b), w2); eq("UF4", "C2 reflect", V(c2UF4).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rUF4(3); eq("UF4", "C ret direct", hb(&cr), w); crr := V(rUF4).Call([]reflect.Value{V(uint8(3))})[0].Interface().(UF4); eq("UF4", "C ret reflect", hb(&crr), w)
		var mf func(float64, UF4, int32, UF4) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(UF4), in[3].Interface().(UF4); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("UF4", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) UF4; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[UF4](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("UF4", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(UF4); eq("UF4", "reflect call of makefunc ret", hb(&mrr), w)
		eq("UF4", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[U4m](3), mk[U4m](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("U4m", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("U4m", "go direct", gU4m(a), w); eq("U4m", "go reflect", V(gU4m).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U4m", "go2 direct", g2U4m(1.5, a, 7, b), w2); eq("U4m", "go2 reflect", V(g2U4m).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qU4m(3); eq("U4m", "go ret direct", hb(&r), w); rr := V(qU4m).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U4m); eq("U4m", "go ret reflect", hb(&rr), w)
		eq("U4m", "C direct", cU4m(a), w); eq("U4m", "C reflect", V(cU4m).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U4m", "C2 direct", c2U4m(1.5, a, 7, b), w2); eq("U4m", "C2 reflect", V(c2U4m).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rU4m(3); eq("U4m", "C ret direct", hb(&cr), w); crr := V(rU4m).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U4m); eq("U4m", "C ret reflect", hb(&crr), w)
		var mf func(float64, U4m, int32, U4m) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(U4m), in[3].Interface().(U4m); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("U4m", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) U4m; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[U4m](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("U4m", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U4m); eq("U4m", "reflect call of makefunc ret", hb(&mrr), w)
		eq("U4m", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[U8m](3), mk[U8m](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("U8m", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("U8m", "go direct", gU8m(a), w); eq("U8m", "go reflect", V(gU8m).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U8m", "go2 direct", g2U8m(1.5, a, 7, b), w2); eq("U8m", "go2 reflect", V(g2U8m).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qU8m(3); eq("U8m", "go ret direct", hb(&r), w); rr := V(qU8m).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U8m); eq("U8m", "go ret reflect", hb(&rr), w)
		eq("U8m", "C direct", cU8m(a), w); eq("U8m", "C reflect", V(cU8m).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U8m", "C2 direct", c2U8m(1.5, a, 7, b), w2); eq("U8m", "C2 reflect", V(c2U8m).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rU8m(3); eq("U8m", "C ret direct", hb(&cr), w); crr := V(rU8m).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U8m); eq("U8m", "C ret reflect", hb(&crr), w)
		var mf func(float64, U8m, int32, U8m) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(U8m), in[3].Interface().(U8m); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("U8m", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) U8m; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[U8m](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("U8m", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U8m); eq("U8m", "reflect call of makefunc ret", hb(&mrr), w)
		eq("U8m", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[U8f](3), mk[U8f](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("U8f", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("U8f", "go direct", gU8f(a), w); eq("U8f", "go reflect", V(gU8f).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U8f", "go2 direct", g2U8f(1.5, a, 7, b), w2); eq("U8f", "go2 reflect", V(g2U8f).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qU8f(3); eq("U8f", "go ret direct", hb(&r), w); rr := V(qU8f).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U8f); eq("U8f", "go ret reflect", hb(&rr), w)
		eq("U8f", "C direct", cU8f(a), w); eq("U8f", "C reflect", V(cU8f).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U8f", "C2 direct", c2U8f(1.5, a, 7, b), w2); eq("U8f", "C2 reflect", V(c2U8f).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rU8f(3); eq("U8f", "C ret direct", hb(&cr), w); crr := V(rU8f).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U8f); eq("U8f", "C ret reflect", hb(&crr), w)
		var mf func(float64, U8f, int32, U8f) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(U8f), in[3].Interface().(U8f); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("U8f", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) U8f; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[U8f](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("U8f", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U8f); eq("U8f", "reflect call of makefunc ret", hb(&mrr), w)
		eq("U8f", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[U12](3), mk[U12](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("U12", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("U12", "go direct", gU12(a), w); eq("U12", "go reflect", V(gU12).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U12", "go2 direct", g2U12(1.5, a, 7, b), w2); eq("U12", "go2 reflect", V(g2U12).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qU12(3); eq("U12", "go ret direct", hb(&r), w); rr := V(qU12).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U12); eq("U12", "go ret reflect", hb(&rr), w)
		eq("U12", "C direct", cU12(a), w); eq("U12", "C reflect", V(cU12).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U12", "C2 direct", c2U12(1.5, a, 7, b), w2); eq("U12", "C2 reflect", V(c2U12).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rU12(3); eq("U12", "C ret direct", hb(&cr), w); crr := V(rU12).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U12); eq("U12", "C ret reflect", hb(&crr), w)
		var mf func(float64, U12, int32, U12) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(U12), in[3].Interface().(U12); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("U12", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) U12; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[U12](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("U12", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U12); eq("U12", "reflect call of makefunc ret", hb(&mrr), w)
		eq("U12", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[U16f](3), mk[U16f](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("U16f", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("U16f", "go direct", gU16f(a), w); eq("U16f", "go reflect", V(gU16f).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U16f", "go2 direct", g2U16f(1.5, a, 7, b), w2); eq("U16f", "go2 reflect", V(g2U16f).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qU16f(3); eq("U16f", "go ret direct", hb(&r), w); rr := V(qU16f).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U16f); eq("U16f", "go ret reflect", hb(&rr), w)
		eq("U16f", "C direct", cU16f(a), w); eq("U16f", "C reflect", V(cU16f).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U16f", "C2 direct", c2U16f(1.5, a, 7, b), w2); eq("U16f", "C2 reflect", V(c2U16f).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rU16f(3); eq("U16f", "C ret direct", hb(&cr), w); crr := V(rU16f).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U16f); eq("U16f", "C ret reflect", hb(&crr), w)
		var mf func(float64, U16f, int32, U16f) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(U16f), in[3].Interface().(U16f); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("U16f", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) U16f; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[U16f](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("U16f", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U16f); eq("U16f", "reflect call of makefunc ret", hb(&mrr), w)
		eq("U16f", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[U16m](3), mk[U16m](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("U16m", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("U16m", "go direct", gU16m(a), w); eq("U16m", "go reflect", V(gU16m).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U16m", "go2 direct", g2U16m(1.5, a, 7, b), w2); eq("U16m", "go2 reflect", V(g2U16m).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qU16m(3); eq("U16m", "go ret direct", hb(&r), w); rr := V(qU16m).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U16m); eq("U16m", "go ret reflect", hb(&rr), w)
		eq("U16m", "C direct", cU16m(a), w); eq("U16m", "C reflect", V(cU16m).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U16m", "C2 direct", c2U16m(1.5, a, 7, b), w2); eq("U16m", "C2 reflect", V(c2U16m).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rU16m(3); eq("U16m", "C ret direct", hb(&cr), w); crr := V(rU16m).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U16m); eq("U16m", "C ret reflect", hb(&crr), w)
		var mf func(float64, U16m, int32, U16m) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(U16m), in[3].Interface().(U16m); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("U16m", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) U16m; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[U16m](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("U16m", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U16m); eq("U16m", "reflect call of makefunc ret", hb(&mrr), w)
		eq("U16m", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[U24](3), mk[U24](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("U24", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("U24", "go direct", gU24(a), w); eq("U24", "go reflect", V(gU24).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U24", "go2 direct", g2U24(1.5, a, 7, b), w2); eq("U24", "go2 reflect", V(g2U24).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qU24(3); eq("U24", "go ret direct", hb(&r), w); rr := V(qU24).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U24); eq("U24", "go ret reflect", hb(&rr), w)
		eq("U24", "C direct", cU24(a), w); eq("U24", "C reflect", V(cU24).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("U24", "C2 direct", c2U24(1.5, a, 7, b), w2); eq("U24", "C2 reflect", V(c2U24).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rU24(3); eq("U24", "C ret direct", hb(&cr), w); crr := V(rU24).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U24); eq("U24", "C ret reflect", hb(&crr), w)
		var mf func(float64, U24, int32, U24) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(U24), in[3].Interface().(U24); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("U24", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) U24; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[U24](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("U24", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(U24); eq("U24", "reflect call of makefunc ret", hb(&mrr), w)
		eq("U24", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[UST](3), mk[UST](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("UST", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("UST", "go direct", gUST(a), w); eq("UST", "go reflect", V(gUST).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("UST", "go2 direct", g2UST(1.5, a, 7, b), w2); eq("UST", "go2 reflect", V(g2UST).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qUST(3); eq("UST", "go ret direct", hb(&r), w); rr := V(qUST).Call([]reflect.Value{V(uint8(3))})[0].Interface().(UST); eq("UST", "go ret reflect", hb(&rr), w)
		eq("UST", "C direct", cUST(a), w); eq("UST", "C reflect", V(cUST).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("UST", "C2 direct", c2UST(1.5, a, 7, b), w2); eq("UST", "C2 reflect", V(c2UST).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rUST(3); eq("UST", "C ret direct", hb(&cr), w); crr := V(rUST).Call([]reflect.Value{V(uint8(3))})[0].Interface().(UST); eq("UST", "C ret reflect", hb(&crr), w)
		var mf func(float64, UST, int32, UST) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(UST), in[3].Interface().(UST); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("UST", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) UST; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[UST](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("UST", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(UST); eq("UST", "reflect call of makefunc ret", hb(&mrr), w)
		eq("UST", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[UN](3), mk[UN](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("UN", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("UN", "go direct", gUN(a), w); eq("UN", "go reflect", V(gUN).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("UN", "go2 direct", g2UN(1.5, a, 7, b), w2); eq("UN", "go2 reflect", V(g2UN).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qUN(3); eq("UN", "go ret direct", hb(&r), w); rr := V(qUN).Call([]reflect.Value{V(uint8(3))})[0].Interface().(UN); eq("UN", "go ret reflect", hb(&rr), w)
		eq("UN", "C direct", cUN(a), w); eq("UN", "C reflect", V(cUN).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("UN", "C2 direct", c2UN(1.5, a, 7, b), w2); eq("UN", "C2 reflect", V(c2UN).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rUN(3); eq("UN", "C ret direct", hb(&cr), w); crr := V(rUN).Call([]reflect.Value{V(uint8(3))})[0].Interface().(UN); eq("UN", "C ret reflect", hb(&crr), w)
		var mf func(float64, UN, int32, UN) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(UN), in[3].Interface().(UN); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("UN", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) UN; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[UN](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("UN", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(UN); eq("UN", "reflect call of makefunc ret", hb(&mrr), w)
		eq("UN", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[UC](3), mk[UC](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("UC", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("UC", "go direct", gUC(a), w); eq("UC", "go reflect", V(gUC).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("UC", "go2 direct", g2UC(1.5, a, 7, b), w2); eq("UC", "go2 reflect", V(g2UC).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qUC(3); eq("UC", "go ret direct", hb(&r), w); rr := V(qUC).Call([]reflect.Value{V(uint8(3))})[0].Interface().(UC); eq("UC", "go ret reflect", hb(&rr), w)
		eq("UC", "C direct", cUC(a), w); eq("UC", "C reflect", V(cUC).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("UC", "C2 direct", c2UC(1.5, a, 7, b), w2); eq("UC", "C2 reflect", V(c2UC).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rUC(3); eq("UC", "C ret direct", hb(&cr), w); crr := V(rUC).Call([]reflect.Value{V(uint8(3))})[0].Interface().(UC); eq("UC", "C ret reflect", hb(&crr), w)
		var mf func(float64, UC, int32, UC) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(UC), in[3].Interface().(UC); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("UC", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) UC; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[UC](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("UC", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(UC); eq("UC", "reflect call of makefunc ret", hb(&mrr), w)
		eq("UC", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[S1](3), mk[S1](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("S1", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("S1", "go direct", gS1(a), w); eq("S1", "go reflect", V(gS1).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("S1", "go2 direct", g2S1(1.5, a, 7, b), w2); eq("S1", "go2 reflect", V(g2S1).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qS1(3); eq("S1", "go ret direct", hb(&r), w); rr := V(qS1).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S1); eq("S1", "go ret reflect", hb(&rr), w)
		eq("S1", "C direct", cS1(a), w); eq("S1", "C reflect", V(cS1).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("S1", "C2 direct", c2S1(1.5, a, 7, b), w2); eq("S1", "C2 reflect", V(c2S1).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rS1(3); eq("S1", "C ret direct", hb(&cr), w); crr := V(rS1).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S1); eq("S1", "C ret reflect", hb(&crr), w)
		var mf func(float64, S1, int32, S1) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(S1), in[3].Interface().(S1); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("S1", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) S1; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[S1](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("S1", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S1); eq("S1", "reflect call of makefunc ret", hb(&mrr), w)
		eq("S1", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[S2](3), mk[S2](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("S2", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("S2", "go direct", gS2(a), w); eq("S2", "go reflect", V(gS2).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("S2", "go2 direct", g2S2(1.5, a, 7, b), w2); eq("S2", "go2 reflect", V(g2S2).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qS2(3); eq("S2", "go ret direct", hb(&r), w); rr := V(qS2).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S2); eq("S2", "go ret reflect", hb(&rr), w)
		eq("S2", "C direct", cS2(a), w); eq("S2", "C reflect", V(cS2).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("S2", "C2 direct", c2S2(1.5, a, 7, b), w2); eq("S2", "C2 reflect", V(c2S2).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rS2(3); eq("S2", "C ret direct", hb(&cr), w); crr := V(rS2).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S2); eq("S2", "C ret reflect", hb(&crr), w)
		var mf func(float64, S2, int32, S2) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(S2), in[3].Interface().(S2); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("S2", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) S2; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[S2](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("S2", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S2); eq("S2", "reflect call of makefunc ret", hb(&mrr), w)
		eq("S2", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[S4](3), mk[S4](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("S4", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("S4", "go direct", gS4(a), w); eq("S4", "go reflect", V(gS4).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("S4", "go2 direct", g2S4(1.5, a, 7, b), w2); eq("S4", "go2 reflect", V(g2S4).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qS4(3); eq("S4", "go ret direct", hb(&r), w); rr := V(qS4).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S4); eq("S4", "go ret reflect", hb(&rr), w)
		eq("S4", "C direct", cS4(a), w); eq("S4", "C reflect", V(cS4).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("S4", "C2 direct", c2S4(1.5, a, 7, b), w2); eq("S4", "C2 reflect", V(c2S4).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rS4(3); eq("S4", "C ret direct", hb(&cr), w); crr := V(rS4).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S4); eq("S4", "C ret reflect", hb(&crr), w)
		var mf func(float64, S4, int32, S4) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(S4), in[3].Interface().(S4); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("S4", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) S4; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[S4](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("S4", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S4); eq("S4", "reflect call of makefunc ret", hb(&mrr), w)
		eq("S4", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[S4d](3), mk[S4d](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("S4d", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("S4d", "go direct", gS4d(a), w); eq("S4d", "go reflect", V(gS4d).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("S4d", "go2 direct", g2S4d(1.5, a, 7, b), w2); eq("S4d", "go2 reflect", V(g2S4d).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qS4d(3); eq("S4d", "go ret direct", hb(&r), w); rr := V(qS4d).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S4d); eq("S4d", "go ret reflect", hb(&rr), w)
		eq("S4d", "C direct", cS4d(a), w); eq("S4d", "C reflect", V(cS4d).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("S4d", "C2 direct", c2S4d(1.5, a, 7, b), w2); eq("S4d", "C2 reflect", V(c2S4d).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rS4d(3); eq("S4d", "C ret direct", hb(&cr), w); crr := V(rS4d).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S4d); eq("S4d", "C ret reflect", hb(&crr), w)
		var mf func(float64, S4d, int32, S4d) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(S4d), in[3].Interface().(S4d); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("S4d", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) S4d; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[S4d](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("S4d", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S4d); eq("S4d", "reflect call of makefunc ret", hb(&mrr), w)
		eq("S4d", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[S12](3), mk[S12](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("S12", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("S12", "go direct", gS12(a), w); eq("S12", "go reflect", V(gS12).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("S12", "go2 direct", g2S12(1.5, a, 7, b), w2); eq("S12", "go2 reflect", V(g2S12).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qS12(3); eq("S12", "go ret direct", hb(&r), w); rr := V(qS12).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S12); eq("S12", "go ret reflect", hb(&rr), w)
		eq("S12", "C direct", cS12(a), w); eq("S12", "C reflect", V(cS12).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("S12", "C2 direct", c2S12(1.5, a, 7, b), w2); eq("S12", "C2 reflect", V(c2S12).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rS12(3); eq("S12", "C ret direct", hb(&cr), w); crr := V(rS12).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S12); eq("S12", "C ret reflect", hb(&crr), w)
		var mf func(float64, S12, int32, S12) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(S12), in[3].Interface().(S12); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("S12", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) S12; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[S12](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("S12", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S12); eq("S12", "reflect call of makefunc ret", hb(&mrr), w)
		eq("S12", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[S12m](3), mk[S12m](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("S12m", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("S12m", "go direct", gS12m(a), w); eq("S12m", "go reflect", V(gS12m).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("S12m", "go2 direct", g2S12m(1.5, a, 7, b), w2); eq("S12m", "go2 reflect", V(g2S12m).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qS12m(3); eq("S12m", "go ret direct", hb(&r), w); rr := V(qS12m).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S12m); eq("S12m", "go ret reflect", hb(&rr), w)
		eq("S12m", "C direct", cS12m(a), w); eq("S12m", "C reflect", V(cS12m).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("S12m", "C2 direct", c2S12m(1.5, a, 7, b), w2); eq("S12m", "C2 reflect", V(c2S12m).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rS12m(3); eq("S12m", "C ret direct", hb(&cr), w); crr := V(rS12m).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S12m); eq("S12m", "C ret reflect", hb(&crr), w)
		var mf func(float64, S12m, int32, S12m) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(S12m), in[3].Interface().(S12m); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("S12m", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) S12m; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[S12m](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("S12m", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S12m); eq("S12m", "reflect call of makefunc ret", hb(&mrr), w)
		eq("S12m", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[S8u](3), mk[S8u](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("S8u", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("S8u", "go direct", gS8u(a), w); eq("S8u", "go reflect", V(gS8u).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("S8u", "go2 direct", g2S8u(1.5, a, 7, b), w2); eq("S8u", "go2 reflect", V(g2S8u).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qS8u(3); eq("S8u", "go ret direct", hb(&r), w); rr := V(qS8u).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S8u); eq("S8u", "go ret reflect", hb(&rr), w)
		eq("S8u", "C direct", cS8u(a), w); eq("S8u", "C reflect", V(cS8u).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("S8u", "C2 direct", c2S8u(1.5, a, 7, b), w2); eq("S8u", "C2 reflect", V(c2S8u).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rS8u(3); eq("S8u", "C ret direct", hb(&cr), w); crr := V(rS8u).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S8u); eq("S8u", "C ret reflect", hb(&crr), w)
		var mf func(float64, S8u, int32, S8u) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(S8u), in[3].Interface().(S8u); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("S8u", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) S8u; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[S8u](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("S8u", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S8u); eq("S8u", "reflect call of makefunc ret", hb(&mrr), w)
		eq("S8u", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[S24](3), mk[S24](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("S24", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("S24", "go direct", gS24(a), w); eq("S24", "go reflect", V(gS24).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("S24", "go2 direct", g2S24(1.5, a, 7, b), w2); eq("S24", "go2 reflect", V(g2S24).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qS24(3); eq("S24", "go ret direct", hb(&r), w); rr := V(qS24).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S24); eq("S24", "go ret reflect", hb(&rr), w)
		eq("S24", "C direct", cS24(a), w); eq("S24", "C reflect", V(cS24).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("S24", "C2 direct", c2S24(1.5, a, 7, b), w2); eq("S24", "C2 reflect", V(c2S24).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rS24(3); eq("S24", "C ret direct", hb(&cr), w); crr := V(rS24).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S24); eq("S24", "C ret reflect", hb(&crr), w)
		var mf func(float64, S24, int32, S24) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(S24), in[3].Interface().(S24); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("S24", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) S24; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[S24](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("S24", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(S24); eq("S24", "reflect call of makefunc ret", hb(&mrr), w)
		eq("S24", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[SA](3), mk[SA](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("SA", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("SA", "go direct", gSA(a), w); eq("SA", "go reflect", V(gSA).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("SA", "go2 direct", g2SA(1.5, a, 7, b), w2); eq("SA", "go2 reflect", V(g2SA).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qSA(3); eq("SA", "go ret direct", hb(&r), w); rr := V(qSA).Call([]reflect.Value{V(uint8(3))})[0].Interface().(SA); eq("SA", "go ret reflect", hb(&rr), w)
		eq("SA", "C direct", cSA(a), w); eq("SA", "C reflect", V(cSA).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("SA", "C2 direct", c2SA(1.5, a, 7, b), w2); eq("SA", "C2 reflect", V(c2SA).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		cr := rSA(3); eq("SA", "C ret direct", hb(&cr), w); crr := V(rSA).Call([]reflect.Value{V(uint8(3))})[0].Interface().(SA); eq("SA", "C ret reflect", hb(&crr), w)
		var mf func(float64, SA, int32, SA) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(SA), in[3].Interface().(SA); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("SA", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) SA; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[SA](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("SA", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(SA); eq("SA", "reflect call of makefunc ret", hb(&mrr), w)
		eq("SA", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[A2](3), mk[A2](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("A2", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("A2", "go direct", gA2(a), w); eq("A2", "go reflect", V(gA2).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("A2", "go2 direct", g2A2(1.5, a, 7, b), w2); eq("A2", "go2 reflect", V(g2A2).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qA2(3); eq("A2", "go ret direct", hb(&r), w); rr := V(qA2).Call([]reflect.Value{V(uint8(3))})[0].Interface().(A2); eq("A2", "go ret reflect", hb(&rr), w)
		var mf func(float64, A2, int32, A2) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(A2), in[3].Interface().(A2); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("A2", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) A2; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[A2](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("A2", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(A2); eq("A2", "reflect call of makefunc ret", hb(&mrr), w)
		eq("A2", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[A3](3), mk[A3](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("A3", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("A3", "go direct", gA3(a), w); eq("A3", "go reflect", V(gA3).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("A3", "go2 direct", g2A3(1.5, a, 7, b), w2); eq("A3", "go2 reflect", V(g2A3).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qA3(3); eq("A3", "go ret direct", hb(&r), w); rr := V(qA3).Call([]reflect.Value{V(uint8(3))})[0].Interface().(A3); eq("A3", "go ret reflect", hb(&rr), w)
		var mf func(float64, A3, int32, A3) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(A3), in[3].Interface().(A3); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("A3", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) A3; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[A3](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("A3", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(A3); eq("A3", "reflect call of makefunc ret", hb(&mrr), w)
		eq("A3", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	{ a, b := mk[A1](3), mk[A1](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7
		fmt.Println("A1", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)
		eq("A1", "go direct", gA1(a), w); eq("A1", "go reflect", V(gA1).Call([]reflect.Value{V(a)})[0].Uint(), w)
		eq("A1", "go2 direct", g2A1(1.5, a, 7, b), w2); eq("A1", "go2 reflect", V(g2A1).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
		r := qA1(3); eq("A1", "go ret direct", hb(&r), w); rr := V(qA1).Call([]reflect.Value{V(uint8(3))})[0].Interface().(A1); eq("A1", "go ret reflect", hb(&rr), w)
		var mf func(float64, A1, int32, A1) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value { x, y := in[1].Interface().(A1), in[3].Interface().(A1); return []reflect.Value{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))} }))
		eq("A1", "makefunc args", mf(1.5, a, 7, b), w2)
		var mr func(uint8) A1; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value { return []reflect.Value{V(mk[A1](uint8(in[0].Uint())))} }))
		mrv := mr(3); eq("A1", "makefunc ret", hb(&mrv), w)
		mrr := V(mr).Call([]reflect.Value{V(uint8(3))})[0].Interface().(A1); eq("A1", "reflect call of makefunc ret", hb(&mrr), w)
		eq("A1", "reflect call of makefunc args", V(mf).Call([]reflect.Value{V(1.5), V(a), V(int32(7)), V(b)})[0].Uint(), w2)
	}
	fmt.Println("bad", bad)
}
