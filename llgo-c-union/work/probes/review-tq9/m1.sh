set -e
rm -rf /src-rev && cp -a /src /src-rev
cd /src-rev
# M1: any struct that holds a union (at any depth) is compared and hashed as raw bytes.
python3 - <<'PY'
p='ssa/abi/type.go'
s=open(p).read()
old='''			// Unions are compared and hashed as their bytes.
			return true
		}
'''
new=old+'''		if b.ContainsUnion(t) {
			return true // MUTANT M1
		}
'''
assert old in s
s=s.replace(old,new,1)
s+='''
// ContainsUnion (MUTANT M1) reports whether t holds a union at any depth.
func (b *Builder) ContainsUnion(t types.Type) bool {
	switch t := types.Unalias(t).Underlying().(type) {
	case *types.Struct:
		if b.IsUnion != nil && b.IsUnion(t) {
			return true
		}
		for i := 0; i < t.NumFields(); i++ {
			if b.ContainsUnion(t.Field(i).Type()) {
				return true
			}
		}
	case *types.Array:
		return b.ContainsUnion(t.Elem())
	}
	return false
}
'''
open(p,'w').write(s)
p='ssa/abitype.go'
s=open(p).read()
old='(prog.target.effectiveGOARCH() == "wasm" || prog.IsUnion(t)) && ab.IsRegularMemory(t)'
assert old in s
s=s.replace(old,'(prog.target.effectiveGOARCH() == "wasm" || prog.IsUnion(t) || ab.ContainsUnion(t)) && ab.IsRegularMemory(t)')
open(p,'w').write(s)
PY
git diff ssa/abi/type.go ssa/abitype.go > /tmp/m1.diff || true
mkdir -p /tmp/bin-rev && go build -o /tmp/bin-rev/llgo ./cmd/llgo
LLGO_ROOT=/src-rev XDG_CACHE_HOME=/tmp/llcache-rev PATH=/tmp/bin-rev:$PATH llgo test -count=1 ./test/cunion_4f7a 2>&1 | tail -60
