package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type anon = struct {
	I int32
	D float64
	P *byte
}

// plain contexts, compiled before the union in source order
func plainUse() {
	a := &anon{}
	a.I, a.D = 1, 2.5
	s := []anon{{I: 3, D: 4.5}}
	s[0].I = 5
	m := map[anon]int{}
	m[anon{I: 1}] = 1
	m[anon{I: 1, D: 0}] = 2
	ch := make(chan anon, 1)
	ch <- *a
	got := <-ch
	fn := func(x anon) anon { x.I++; return x }
	r := fn(got)
	var pp **anon = &a
	(*pp).D = 9.5
	fmt.Println("plain", a.I, a.D, s[0].I, s[0].D, len(m), r.I, r.D, unsafe.Sizeof(*a), reflect.TypeOf(a).Elem().Size(), reflect.TypeOf(s).Elem().Field(1).Offset)
	b := new([3]anon)
	b[2].D = 1.5
	b[2].I = 2
	fmt.Println("plain arr", b[2].I, b[2].D, unsafe.Sizeof(*b))
}

//llgo:union
type U struct {
	I int32
	D float64
	P *byte
}

type S struct {
	I int32
	D float64
	P *byte
}

func (s S) Sum() float64 { return float64(s.I) + s.D }

func unionUse() {
	u := &U{}
	u.D = 1
	us := []U{{}}
	us[0].I = 0x7ff00000 // writes low half of D
	m := map[U]int{}
	m[U{I: 1}] = 1
	m[U{I: 1}] = 2
	fmt.Println("union", u.I, u.D, us[0].D, len(m), unsafe.Sizeof(*u), reflect.TypeOf(u).Elem().Size())
}

func box[T any](x T) []T { return []T{x, x} }
func setD[T ~struct {
	I int32
	D float64
	P *byte
}](p *T) {
	var v anon
	v.D = 2.0
	v.I = 3
	*p = T(v)
}

func toAnon[T ~struct {
	I int32
	D float64
	P *byte
}](x T) anon { return anon(x) }

func main() {
	plainUse()
	unionUse()
	plainUse()
	// generics on both
	ba := box(anon{I: 1, D: 2})
	bu := box(U{D: 2})
	fmt.Println("box", ba[1].I, ba[1].D, bu[1].I, bu[1].D, unsafe.Sizeof(ba[0]), unsafe.Sizeof(bu[0]))
	var a anon
	var u U
	var s S
	setD(&a)
	setD(&u)
	setD(&s)
	fmt.Println("setD", a.I, a.D, u.I, u.D, s.I, s.D, s.Sum())
	u.D = 1.5
	fmt.Println("toAnon", toAnon(u).I, toAnon(u).D, toAnon(s).D)
	// conversion through pointer to identical underlying (not union)
	ps := (*S)(&a)
	ps.D = 7
	fmt.Println("conv", a.D)
	// reflect: union underlying vs plain
	fmt.Println("reflect", reflect.TypeOf(u).Size(), reflect.TypeOf(a).Size(), reflect.TypeOf(s).Size(), reflect.TypeOf(a) == reflect.TypeOf(struct {
		I int32
		D float64
		P *byte
	}{}))
	// ConvertibleTo between union and plain
	fmt.Println("convertible", reflect.TypeOf(u).ConvertibleTo(reflect.TypeOf(a)))
	// any comparisons
	var x1, x2 any = anon{I: 1, D: 2}, anon{I: 1, D: 3}
	fmt.Println("any", x1 == x2)
}
