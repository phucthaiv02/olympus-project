package dep

import "fmt"

//llgo:union
type U struct {
	I int32
	D float64
	B [3]byte
}

type R struct {
	C byte
	U U
	T byte
}

// Big is deliberately large so it is not an inline candidate.
func Big(n int) R {
	var r R
	r.C = byte(n)
	for i := 0; i < n; i++ {
		switch i % 7 {
		case 0:
			r.U.I += int32(i)
		case 1:
			r.U.B[0]++
		case 2:
			r.T++
		case 3:
			fmt.Sprint(i, r.C)
		case 4:
			r.U.B[1] += byte(i)
		case 5:
			r.U.B[2] ^= byte(i)
		default:
			r.C += 3
		}
	}
	for i := 0; i < n; i++ {
		if i%3 == 0 {
			r.T ^= byte(i)
		} else if i%5 == 0 {
			r.C ^= byte(i * 3)
		} else {
			fmt.Sprint(r.T, i)
		}
	}
	return r
}
