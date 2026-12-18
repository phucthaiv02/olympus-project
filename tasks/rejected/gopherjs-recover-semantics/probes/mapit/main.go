package main

import (
	"fmt"
	"math"
	"sort"
)

func main() {
	m := map[int]int{}
	for i := 0; i < 100; i++ {
		m[i] = i
	}
	seen := 0
	for k := range m {
		seen++
		for j := 0; j < 100; j++ {
			if j != k {
				delete(m, j)
			}
		}
	}
	fmt.Println("seen after deletes", seen)
	f := map[float64]int{}
	nan := math.NaN()
	f[nan] = 1
	f[nan] = 2
	f[0.0] = 3
	f[math.Copysign(0, -1)] = 4
	fmt.Println(len(f), f[0])
	clear(f)
	fmt.Println("after clear", len(f))
	g := map[interface{}]int{}
	g[nan] = 1
	g[nan] = 2
	fmt.Println("iface nan", len(g))
	delete(g, nan)
	fmt.Println("iface nan del", len(g))
	type K struct {
		A float64
		B string
	}
	h := map[K]int{}
	h[K{nan, "x"}] = 1
	h[K{nan, "x"}] = 2
	h[K{0, "y"}] = 1
	h[K{math.Copysign(0, -1), "y"}] = 5
	fmt.Println("struct nan", len(h), h[K{0, "y"}])
	ar := map[[2]float64]int{}
	ar[[2]float64{nan, 1}] = 1
	ar[[2]float64{nan, 1}] = 1
	fmt.Println("array nan", len(ar))
	var keys []float64
	for k := range f {
		keys = append(keys, k)
	}
	sort.Float64s(keys)
	fmt.Println(keys)
	fmt.Println(min(0.0, math.Copysign(0, -1)), max(math.Copysign(0, -1), 0.0), min(1, nan), max(nan, 1))
	var mz float64 = math.Copysign(0, -1)
	fmt.Println(1/min(mz, 0), 1/max(0, mz))
	ii := map[interface{}]int{}
	ii[0.0] = 1
	ii[mz] = 2
	fmt.Println("iface -0", len(ii))
	c32 := map[complex128]int{}
	c32[complex(nan, 0)] = 1
	c32[complex(nan, 0)] = 1
	fmt.Println("complex nan", len(c32))
}
