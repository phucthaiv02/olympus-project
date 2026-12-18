package main
import "fmt"
func F[T any]() any { type E struct{ v T }; ch := make(chan [2]E, 1); ch <- [2]E{}; return <-ch }
func main(){ fmt.Printf("%T %T\n", F[int](), F[bool]()) ; fmt.Println(F[int]() == F[int]())}
