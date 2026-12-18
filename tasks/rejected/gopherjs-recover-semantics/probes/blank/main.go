package main

import "fmt"

type B struct {
	A int
	_ int
	C string
	_ [2]float64
}

func main() {
	x := B{A: 1, C: "c"}
	y := B{A: 1, C: "c"}
	fmt.Println(x == y)
	var ix, iy interface{} = x, y
	fmt.Println(ix == iy)
	m := map[B]int{x: 1}
	m[y]++
	fmt.Println(len(m), m[x])
	arr1 := [2]B{x, y}
	arr2 := [2]B{y, x}
	fmt.Println(arr1 == arr2)
}
