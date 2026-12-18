package main

import (
	"errors"
	"fmt"
	"runtime"
)

type T struct{ name string }

func (t T) Rec() {
	r := recover()
	fmt.Println(t.name, "recovered:", r)
}

type E struct{ T }

type I interface{ Rec() }

func helper() interface{} { return recover() }

func viaHelper() {
	defer func() {
		fmt.Println("helper got", helper())
		fmt.Println("direct got", recover())
	}()
	panic("p1")
}

func deferRecoverDirect() (r interface{}) {
	defer func() { r = recover() }()
	defer recover()
	panic("p2")
}

func methodValue() {
	t := T{"mv"}
	defer t.Rec()
	panic("p3")
}

func promoted() {
	e := E{T{"promoted"}}
	defer e.Rec()
	panic("p4")
}

func viaIface() {
	var i I = T{"iface"}
	defer i.Rec()
	panic("p5")
}

func methodExpr() {
	defer T.Rec(T{"mexpr"})
	panic("p6")
}

func gen[X any](x X) {
	defer func() { fmt.Println("generic recovered", recover(), x) }()
	panic(x)
}

func doublePanic() {
	defer func() { fmt.Println("double recovered", recover()) }()
	defer func() { panic("second") }()
	panic("first")
}

func repanic() {
	defer func() { fmt.Println("outer", recover()) }()
	defer func() {
		r := recover()
		fmt.Println("inner", r)
		panic(fmt.Sprint("re-", r))
	}()
	panic("orig")
}

func goexitTest(done chan bool) {
	defer func() { done <- true }()
	defer func() { fmt.Println("goexit recover", recover()) }()
	runtime.Goexit()
}

func nestedDefer() {
	defer func() {
		defer func() { fmt.Println("nested inner", recover()) }()
		fmt.Println("nested outer sees", "...")
	}()
	panic("p7")
}

func recoverNotPanicking() { fmt.Println("not panicking", recover()) }

func blockingDefer() {
	ch := make(chan int, 1)
	defer func() {
		ch <- 1
		<-ch
		fmt.Println("blocking recovered", recover())
	}()
	panic("p8")
}

func errPanic() {
	defer func() {
		r := recover()
		err, ok := r.(error)
		fmt.Println("err", ok, errors.Is(err, err))
	}()
	var m map[string]int
	m["a"] = 1
}

func closureDeferred() {
	f := func() { fmt.Println("closure var recovered", recover()) }
	defer f()
	panic("p9")
}

func main() {
	viaHelper()
	fmt.Println("deferRecoverDirect", deferRecoverDirect())
	methodValue()
	promoted()
	viaIface()
	methodExpr()
	gen[int](42)
	doublePanic()
	repanic()
	done := make(chan bool)
	go goexitTest(done)
	<-done
	nestedDefer2()
	recoverNotPanicking()
	blockingDefer()
	errPanic()
	closureDeferred()
}

func nestedDefer2() {
	defer func() { recover() }()
	nestedDefer()
}
