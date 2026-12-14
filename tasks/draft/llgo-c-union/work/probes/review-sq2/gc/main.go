package main

import (
	"fmt"
	"runtime"
	"unsafe"
)

type Obj struct {
	mark [64]uint64
}

//llgo:union
type PU struct {
	D float64
	P *Obj
}

// pointer at offset 8 of a member: union { struct { int64 a; Obj *p; } s; double d[2]; }
//llgo:union
type PU2 struct {
	S struct {
		A int64
		P *Obj
	}
	D [2]float64
}

type Holder struct {
	K int8
	U PU2
}

var collected int

func newObj(v uint64) *Obj {
	o := &Obj{}
	for i := range o.mark {
		o.mark[i] = v
	}
	runtime.SetFinalizer(o, func(*Obj) { collected++ })
	return o
}

func churn() {
	var keep [][]byte
	for i := 0; i < 2000; i++ {
		keep = append(keep, make([]byte, 4096))
		if len(keep) > 64 {
			keep = keep[:0]
		}
	}
	runtime.GC()
}

func ok(o *Obj, v uint64) bool {
	for _, m := range o.mark {
		if m != v {
			return false
		}
	}
	return true
}

func main() {
	heap := &PU{P: newObj(1)}
	slice := make([]PU2, 4)
	slice[2].S.P = newObj(2)
	m := map[int]Holder{}
	var h Holder
	h.U.S.P = newObj(3)
	m[5] = h
	ch := make(chan PU2, 1)
	var c PU2
	c.S.P = newObj(4)
	ch <- c
	arr := new([8]Holder)
	arr[7].U.S.P = newObj(5)
	iface := any(PU{P: newObj(6)})
	h = Holder{}
	c = PU2{}
	for i := 0; i < 20; i++ {
		churn()
	}
	fmt.Println("finalized:", collected)
	fmt.Println("heap", ok(heap.P, 1))
	fmt.Println("slice", ok(slice[2].S.P, 2))
	fmt.Println("map", ok(m[5].U.S.P, 3))
	r := <-ch
	fmt.Println("chan", ok(r.S.P, 4))
	fmt.Println("array", ok(arr[7].U.S.P, 5))
	fmt.Println("iface", ok(iface.(PU).P, 6))
	fmt.Println(unsafe.Sizeof(Holder{}))
}
