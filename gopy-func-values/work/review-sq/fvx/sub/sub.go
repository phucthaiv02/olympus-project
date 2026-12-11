// Package sub defines func types used by package fvx.
package sub

// Cb is a named func type in another package.
type Cb func(x int) int

// Scale returns f scaled by k.
func (f Cb) Scale(k, x int) int { return k * f(x) }

// Make returns a Cb adding k.
func Make(k int) Cb { return func(x int) int { return x + k } }

// Run calls f(x).
func Run(f Cb, x int) int { return f(x) }

var keptCb Cb

// KeepCb keeps f.
func KeepCb(f Cb) { keptCb = f }

// GetCb returns the kept f.
func GetCb() Cb { return keptCb }
