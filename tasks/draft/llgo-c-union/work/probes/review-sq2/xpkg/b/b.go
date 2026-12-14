package b

import "unsafe"

//llgo:union
type U struct {
	F [3]float32
	I int32
}

type S struct {
	K int8
	U U
	Z int8
}

const SizeU = unsafe.Sizeof(U{})

var G = S{K: 1, U: U{I: -1}, Z: 2}

func Make(f float32) S { var s S; s.U.F[1] = f; s.Z = 9; return s }
