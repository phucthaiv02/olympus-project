package main
import ("fmt";"reflect")
func Closure[T any]() func() any { return func() any { type C struct{ Y T }; return C{} } }
func main(){ c1, c2 := Closure[int]()(), Closure[string]()(); fmt.Println(reflect.TypeOf(c1) == reflect.TypeOf(c2)); fmt.Printf("%T %T\n", c1, c2) }
