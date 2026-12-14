package dep

//llgo:union
type U struct {
	i int32
	d float64
	b [2]uint16
}

type R struct {
	c byte
	u U
	t byte
}

func MakeU() U { var u U; u.d = 1; return u }
func MakeR() R { r := R{c: 1, t: 2}; r.u.i = 7; return r }
