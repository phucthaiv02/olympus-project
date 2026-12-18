package main
import "fmt"
func Outer[T any]() any { return Inner[T, int]() }
func Inner[A, B any]() any { type P struct{ a A; b B }; return P{} }
func main(){ fmt.Printf("%T %T\n", Outer[string](), Inner[string,int]()); fmt.Println(Outer[string]() == Inner[string,int]()) }
