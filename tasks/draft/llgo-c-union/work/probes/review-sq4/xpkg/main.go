package main

import (
	"fmt"
	"reflect"
	"unsafe"

	"github.com/xgo-dev/llgo/_probe/review4/xpkg/pa"
	"github.com/xgo-dev/llgo/_probe/review4/xpkg/pb"
)

type Stringer interface{ String() string }

func main() {
	fmt.Println("global", pa.Global.D, pa.Global.I, unsafe.Sizeof(pa.Global))
	fmt.Println("table", pa.Table[0].I, pa.Table[1].D, pa.Table[2].B, pa.Table[2].I, unsafe.Sizeof(pa.Table))
	u := pa.Make(1)
	fmt.Println("method", u.Lo(), u.String())
	u.SetD(2)
	var lo pa.Lo = u
	var st Stringer = u
	fmt.Println("iface method", lo.Lo(), st.String(), fmt.Sprint(u))
	var plo pa.Lo = &u
	fmt.Println("ptr iface", plo.Lo())
	w := pa.Wrap{Tag: 1, Tail: 2}
	w.D = 1
	w.SetD(4)
	fmt.Println("embed", w.Tag, w.Lo(), w.D, w.Tail, unsafe.Sizeof(w), unsafe.Offsetof(w.U), unsafe.Offsetof(w.Tail))
	var wlo pa.Lo = w
	fmt.Println("embed iface", wlo.Lo())
	mv := u.Lo
	me := pa.U.Lo
	fmt.Println("method value/expr", mv(), me(u))
	// reflect method call
	rm := reflect.ValueOf(u).MethodByName("Lo").Call(nil)
	fmt.Println("reflect method", rm[0].Int(), reflect.TypeOf(u).NumMethod())
	// plain struct, cross package
	p := pa.MakePlain()
	fmt.Println("plain", p.I, p.D, p.B, unsafe.Sizeof(p), reflect.TypeOf(p).Size())
	s := pb.MakeS()
	fmt.Println("pb.S", s.I, s.D, s.B, reflect.TypeOf(s).Size(), reflect.TypeOf(s).Field(2).Offset)
	bu := pb.MakeU()
	fmt.Println("pb.U", bu.I, bu.D, reflect.TypeOf(bu).Size(), reflect.TypeOf(bu).Field(2).Offset)
	a1, a2 := pb.AnyAnon(), pb.AnyAnon()
	fmt.Println("anon any", a1 == a2, reflect.TypeOf(a1).Size(), reflect.TypeOf(a1) == reflect.TypeOf(p))
	fmt.Printf("anon print %+v\n", a1)
	x := pb.AnyU()
	fmt.Println("pb.U any", reflect.TypeOf(x).Size(), x == pb.AnyU())
	m := map[any]int{pb.AnyAnon(): 1, pb.AnyU(): 2, pa.Make(1): 3, pa.MakePlain(): 4}
	fmt.Println("map any", len(m), m[pb.AnyAnon()], m[pb.AnyU()], m[pa.Make(1)], m[pa.MakePlain()])
	// two unions in different packages with same fields
	fmt.Println("distinct", reflect.TypeOf(pa.U{}) == reflect.TypeOf(pb.U{}), reflect.TypeOf(pa.U{}).ConvertibleTo(reflect.TypeOf(pb.U{})))
	cu := pb.U(u)
	fmt.Println("conv union->union", cu.D)
}
