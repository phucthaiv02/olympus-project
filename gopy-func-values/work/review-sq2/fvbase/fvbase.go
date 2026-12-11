// Package fvbase has only constructs the base commit already binds: callbacks as arguments.
package fvbase

type Pt struct{ X int }
type PtFn func(p *Pt) int
type StrFn func(s string, b bool, f float64, u uint) string

func Sum(f func(int) int, n int) int {
	t := 0
	for i := 0; i < n; i++ {
		t += f(i)
	}
	return t
}
func ApplyPt(f PtFn) int        { return f(&Pt{X: 42}) }
func ApplyStr(f StrFn) string   { return f("a", true, 1.5, 7) }
func Plain(x int) int           { return x + 1 }
func Apply(f func(int) int, x int) int { return f(x) }
