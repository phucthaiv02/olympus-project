// Package fvx: func types a Python callable can't be made from on every backend.
// Go func values of these types must still pass everywhere (description).
package fvx

import "errors"

type Pt struct{ X int }
type ErrFn func(int) (int, error)
type StrFn func(string) string
type VarFn func(...int) int
type PtRet func() *Pt
type Meta func(f StrFn) string

func (f StrFn) Shout(s string) string { return f(s) + "!" }

func GetErr() ErrFn {
	return func(x int) (int, error) {
		if x < 0 {
			return 0, errors.New("neg")
		}
		return 2 * x, nil
	}
}
func GetStr() StrFn   { return func(s string) string { return "<" + s + ">" } }
func GetVar() VarFn   { return func(xs ...int) int { return len(xs) } }
func GetPtRet() PtRet { return func() *Pt { return &Pt{X: 9} } }
func GetMeta() Meta   { return func(f StrFn) string { return f("m") } }

func ApplyErr(f ErrFn, x int) (int, error) { return f(x) }
func ApplyStr(f StrFn) string              { return f("s") }
func ApplyVar(f VarFn) int                 { return f(1, 2, 3) }
func ApplyPtRet(f PtRet) int               { return f().X }

type Holder struct{ S StrFn }

func NewHolder() *Holder        { return &Holder{} }
func (h *Holder) Call() string  { if h.S == nil { return "nil" }; return h.S("h") }
func (h *Holder) Set(f StrFn)   { h.S = f }

var VS StrFn

func CallVS() string { if VS == nil { return "nil" }; return VS("v") }
