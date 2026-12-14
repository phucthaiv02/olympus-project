set -e
cd /src-rev
cd / && rm -rf /src-rev && cp -a /src /src-rev && cd /src-rev
# M1b: a struct without padding that holds a union (or array of unions) as a direct field is compared
# and hashed as raw bytes, including its string/float/interface/complex fields.
python3 - <<'PY'
p='ssa/abi/type.go'
s=open(p).read()
old='''				if f.Name() == "_" || !b.IsRegularMemory(f.Type()) || b.ispaddedfield(t, i, f, end, offsets) {'''
new='''				if f.Name() == "_" || !(b.IsRegularMemory(f.Type()) || b.ContainsUnion(t)) || b.ispaddedfield(t, i, f, end, offsets) { // MUTANT M1c'''
assert old in s
s=s.replace(old,new,1)
s+='''
// ContainsUnion (MUTANT M1c) reports whether t is a union or has a union / array-of-union field.
func (b *Builder) ContainsUnion(t types.Type) bool {
	switch t := types.Unalias(t).Underlying().(type) {
	case *types.Struct:
		if b.IsUnion != nil && b.IsUnion(t) {
			return true
		}
		for i := 0; i < t.NumFields(); i++ {
			ft := types.Unalias(t.Field(i).Type()).Underlying()
			if a, ok := ft.(*types.Array); ok {
				ft = types.Unalias(a.Elem()).Underlying()
			}
			if st, ok := ft.(*types.Struct); ok && b.IsUnion != nil && b.IsUnion(st) {
				return true
			}
		}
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
git diff ssa/abi/type.go ssa/abitype.go > /tmp/m1c.diff || true
go build -o /tmp/bin-rev/llgo ./cmd/llgo
LLGO_ROOT=/src-rev XDG_CACHE_HOME=/tmp/llcache-rev PATH=/tmp/bin-rev:$PATH llgo test -count=1 ./test/cunion_4f7a 2>&1 | tail -60
