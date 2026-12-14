package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

const LLGoFiles = "_wrap/x.c"

func hb[T any](p *T) uint64 {
	b := unsafe.Slice((*uint8)(unsafe.Pointer(p)), unsafe.Sizeof(*p))
	x := uint64(1469598103934665603)
	for _, c := range b {
		x ^= uint64(c)
		x *= 1099511628211
	}
	return x
}
func mk[T any](s uint8) T {
	var a T
	b := unsafe.Slice((*uint8)(unsafe.Pointer(&a)), unsafe.Sizeof(a))
	for i := range b {
		b[i] = s + uint8(i*7)
	}
	return a
}

//llgo:union
type U16f struct {
	D [2]float64
	F [4]float32
}

//llgo:union
type U8m struct {
	F [2]float32
	L int64
}

//llgo:union
type U12 struct {
	F [3]float32
	I int32
}

//llgo:union
type U24 struct {
	D [3]float64
	I int64
}

//llgo:union
type UPI struct {
	P *int64
	U uintptr
}

//llgo:union
type UP struct{ P *int64 }

//llgo:union
type U1 struct {
	B [3]uint8
	C uint8
}

//go:linkname manyF C.manyF
func manyF(a, b, c, d, e, f, g, h, i U16f, z float64) uint64

//go:linkname manyI C.manyI
func manyI(a, b, c, d, e, f, g U8m, k int32) uint64

//go:linkname manyM C.manyM
func manyM(a, b, c, d, e, f, g U12, m U24, o U1) uint64

//go:linkname cUPI C.cUPI
func cUPI(UPI) uint64

//go:linkname rUPI C.rUPI
func rUPI(*int64) UPI

func goManyF(a, b, c, d, e, f, g, h, i U16f, z float64) uint64 {
	v := [9]U16f{a, b, c, d, e, f, g, h, i}
	x := uint64(0)
	for k := range v {
		x = x*131 + hb(&v[k])
	}
	return x + uint64(z)
}
func goManyI(a, b, c, d, e, f, g U8m, k int32) uint64 {
	v := [7]U8m{a, b, c, d, e, f, g}
	x := uint64(0)
	for j := range v {
		x = x*131 + hb(&v[j])
	}
	return x + uint64(k)
}
func goManyM(a, b, c, d, e, f, g U12, m U24, o U1) uint64 {
	v := [7]U12{a, b, c, d, e, f, g}
	x := uint64(0)
	for j := range v {
		x = x*131 + hb(&v[j])
	}
	return x*7 + hb(&m) + hb(&o)
}

// variadic
func vsum(k int32, us ...U12) uint64 {
	x := uint64(k)
	for i := range us {
		x = x*131 + hb(&us[i])
	}
	return x
}

// methods
type Acc struct{ n uint64 }

func (u U12) H(k U16f) uint64      { return hb(&u)*31 + hb(&k) }
func (u *U12) Set(x U12)           { *u = x }
func (u U12) Ret(s uint8) (U24, U1) { return mk[U24](s), mk[U1](s + 1) }
func (a *Acc) Add(u U8m, v U16f, w U1) { a.n = a.n*131 + hb(&u)*7 + hb(&v)*3 + hb(&w) }
func (u UP) Get() int64             { return *u.P }

type Hasher interface{ H(U16f) uint64 }

func V(x any) reflect.Value { return reflect.ValueOf(x) }

var bad int

func eq(what string, got, want uint64) {
	st := "ok"
	if got != want {
		bad++
		st = "MISMATCH"
	}
	fmt.Println(st, what, got, want)
}

func vals(xs ...any) []reflect.Value {
	r := make([]reflect.Value, len(xs))
	for i, x := range xs {
		r[i] = V(x)
	}
	return r
}

