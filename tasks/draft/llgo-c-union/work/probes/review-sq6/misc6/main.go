package main

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"sync/atomic"
	"unsafe"
)

const LLGoFiles = "_wrap/x.c"

//llgo:union
type U12 struct {
	F [3]float32
	I int32
}

//llgo:union
type U16m struct {
	D [2]float64
	I int32
}

//llgo:union
type U24 struct {
	D [3]float64
	I int64
}

//llgo:union
type U8 struct {
	D float64
	L int64
	B [8]uint8
}

type S12 struct {
	F [3]float32
	I int32
}

type W struct {
	K int8
	U U8
}

//llgo:type C
type cbT func(U12, U16m, U24) uint64

//llgo:type C
type cbrT func(U12) U16m

//go:linkname apply C.apply
func apply(f cbT, k int32) uint64

//go:linkname applyR C.applyR
func applyR(f cbrT) float64

func cb(a U12, b U16m, c U24) uint64 {
	ai := uint32(a.I)
	return uint64(ai)*1000003 + uint64(a.F[1]*100) + uint64(a.F[2]*10) + uint64(b.D[0]*100) + uint64(b.D[1]*10) + uint64(c.D[0]+c.D[1]*10+c.D[2]*100)
}
func cbr(a U12) U16m { var r U16m; r.D[0] = float64(a.F[0] + a.F[1]); r.D[1] = float64(a.F[2]); return r }

func V(x any) reflect.Value { return reflect.ValueOf(x) }

func main() {
	// C callbacks
	fmt.Println("apply", apply(cb, 5), "applyR", applyR(cbr))
	fmt.Println("apply via reflect", V(apply).Call([]reflect.Value{V(cbT(cb)), V(int32(5))})[0].Uint(),
		"applyR via reflect", V(applyR).Call([]reflect.Value{V(cbrT(cbr))})[0].Float())

	// == vs reflect Equal / Interface ==
	nan := U8{D: math.NaN()}
	nz, pz := U8{D: math.Copysign(0, -1)}, U8{D: 0}
	fmt.Println("== NaN", nan == nan, "Value.Equal NaN", V(nan).Equal(V(nan)), "iface ==", any(nan) == any(nan))
	fmt.Println("== -0/+0", nz == pz, "Value.Equal -0/+0", V(nz).Equal(V(pz)), "iface ==", any(nz) == any(pz))
	wn := W{U: nan}
	fmt.Println("W == NaN", wn == wn, "Value.Equal W NaN", V(wn).Equal(V(wn)))
	fmt.Println("Comparable", V(nan).Comparable(), reflect.TypeOf(nan).Comparable())

	// reflect map ops
	m := map[U8]int{}
	mv := V(m)
	mv.SetMapIndex(V(nan), V(1))
	mv.SetMapIndex(V(nan), V(2))
	mv.SetMapIndex(V(nz), V(3))
	mv.SetMapIndex(V(pz), V(4))
	fmt.Println("reflect map len", mv.Len(), "native len", len(m), "MapIndex NaN", mv.MapIndex(V(nan)), "m[nan]", m[nan], "m[-0]", m[nz], "m[+0]", m[pz])
	mo := reflect.MakeMap(reflect.MapOf(reflect.TypeOf(U8{}), reflect.TypeOf(0)))
	mo.SetMapIndex(V(nan), V(7))
	mo.SetMapIndex(V(nan), V(8))
	fmt.Println("MapOf len", mo.Len(), "idx", mo.MapIndex(V(nan)))

	// Convert / ConvertibleTo union <-> identical plain struct
	u := U12{F: [3]float32{1.5, 2.5, 3.5}}
	tS, tU := reflect.TypeOf(S12{}), reflect.TypeOf(U12{})
	fmt.Println("ConvertibleTo U->S", tU.ConvertibleTo(tS), "S->U", tS.ConvertibleTo(tU), "compiled S(u)", S12(u))
	func() {
		defer func() { fmt.Println("Convert U->S recover:", recover()) }()
		fmt.Println("Convert U->S", V(u).Convert(tS).Interface())
	}()

	// reflect calls with containers of unions
	fp := func(p *U12) { p.I = 7 }
	fs := func(s []U12) []U12 { return append(s, s[0]) }
	fa := func(a any) uint32 { return uint32(a.(U12).I) }
	fm := func(m map[U8]U12) U12 { return m[nan] }
	pu := u
	V(fp).Call([]reflect.Value{V(&pu)})
	rs := V(fs).Call([]reflect.Value{V([]U12{u})})[0].Interface().([]U12)
	fmt.Println("ptr", pu.I, pu.F, "slice", len(rs), rs[1] == u, "any", V(fa).Call([]reflect.Value{V(u)})[0].Uint() == uint64(u.I),
		"map", V(fm).Call([]reflect.Value{V(map[U8]U12{nan: u})})[0].Interface().(U12) == u)

	// atomic.Value, Swapper, sort
	var av atomic.Value
	av.Store(u)
	fmt.Println("atomic", av.Load().(U12) == u, av.CompareAndSwap(u, U12{I: 1}), av.Load().(U12).I)
	sl := []U12{{I: 3}, {I: 1}, {I: 2}}
	reflect.Swapper(sl)(0, 2)
	sort.Slice(sl, func(i, j int) bool { return sl[i].I < sl[j].I })
	fmt.Println("sorted", sl[0].I, sl[1].I, sl[2].I)

	// IsZero / SetZero on a union with only one member set
	z := U8{B: [8]uint8{7: 1}}
	zv := V(&z).Elem()
	fmt.Println("IsZero", zv.IsZero(), V(U8{}).IsZero(), V(nz).IsZero())
	zv.SetZero()
	fmt.Println("after SetZero", z.L, unsafe.Sizeof(z))

	// reflect.Value.Field(i).Set on a union inside a struct
	var w W
	wv := V(&w).Elem()
	wv.Field(1).Field(0).SetFloat(1)
	fmt.Println("field set", w.U.L, w.K, reflect.TypeOf(w).Field(1).Offset, reflect.TypeOf(w).Size())
	// copy of union through reflect.Copy and Append
	dst := make([]U8, 2)
	reflect.Copy(V(dst), V([]U8{nan, {L: 9}}))
	ap := reflect.Append(V(dst), V(U8{L: 5})).Interface().([]U8)
	fmt.Println("copy", dst[1].L, math.IsNaN(dst[0].D), "append", ap[2].L, len(ap))
}
