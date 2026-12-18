package main
import "fmt"
func Named[T any]() any { type L int; return L(3) }
func main(){ n1, n2 := Named[int](), Named[bool](); fmt.Println("named", n1 == n2); fmt.Printf("%T %v %T\n", n1, n1, n2) }