func main() {
	f := make([]U16f, 9)
	for i := range f {
		f[i] = mk[U16f](uint8(i * 17))
	}
	w := goManyF(f[0], f[1], f[2], f[3], f[4], f[5], f[6], f[7], f[8], 9)
	eq("manyF C direct", manyF(f[0], f[1], f[2], f[3], f[4], f[5], f[6], f[7], f[8], 9), w)
	args := vals(f[0], f[1], f[2], f[3], f[4], f[5], f[6], f[7], f[8], 9.0)
	eq("manyF C reflect", V(manyF).Call(args)[0].Uint(), w)
	eq("manyF Go reflect", V(goManyF).Call(args)[0].Uint(), w)

	m := make([]U8m, 7)
	for i := range m {
		m[i] = mk[U8m](uint8(i*13 + 1))
	}
	w = goManyI(m[0], m[1], m[2], m[3], m[4], m[5], m[6], -3)
	eq("manyI C direct", manyI(m[0], m[1], m[2], m[3], m[4], m[5], m[6], -3), w)
	args = vals(m[0], m[1], m[2], m[3], m[4], m[5], m[6], int32(-3))
	eq("manyI C reflect", V(manyI).Call(args)[0].Uint(), w)
	eq("manyI Go reflect", V(goManyI).Call(args)[0].Uint(), w)

	t := make([]U12, 7)
	for i := range t {
		t[i] = mk[U12](uint8(i*29 + 2))
	}
	u24, u1 := mk[U24](5), mk[U1](6)
	w = goManyM(t[0], t[1], t[2], t[3], t[4], t[5], t[6], u24, u1)
	eq("manyM C direct", manyM(t[0], t[1], t[2], t[3], t[4], t[5], t[6], u24, u1), w)
	args = vals(t[0], t[1], t[2], t[3], t[4], t[5], t[6], u24, u1)
	eq("manyM C reflect", V(manyM).Call(args)[0].Uint(), w)
	eq("manyM Go reflect", V(goManyM).Call(args)[0].Uint(), w)
	// MakeFunc for the many-args signatures
	var mfF func(a, b, c, d, e, f, g, h, i U16f, z float64) uint64
	V(&mfF).Elem().Set(reflect.MakeFunc(V(mfF).Type(), func(in []reflect.Value) []reflect.Value { return V(goManyF).Call(in) }))
	eq("manyF makefunc", mfF(f[0], f[1], f[2], f[3], f[4], f[5], f[6], f[7], f[8], 9), goManyF(f[0], f[1], f[2], f[3], f[4], f[5], f[6], f[7], f[8], 9))
	var mfM func(a, b, c, d, e, f, g U12, m U24, o U1) uint64
	V(&mfM).Elem().Set(reflect.MakeFunc(V(mfM).Type(), func(in []reflect.Value) []reflect.Value { return V(manyM).Call(in) }))
	eq("manyM makefunc->C", mfM(t[0], t[1], t[2], t[3], t[4], t[5], t[6], u24, u1), w)

	// variadic
	w = vsum(4, t[0], t[1], t[2])
	eq("variadic reflect Call", V(vsum).Call(vals(int32(4), t[0], t[1], t[2]))[0].Uint(), w)
	eq("variadic reflect CallSlice", V(vsum).CallSlice(vals(int32(4), []U12{t[0], t[1], t[2]}))[0].Uint(), w)
	var mv func(int32, ...U12) uint64
	V(&mv).Elem().Set(reflect.MakeFunc(V(vsum).Type(), func(in []reflect.Value) []reflect.Value {
		return V(vsum).CallSlice(in)
	}))
	eq("variadic makefunc", mv(4, t[0], t[1], t[2]), w)

	// methods
	u := t[3]
	k := f[4]
	w = u.H(k)
	eq("method value direct", (u.H)(k), w)
	eq("MethodByName Call", V(u).MethodByName("H").Call(vals(k))[0].Uint(), w)
	mi, _ := reflect.TypeOf(u).MethodByName("H")
	eq("Method(i) Call", V(u).Method(mi.Index).Call(vals(k))[0].Uint(), w)
	eq("Type.Method.Func Call", mi.Func.Call(vals(u, k))[0].Uint(), w)
	eq("method value via reflect", V(u.H).Call(vals(k))[0].Uint(), w)
	eq("method expr via reflect", V(U12.H).Call(vals(u, k))[0].Uint(), w)
	var hi Hasher = u
	eq("iface method via reflect", V(hi).MethodByName("H").Call(vals(k))[0].Uint(), w)
	eq("iface method expr via reflect", V(Hasher.H).Call(vals(hi, k))[0].Uint(), w)
	pu := new(U12)
	V(pu).MethodByName("Set").Call(vals(u))
	eq("ptr method Set", hb(pu), hb(&u))
	out := V(u).MethodByName("Ret").Call(vals(uint8(9)))
	r24, r1 := out[0].Interface().(U24), out[1].Interface().(U1)
	d24, d1 := u.Ret(9)
	eq("method multi-ret U24", hb(&r24), hb(&d24))
	eq("method multi-ret U1", hb(&r1), hb(&d1))
	acc, acc2 := &Acc{}, &Acc{}
	acc.Add(m[0], f[0], u1)
	V(acc2).MethodByName("Add").Call(vals(m[0], f[0], u1))
	eq("ptr method Add", acc2.n, acc.n)

	// closures
	cap := mk[U24](77)
	cl := func(a U12, b U1) (U24, U16f) {
		x := cap
		x.I += int64(a.I) + int64(b.C)
		return x, mk[U16f](b.B[2])
	}
	x1, y1 := cl(u, u1)
	o := V(cl).Call(vals(u, u1))
	x2, y2 := o[0].Interface().(U24), o[1].Interface().(U16f)
	eq("closure reflect r0", hb(&x2), hb(&x1))
	eq("closure reflect r1", hb(&y2), hb(&y1))

	// pointer-holding unions (direct iface UP, two-word-free UPI)
	n := int64(424242)
	up := UP{P: &n}
	var ia any = up
	eq("UP iface roundtrip", uint64(*ia.(UP).P), uint64(n))
	eq("UP method reflect", uint64(V(up).MethodByName("Get").Call(nil)[0].Int()), uint64(n))
	upf := func(a UP) UP { return a }
	ru := V(upf).Call(vals(up))[0].Interface().(UP)
	eq("UP reflect call", uint64(*ru.P), uint64(n))
	upi := UPI{P: &n}
	eq("UPI C direct", cUPI(upi), uint64(n))
	eq("UPI C reflect", V(cUPI).Call(vals(upi))[0].Uint(), uint64(n))
	ri := V(rUPI).Call(vals(&n))[0].Interface().(UPI)
	eq("UPI C ret reflect", uint64(*ri.P), uint64(n))
	fmt.Println("UP direct", V(up).Kind(), reflect.TypeOf(up).Size(), V(up).Field(0).Elem().Int())

	// FuncOf-built signature with union params
	ft := reflect.FuncOf([]reflect.Type{reflect.TypeOf(U12{}), reflect.TypeOf(U16f{})}, []reflect.Type{reflect.TypeOf(U24{})}, false)
	fn := reflect.MakeFunc(ft, func(in []reflect.Value) []reflect.Value {
		a, b := in[0].Interface().(U12), in[1].Interface().(U16f)
		r := mk[U24](0)
		r.I = int64(hb(&a) ^ hb(&b))
		return vals(r)
	})
	rr := fn.Call(vals(u, k))[0].Interface().(U24)
	eq("FuncOf makefunc", uint64(rr.I), hb(&u)^hb(&k))
	fmt.Println("bad", bad)
}
