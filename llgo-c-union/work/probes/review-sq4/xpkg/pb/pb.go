package pb

//llgo:union
type U struct {
	I int32
	D float64
	B [3]byte
}

type S struct {
	I int32
	D float64
	B [3]byte
}

func MakeU() U { var u U; u.I = 5; return u }
func MakeS() S { return S{I: 5, D: 6, B: [3]byte{7, 8, 9}} }
func AnyU() any { var u U; u.D = 1; return u }
func AnyAnon() any {
	return struct {
		I int32
		D float64
		B [3]byte
	}{1, 2, [3]byte{3, 4, 5}}
}
