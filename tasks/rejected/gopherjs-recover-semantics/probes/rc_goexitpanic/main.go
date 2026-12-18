package main

import (
	"fmt"
	"reflect"
	"runtime"
)

var _ = reflect.ValueOf
var _ = runtime.Goexit

type T struct{ name string }

func (t T) Rec() { fmt.Println(t.name, "recovered:", recover()) }

type P struct{ name string }

func (p *P) Rec() { fmt.Println(p.name, "ptr recovered:", recover()) }

type Emb struct{ *P }
type EmbV struct{ T }
type I interface{ Rec() }
type G[X any] struct{ x X }

func (g G[X]) Rec() { fmt.Println("generic method recovered:", recover(), g.x) }
func plainRec()   { fmt.Println("plain recovered:", recover()) }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "=> escaped to caller:", r)
		}
	}()
	f()
	fmt.Println(name, "returned normally")
}

func main() {
done := make(chan bool)
go func() {
	defer func() { done <- true }()
	defer func() { fmt.Println("after goexit recover:", recover()) }()
	defer func() { panic("during goexit") }()
	runtime.Goexit()
}()
<-done
fmt.Println("end")
}
