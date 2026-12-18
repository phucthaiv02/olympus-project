package main
import "fmt"
type W int
func (w W) String() string { return fmt.Sprint("W", int(w)) }
func Embed[T fmt.Stringer](t T) any { type E struct{ W; X T }; return E{W(1), t} }
func main(){ e := Embed[W](W(4)); fmt.Printf("%T %v\n", e, e); _, ok := e.(fmt.Stringer); fmt.Println(ok) }
