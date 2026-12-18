package main
import "fmt"
type G[T any] struct{ v T }
func (g G[T]) M() any { type InMethod struct{ a T }; return InMethod{g.v} }
func main(){ fmt.Printf("%T %T %v\n", G[int]{}.M(), G[string]{}.M(), G[int]{}.M() == G[int]{}.M()) }
