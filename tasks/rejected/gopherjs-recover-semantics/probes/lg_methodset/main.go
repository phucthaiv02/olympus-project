package main
import "fmt"
type S[T any] struct{ v T }
func (s S[T]) String() string { return fmt.Sprint("S:", s.v) }
func F[T any](v T) any { type L struct{ S[T] }; return L{S[T]{v}} }
func main(){ x := F(3); fmt.Println(x); fmt.Printf("%T\n", x); _, ok := x.(fmt.Stringer); fmt.Println(ok) }
