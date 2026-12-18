package main
import "fmt"
func Rec[T any](v T) any { type Node struct { V T; Next *Node }; n := &Node{V: v}; n.Next = &Node{V: v}; return n }
func main(){ fmt.Printf("%T %T\n", Rec[int](5), Rec("x")) }
