package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"sync"
)

//llgo:union
type U8 struct {
	D float64
	L int64
	B [8]uint8
}

//llgo:union
type U12 struct {
	F [3]float32
	I int32
}

func (u *U12) Bump(k U8) U12 { u.I += int32(k.L); return *u }
func (u U12) Get() int32     { return u.I }

type Outer struct {
	C byte
	U12
}

type Box[T any] struct{ V T }

func (b Box[T]) Swap(x T) (T, T) { return x, b.V }

func V(x any) reflect.Value { return reflect.ValueOf(x) }

func main() {
	nan := U8{D: math.NaN()}
	st := reflect.StructOf([]reflect.StructField{{Name: "K", Type: reflect.TypeOf(byte(0))}, {Name: "U", Type: reflect.TypeOf(U8{})}})
	at := reflect.ArrayOf(2, reflect.TypeOf(U8{}))
	for _, t := range []reflect.Type{st, at} {
		m := reflect.MakeMap(reflect.MapOf(t, reflect.TypeOf(0)))
		k := reflect.New(t).Elem()
		if t.Kind() == reflect.Struct {
			k.Field(1).Set(V(nan))
		} else {
			k.Index(1).Set(V(nan))
		}
		m.SetMapIndex(k, V(1))
		m.SetMapIndex(k, V(2))
		fmt.Println(t.Kind(), "size", t.Size(), "map len", m.Len(), "iface ==", k.Interface() == k.Interface())
	}
	// promoted pointer method of embedded union via reflect
	o := &Outer{C: 1, U12: U12{I: 10}}
	r := V(o).MethodByName("Bump").Call([]reflect.Value{V(U8{L: 5})})[0].Interface().(U12)
	fmt.Println("promoted Bump", r.I, o.I, "Get", V(*o).MethodByName("Get").Call(nil)[0].Int(), "offset", reflect.TypeOf(*o).Field(1).Offset)
	// generic method via reflect
	b := Box[U12]{V: U12{I: 3}}
	out := V(b).MethodByName("Swap").Call([]reflect.Value{V(U12{I: 4})})
	fmt.Println("generic Swap", out[0].Interface().(U12).I, out[1].Interface().(U12).I)
	// reflect calls from many goroutines
	var wg sync.WaitGroup
	errs := make([]int, 8)
	f := func(a U12, b U8) U12 { a.I += int32(b.B[0]); return a }
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				x := U12{F: [3]float32{0, float32(g), float32(i)}}
				x.I = int32(i)
				got := V(f).Call([]reflect.Value{V(x), V(U8{B: [8]uint8{byte(g)}})})[0].Interface().(U12)
				if got != f(x, U8{B: [8]uint8{byte(g)}}) {
					errs[g]++
				}
			}
		}(g)
	}
	wg.Wait()
	fmt.Println("goroutine reflect errs", errs)
	// encoding/binary (reflection-based, field by field): note only
	fmt.Println("binary.Size(U8)", binary.Size(U8{}), "binary.Size(U12)", binary.Size(U12{}))
}
