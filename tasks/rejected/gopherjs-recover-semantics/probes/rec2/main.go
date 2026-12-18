package main

import (
	"fmt"
	"runtime"
)

type T struct{ name string }

func (t T) Rec() { fmt.Println(t.name, "recovered:", recover()) }

type P struct{ name string }

func (p *P) Rec() { fmt.Println(p.name, "ptr recovered:", recover()) }

type I interface{ Rec() }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "=> escaped to caller:", r)
		}
	}()
	f()
}

func gen[X any](x X) {
	defer func() { fmt.Println("generic recovered", recover(), x) }()
	panic(x)
}

func main() {
	try("defer recover()", func() { defer recover(); panic("a") })
	try("iface value", func() { var i I = T{"iv"}; defer i.Rec(); panic("b") })
	try("iface ptr", func() { var i I = &P{"ip"}; defer i.Rec(); panic("c") })
	try("method expr", func() { defer T.Rec(T{"me"}); panic("d") })
	try("ptr method expr", func() { defer (*P).Rec(&P{"pme"}); panic("e") })
	try("generic", func() { gen[int](42) })
	try("double", func() {
		defer func() { fmt.Println("double recovered", recover()) }()
		defer func() { panic("second") }()
		panic("first")
	})
	try("repanic", func() {
		defer func() { fmt.Println("outer", recover()) }()
		defer func() { r := recover(); panic(fmt.Sprint("re-", r)) }()
		panic("orig")
	})
	try("helper", func() {
		h := func() any { return recover() }
		defer func() { fmt.Println("helper got", h()) }()
		panic("f")
	})
	try("nested defer", func() {
		defer func() {
			defer func() { fmt.Println("nested inner", recover()) }()
		}()
		panic("g")
	})
	try("blocking", func() {
		ch := make(chan int, 1)
		defer func() { ch <- 1; <-ch; fmt.Println("blocking recovered", recover()) }()
		panic("h")
	})
	done := make(chan bool)
	go func() {
		defer func() { done <- true }()
		defer func() { fmt.Println("goexit recover", recover()) }()
		runtime.Goexit()
	}()
	<-done
	try("recover twice", func() {
		defer func() { fmt.Println("second recover", recover()) }()
		defer func() { fmt.Println("first recover", recover()) }()
		panic("i")
	})
	try("func value", func() { f := func() { fmt.Println("fv", recover()) }; defer f(); panic("j") })
	try("deep", func() {
		defer func() { fmt.Println("deep", recover()) }()
		var rec func(n int)
		rec = func(n int) { if n == 0 { panic("k") }; rec(n - 1) }
		rec(30)
	})
}
