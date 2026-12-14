//go:build llgo && amd64 && linux

package cunion

import (
	"math"
	"strings"
	"testing"
)

// Probe: fields outside the union keep Go equality in a struct holding a union.
func TestProbeOuterFieldsKeepGoEquality(t *testing.T) {
	var u Value
	u.I = OpaqueI32(7)
	nanF := math.NaN()
	k1 := floatKey{nanF, u}
	if any(k1) == any(k1) {
		t.Error("floatKey with NaN outer float: any(k) == any(k), want false")
	}
	m := map[floatKey]int{}
	m[k1], m[k1] = 1, 2
	if len(m) != 2 {
		t.Errorf("floatKey NaN outer: len(m) = %d, want 2", len(m))
	}
	pz, nz := floatKey{OpaqueF64(0), u}, floatKey{math.Copysign(0, -1), u}
	if any(pz) != any(nz) {
		t.Error("floatKey +0 vs -0 outer float: any differ, want equal")
	}
	if _, ok := map[floatKey]int{pz: 1}[nz]; !ok {
		t.Error("floatKey +0/-0: map lookup failed")
	}
	s := strings.Repeat("k", int(OpaqueI32(1)))
	if any(strKey{"k", u}) != any(strKey{s, u}) {
		t.Error("strKey: equal strings with different backing compare unequal through any")
	}
	if _, ok := map[strKey]int{{"k", u}: 1}[strKey{s, u}]; !ok {
		t.Error("strKey: map lookup with equal string, different backing failed")
	}
}
