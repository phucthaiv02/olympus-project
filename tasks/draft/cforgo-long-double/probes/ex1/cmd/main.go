package main
import ("fmt"; "ex1/demo")
func main(){
  f := demo.FlagsMake(5, -3, 1, 100)
  fmt.Println(f.D)
  v := demo.ValueFromInt(42)
  fmt.Println(demo.ValueGetInt(v))
}
