package pa

import "fmt"

//llgo:union
type U struct {
	I int32
	D float64
	B [3]byte
}

var Global = U{D: 2.5}
var Table = [4]U{{I: 1}, {D: 1}, {B: [3]byte{1, 2, 3}}, {}}

func (u U) Lo() int32       { return u.I }
func (u *U) SetD(d float64) { u.D = d }
func (u U) String() string  { return fmt.Sprintf("U<%#x>", uint64(u.I)) }

type Wrap struct {
	Tag byte
	U
	Tail byte
}

func Make(d float64) U { return U{D: d} }

type Plain = struct {
	I int32
	D float64
	B [3]byte
}

func MakePlain() Plain { return Plain{I: 1, D: 2, B: [3]byte{3, 4, 5}} }

// Other union with same fields but different package
type Lo interface{ Lo() int32 }
