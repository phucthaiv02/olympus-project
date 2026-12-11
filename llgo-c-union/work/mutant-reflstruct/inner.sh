set -u; cd /app && git config --global --add safe.directory /app
git apply /patches/test.patch || exit 97
git apply /patches/solution.patch || exit 98
python3 - <<'PY' || exit 96
p='runtime/internal/lib/reflect/call_bridge_ffi.go'
s=open(p).read()
old='leaves = appendUnionLeaves(leaves, f.Typ, off+f.Offset)'
assert s.count(old)==1
s=s.replace(old,'leaves = appendUnionLeaves(leaves, f.Typ, off) // MUTANT: fields of a struct member at the member offset')
open(p,'w').write(s)
PY
ulimit -s unlimited
chmod +x test.sh; ./test.sh --output_path /out/mut.xml new
