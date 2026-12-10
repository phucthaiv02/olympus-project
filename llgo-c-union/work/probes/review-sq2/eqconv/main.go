package main

import (
	"fmt"
	"math"
	"reflect"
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
type FU struct {
	F float64
	U uint64
}

//llgo:union
type F32 struct {
	F float32
	U uint32
}

type KS struct { // not regular memory (padding)
	K int32
	X FU
}

type KF struct { // not regular memory (float field)
	G float64
	X FU
}

type Reg struct { // regular memory, small: inline field compare path
	A uint32
	X F32
}

type Pair struct{ A, B FU }

func eq[T comparable](a, b T) bool { return a == b }

//llgo:union
type U struct {
	A int32
	B int64
}

type S struct {
	A int32
	B int64
}

//llgo:union
type UB struct {
	A [2]int32
	B int64
}

type Holder struct{ X U }

func main() {
	nan := math.NaN()
	negz := math.Copysign(0, -1)
	// (a) verification and siblings: NaN bytes equal -> equal; +0/-0 differ -> unequal
	a, b := FU{F: nan}, FU{F: nan}
	ck("union NaN ==", a == b, true)
	ck("union NaN any==", any(a) == any(b), true)
	ck("union NaN generic", eq(a, b), true)
	m := map[FU]int{a: 1}
	m[b] = 2
	ck("union NaN map", fmt.Sprint(len(m), m[a]), "1 2")
	z1, z2 := FU{F: 0}, FU{F: negz}
	ck("union +0/-0 ==", z1 == z2, false)
	ck("union +0/-0 any==", any(z1) == any(z2), false)
	mz := map[FU]int{z1: 1, z2: 2}
	ck("union +0/-0 map", len(mz), 2)
	ka, kb := KS{1, a}, KS{1, b}
	ck("KS ==", ka == kb, true)
	ck("KS any==", any(ka) == any(kb), true)
	mk := map[KS]int{ka: 1}
	mk[kb] = 2
	ck("KS map", len(mk), 1)
	ck("KS +0/-0", KS{1, z1} == KS{1, z2}, false)
	fa, fb := KF{1, a}, KF{1, b}
	ck("KF ==", fa == fb, true)
	ck("KF any==", any(fa) == any(fb), true)
	mf := map[KF]int{fa: 1}
	mf[fb] = 2
	ck("KF map", len(mf), 1)
	ck("KF float field -0 vs +0 still equal", KF{negz, a} == KF{0, a}, true)
	mf2 := map[KF]int{{negz, a}: 1, {0, a}: 2}
	ck("KF map float field +0/-0 same key", len(mf2), 1)
	r1, r2 := Reg{1, F32{F: float32(nan)}}, Reg{1, F32{F: float32(nan)}}
	ck("Reg ==", r1 == r2, true)
	ck("Reg +0/-0", Reg{1, F32{F: 0}} == Reg{1, F32{F: float32(negz)}}, false)
	arr1, arr2 := [2]FU{a, z1}, [2]FU{b, z1}
	ck("array ==", arr1 == arr2, true)
	ck("array any==", any(arr1) == any(arr2), true)
	ma := map[[2]FU]int{arr1: 1}
	ma[arr2] = 2
	ck("array map", len(ma), 1)
	ck("array +0/-0", [2]FU{z1} == [2]FU{z2}, false)
	p1, p2 := Pair{a, z1}, Pair{b, z1}
	ck("Pair ==", p1 == p2, true)
	ck("Pair any==", any(p1) == any(p2), true)
	mi := map[any]int{p1: 1}
	mi[p2] = 2
	ck("Pair any map", len(mi), 1)
	ck("Pair +0/-0 any", any(Pair{z1, z1}) == any(Pair{z1, z2}), false)
	ck("interface array any NaN", any([1]KS{ka}) == any([1]KS{kb}), true)
	// switch
	sw := 0
	switch a {
	case b:
		sw = 1
	}
	ck("switch", sw, 1)
	// reflect Value.Equal (documented to behave like ==)
	ck("reflect Value.Equal NaN", reflect.ValueOf(a).Equal(reflect.ValueOf(b)), true)
	ck("reflect Value.Equal +0/-0", reflect.ValueOf(z1).Equal(reflect.ValueOf(z2)), false)
	ck("reflect Value.Equal KS NaN", reflect.ValueOf(ka).Equal(reflect.ValueOf(kb)), true)
	// reflect map ops
	rm := reflect.ValueOf(m)
	ck("reflect MapIndex NaN", rm.MapIndex(reflect.ValueOf(b)).IsValid(), true)
	// hash consistency under different storage writes: same bytes via different members
	c1 := FU{U: math.Float64bits(1.5)}
	c2 := FU{F: 1.5}
	ck("same bytes different member ==", c1 == c2, true)
	mc := map[FU]int{c1: 1}
	ck("same bytes different member map", mc[c2], 1)

	// (c) verification and siblings: conversions
	var u U
	u.B = 0x1122334455667788
	s := S(u)
	ck("S(u)", fmt.Sprintf("%#x %#x", s.A, s.B), "0x55667788 0x1122334455667788")
	t := struct {
		A int32
		B int64
	}(u)
	ck("anon(u)", fmt.Sprintf("%#x %#x", t.A, t.B), "0x55667788 0x1122334455667788")
	var asg struct {
		A int32
		B int64
	} = u // assignability: identical underlying types
	ck("assign to anon", fmt.Sprintf("%#x", asg.B), "0x1122334455667788")
	back := U(S{A: 1, B: 2})
	ck("U(S{...})", back.B, 2) // last field stored wins (doc: fields stored in order)
	// pointer conversion between *U and *S: legal Go since base types have identical underlying types
	ps := (*S)(&u)
	ck("(*S)(&u).A", fmt.Sprintf("%#x", ps.A), "0x55667788")
	ck("(*S)(&u).B", fmt.Sprintf("%#x", ps.B), "0x1122334455667788")
	h := Holder{X: u}
	ck("Holder", h.X.A, int32(0x55667788))
	// reflect Convert U -> S
	func() {
		defer func() {
			if r := recover(); r != nil {
				ck("reflect Convert U->S panics", fmt.Sprint(r), "no panic")
			}
		}()
		cv := reflect.ValueOf(u).Convert(reflect.TypeOf(S{})).Interface().(S)
		ck("reflect Convert U->S", fmt.Sprintf("%#x %#x", cv.A, cv.B), "0x55667788 0x1122334455667788")
	}()
	ck("ConvertibleTo U->S", reflect.TypeOf(u).ConvertibleTo(reflect.TypeOf(S{})), true)

	// reflection: Field / Set / Interface / New / Zero
	rt := reflect.TypeOf(FU{})
	ck("reflect size/align/offs", fmt.Sprint(rt.Size(), rt.Align(), rt.Field(0).Offset, rt.Field(1).Offset), "8 8 0 0")
	rv := reflect.New(rt).Elem()
	rv.Field(0).SetFloat(1.5)
	ck("reflect SetFloat then U", rv.Field(1).Uint(), math.Float64bits(1.5))
	rv.Field(1).Set(reflect.ValueOf(uint64(7)))
	ck("reflect Set then Interface", rv.Interface().(FU).U, 7)
	ck("reflect Zero", reflect.Zero(rt).Interface().(FU).U, 0)
	var ub UB
	ub.B = -1
	rub := reflect.ValueOf(&ub).Elem()
	ck("reflect array field", rub.Field(0).Index(1).Int(), -1)
	rub.Field(0).Index(1).SetInt(0)
	ck("reflect array field set", fmt.Sprintf("%#x", ub.B), "0xffffffff")
	rks := reflect.ValueOf(&ka).Elem()
	rks.Field(1).Field(1).SetUint(5)
	ck("reflect nested set", ka.X.U, 5)
	ck("reflect FieldByIndex", reflect.ValueOf(ka).FieldByIndex([]int{1, 0}).Float(), math.Float64frombits(5))
	ck("unsafe.Sizeof KS", unsafe.Sizeof(ka), 16)
	ck("reflect Comparable", reflect.ValueOf(a).Comparable(), true)
	fmt.Println("eqconv done, fails =", fails)
}
