package main
import "fmt"
func F[T any]() any { type A = []T; type B []T; return []any{A{}, B{}} }
func main(){ fmt.Printf("%T\n", F[int]()) ; for _, v := range F[int]().([]any) { fmt.Printf("%T ", v) }; fmt.Println() }
