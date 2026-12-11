package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/xgo-dev/llgo/_probe/review4/fmtp/dep"
)

//llgo:union
type L struct {
	I int32
	F float32
	B [4]uint8
}

type K struct {
	A byte
	U L
}

func main() {
	u := dep.MakeU()
	r := dep.MakeR()
	fmt.Println(u)
	fmt.Println(r)
	fmt.Printf("%v %+v\n", u, r)
	fmt.Fprintln(os.Stdout, r, u)
	l := L{F: 1}
	fmt.Println(l, K{A: 1, U: l})
	m := map[L]int{{I: 2}: 1, {I: 1}: 2}
	fmt.Println(m)
	bs, err := json.Marshal(K{A: 1, U: l})
	fmt.Println(string(bs), err)
	var k K
	err = json.Unmarshal([]byte(`{"A":3,"U":{"I":5}}`), &k)
	fmt.Println(k.A, k.U.I, k.U.B, err)
}
