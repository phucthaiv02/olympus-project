package main

import (
	"fmt"
	"reflect"
	"sync"
	"unsafe"
)

const LLGoFiles = "_wrap/z.c"

//llgo:union
type UZ struct {
	C int8
	X [0]int64
}

//llgo:union
type U4 struct {
	F float32
	I int32
}

type SZ struct {
	U U4
	Z [0]int32
}

type PZ struct {
	A int32
	Z [0]int32
}

//go:linkname uzSize C.uz_size
func uzSize() uint64

//go:linkname szSize C.sz_size
func szSize() uint64

//go:linkname sumv C.sumv
func sumv(n int32, p *UZ) int64

func vari(us ...U4) (s int32) {
	for _, u := range us {
		s += u.I
	}
	return
}

func multi() (U4, int8, U4) { return U4{I: 1}, 2, U4{F: 1} }

func main() {
	fmt.Println("UZ", unsafe.Sizeof(UZ{})*100+unsafe.Alignof(UZ{}), "clang", uzSize())
	fmt.Println("SZ", unsafe.Sizeof(SZ{}), "PZ", unsafe.Sizeof(PZ{}), "reflect", reflect.TypeOf(SZ{}).Size(), reflect.TypeOf(PZ{}).Size(), "clang SZ", szSize())
	arr := []UZ{{C: 1}, {C: 2}, {C: 3}}
	fmt.Println("sumv", sumv(3, &arr[0]))
	var wg sync.WaitGroup
	res := make([]int32, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		u := U4{I: int32(i * 10)}
		go func(k int, v U4) { defer wg.Done(); res[k] = v.I + u.I }(i, u)
	}
	wg.Wait()
	fmt.Println("goroutines", res)
	func() {
		u := U4{I: 5}
		defer func(v U4) { fmt.Println("defer", v.I) }(u)
		u.I = 6
	}()
	fmt.Println("variadic", vari(U4{I: 1}, U4{I: 2}, U4{I: 3}))
	a, b, c := multi()
	fmt.Println("multi", a.I, b, c.I)
	s := make([]U4, 0)
	for i := 0; i < 5; i++ {
		s = append(s, U4{I: int32(i)})
	}
	t := make([]U4, 3)
	copy(t, s[2:])
	sum := int32(0)
	for _, v := range t {
		sum += v.I
	}
	fmt.Println("slices", sum, len(s[1:3]), cap(s[1:3]) >= 2)
	sel := make(chan U4, 1)
	sel <- U4{F: 2}
	select {
	case v := <-sel:
		fmt.Println("select", v.I)
	}
	var mu [2]U4
	mu[1] = mu[0]
	mu[0].F = 1
	mu2 := mu
	mu2[0].I++
	fmt.Println("array copy", mu[0].I, mu2[0].I, mu[1].I)
}
