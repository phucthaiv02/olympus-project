package sub

// Op is a func type from another package.
type Op func(a, b int) int

// Name is a method of Op.
func (o Op) Name() string { return "op" }

// Add returns an Op.
func Add() Op { return func(a, b int) int { return a + b } }
