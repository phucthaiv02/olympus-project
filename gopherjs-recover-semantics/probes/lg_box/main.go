package main
import ("fmt";"reflect")
func Make[T any](v T) any { type Box struct{ V T }; return Box{v} }
func main(){ a,b,c := Make[int](1), Make[string]("s"), Make[int](1)
fmt.Println(a == c, reflect.TypeOf(a) == reflect.TypeOf(b)); fmt.Printf("%T %T %v %+v\n", a, b, a, b)
m := map[any]int{a:1, b:2, c:3}; fmt.Println(len(m)) }
