package main
import "fmt"
func F() any { type L struct{ x int }; return L{} }
func G() any { type L struct{ x int }; return L{} }
func main(){ fmt.Println(F() == G()); fmt.Printf("%T %T\n", F(), G()) }
