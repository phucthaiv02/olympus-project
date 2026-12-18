package main

import (
	"fmt"
	"math"
	"reflect"
)

type S struct{ F float32 }

func conv32(i int32) float32   { return float32(i) }
func convu32(i uint32) float32 { return float32(i) }
func conv64(i int64) float32   { return float32(i) }
func convu64(i uint64) float32 { return float32(i) }
func convInt(i int) float32    { return float32(i) }

func gen[T ~float32 | ~float64](x int32) T { return T(x) }

func main() {
	i := int32(16777217)
	f := conv32(i)
	fmt.Println("int32->f32 eq", f == 16777216, f == float32(16777216))
	s := []float32{f}
	fmt.Println("slice eq", s[0] == f)
	st := S{F: f}
	fmt.Println("struct eq", st.F == s[0])
	m := map[float32]int{}
	m[f] = 1
	m[16777216] += 1
	fmt.Println("map len", len(m))
	fmt.Println("u32", convu32(4294967295) == 4294967296)
	fmt.Println("int", convInt(16777217) == 16777216)
	// 64-bit double rounding: 2^60 + 2^36 + 1 -> correct float32
	v := int64(1)<<60 + int64(1)<<36 + 1
	fmt.Println("i64", math.Float32bits(conv64(v)), conv64(v) == float32(1<<60+1<<37))
	u := uint64(1)<<63 + uint64(1)<<39 + 1
	fmt.Println("u64", math.Float32bits(convu64(u)))
	var g float32 = 16777216
	g++
	fmt.Println("incdec", g == 16777216)
	fmt.Println("gen", gen[float32](16777217) == 16777216)
	var any1 interface{} = conv32(i)
	var any2 interface{} = float32(16777216)
	fmt.Println("iface eq", any1 == any2)
	rv := reflect.New(reflect.TypeOf(float32(0))).Elem()
	rv.SetFloat(16777217)
	fmt.Println("reflect SetFloat", rv.Interface() == any2, rv.Float())
	rv2 := reflect.ValueOf(int32(16777217)).Convert(reflect.TypeOf(float32(0)))
	fmt.Println("reflect Convert", rv2.Interface() == any2, rv2.Float())
	c := complex64(complex(1.0000001, 1.0000001))
	d := c * c
	fmt.Println("c64", math.Float32bits(real(d)), math.Float32bits(imag(d)))
	var a, b float32 = 1.0000001, 3.0000002
	p := a * b
	fmt.Println("mul", math.Float32bits(p), p == a*b)
	ch := make(chan float32, 1)
	ch <- f
	fmt.Println("chan", <-ch == 16777216)
	x := float64(f)
	fmt.Println("f64 of f32", x)
}
