package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type S struct {
	A int32
	B int64
}

// plain anonymous struct used before the union below appears
func plainFirst() {
	var p struct {
		A int32
		B int64
	}
	p.A, p.B = 1, 2
	fmt.Printf("plainFirst %+v size=%d rsize=%d off1=%d\n", p, unsafe.Sizeof(p), reflect.TypeOf(p).Size(), reflect.TypeOf(p).Field(1).Offset)
}

//llgo:union
type U struct {
	A int32
	B int64
}

//go:noinline
func mk() U {
	var u U
	u.B = 0x1122334455667788
	return u
}

type Key struct {
	A int32
	B int64
}

func main() {
	plainFirst()
	u := mk()
	fmt.Printf("U %+v size=%d rsize=%d off1=%d\n", u, unsafe.Sizeof(u), reflect.TypeOf(u).Size(), reflect.TypeOf(u).Field(1).Offset)
	s := S{A: 3, B: 4}
	fmt.Printf("S %+v rsize=%d off1=%d\n", s, reflect.TypeOf(s).Size(), reflect.TypeOf(s).Field(1).Offset)
	var q struct {
		A int32
		B int64
	}
	q.A, q.B = 5, 6
	fmt.Printf("anon after %+v rsize=%d\n", q, reflect.TypeOf(q).Size())
	// map keys of the anonymous struct must use struct equality
	m := map[struct {
		A int32
		B int64
	}]int{}
	m[q] = 1
	q2 := q
	q2.A = 7
	m[q2] = 2
	fmt.Println("map", len(m), m[q], m[q2])
	// interfaces and any
	fmt.Println("iface", any(q) == any(q2), any(u) == any(mk()))
	// local types
	type L struct {
		A int32
		B int64
	}
	l := L{A: 8, B: 9}
	fmt.Printf("L %+v rsize=%d\n", l, reflect.TypeOf(l).Size())
	{
		//llgo:union
		type L struct {
			A int32
			B int64
		}
		var x L
		x.B = 10
		fmt.Printf("localU %+v rsize=%d\n", x, reflect.TypeOf(x).Size())
	}
	// reflect.New / Zero of the anonymous type
	z := reflect.New(reflect.TypeOf(q)).Elem()
	z.Field(0).SetInt(11)
	z.Field(1).SetInt(12)
	fmt.Printf("reflect anon %+v\n", z.Interface())
}
