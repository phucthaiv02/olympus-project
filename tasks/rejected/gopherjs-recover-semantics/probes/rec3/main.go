package main

import (
	"fmt"
	"reflect"
	"runtime"
	"errors"
)

type T struct{ name string }

func (t T) Rec() { fmt.Println(t.name, "recovered:", recover()) }

type P struct{ name string }

func (p *P) Rec() { fmt.Println(p.name, "ptr recovered:", recover()) }

type Emb struct{ *P }
type EmbV struct{ T }

type I interface{ Rec() }

type G[X any] struct{ x X }

func (g G[X]) Rec() { fmt.Println("generic method recovered:", recover(), g.x) }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "=> escaped to caller:", r)
		}
	}()
	f()
	fmt.Println(name, "returned normally")
}

func plainRec() { fmt.Println("plain recovered:", recover()) }

func main() {
	try("reflect call", func() { defer reflect.ValueOf(plainRec).Call(nil); panic("r1") })
	try("reflect method", func() { defer reflect.ValueOf(T{"rm"}).Method(0).Call(nil); panic("r2") })
	try("makefunc", func() {
		f := reflect.MakeFunc(reflect.TypeOf(func() {}), func([]reflect.Value) []reflect.Value { fmt.Println("makefunc recovered:", recover()); return nil }).Interface().(func())
		defer f()
		panic("r3")
	})
	try("method value from iface", func() { var i I = T{"mvi"}; f := i.Rec; defer f(); panic("r4") })
	try("embedded ptr promoted", func() { e := Emb{&P{"emb"}}; defer e.Rec(); panic("r5") })
	try("embedded value promoted via iface", func() { var i I = EmbV{T{"embv"}}; defer i.Rec(); panic("r6") })
	try("generic method", func() { defer G[int]{7}.Rec(); panic("r7") })
	try("generic method iface", func() { var i I = G[string]{"s"}; defer i.Rec(); panic("r8") })
	try("ptr iface", func() { var i I = &P{"pi"}; defer i.Rec(); panic("r9") })
	try("goexit then panic", func() {
		done := make(chan bool)
		go func() {
			defer func() { done <- true }()
			defer func() { fmt.Println("after goexit recover:", recover()) }()
			defer func() { panic("during goexit") }()
			runtime.Goexit()
		}()
		<-done
	})
	try("panic error value", func() {
		defer func() { r := recover(); e, ok := r.(error); fmt.Println(ok, errors.Unwrap(e) == nil, e) }()
		panic(fmt.Errorf("wrapped: %w", errors.New("x")))
	})
	try("triple", func() {
		defer func() { fmt.Println("triple got", recover()) }()
		defer func() { panic("third") }()
		defer func() { panic("second") }()
		panic("first")
	})
	try("recover in loop defers", func() {
		for i := 0; i < 3; i++ {
			defer func(i int) { if i == 1 { fmt.Println("loop", i, recover()) } else { fmt.Println("loop", i, "no recover") } }(i)
		}
		panic("lp")
	})
	try("recover then return value", func() {
		f := func() (x int) { defer func() { recover(); x = 5 }(); panic("rv") }
		fmt.Println("named result", f())
	})
	try("defer recover via var", func() { defer func() { fmt.Println("closure after", recover()) }(); defer fmt.Println(recover()); panic("dv") })
	try("panic inside recover handler", func() {
		defer func() { fmt.Println("outermost", recover()) }()
		defer func() { recover(); defer func() { fmt.Println("inner handler", recover()) }(); panic("in-handler") }()
		panic("base")
	})
}
