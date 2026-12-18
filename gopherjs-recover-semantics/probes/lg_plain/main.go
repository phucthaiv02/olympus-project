package main
import ("fmt";"reflect")
func MakeNoT[T any]() any { type Plain struct{ X int }; return Plain{1} }
func main(){ p1, p2 := MakeNoT[int](), MakeNoT[string]()
fmt.Println("plain", reflect.TypeOf(p1) == reflect.TypeOf(p2), p1 == p2); fmt.Printf("%T %T\n", p1, p2)
m := map[any]int{p1:1, p2:2}; fmt.Println(len(m)); fmt.Println(reflect.TypeOf(p1).Name(), reflect.TypeOf(p1).String()) }
