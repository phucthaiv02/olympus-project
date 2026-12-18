package main
import "fmt"
func Switch[T any](x any) string { type K struct{ v T }; switch x.(type) { case K: return "K" }; return "other" }
func Mk[T any]() any { type K struct{ v T }; return K{} }
func Mk2[T any]() any { type K struct{ v T }; return K{} }
func main(){ fmt.Println(Switch[int](Mk[int]()), Switch[int](Mk[string]()), Switch[int](Mk2[int]())) }
