package main
import "fmt"
func Ptr[T any]() any { type L int; var x L = 3; return &x }
func main(){ fmt.Printf("%T %T\n", Ptr[int](), Ptr[string]()) }
