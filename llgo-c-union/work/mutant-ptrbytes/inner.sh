set -u; cd /app && git config --global --add safe.directory /app
git apply /patches/test.patch || exit 97
git apply /patches/solution.patch || exit 98
python3 - <<'PY' || exit 96
p='ssa/abi/type.go'
s=open(p).read()
old='''			for _, f := range fields {
				bytes = max(bytes, b.PtrBytes(f.Type()))
			}
			return bytes'''
assert s.count(old)==1
s=s.replace(old,'''			return 0 // MUTANT: union metadata is pointer-free''')
open(p,'w').write(s)
PY
ulimit -s unlimited
chmod +x test.sh; ./test.sh --output_path /out/mut.xml new
