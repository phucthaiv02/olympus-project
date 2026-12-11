set -u; cd /app && git config --global --add safe.directory /app
git apply /patches/test.patch || exit 97
git apply /patches/solution.patch || exit 98
python3 - <<'PY' || exit 96
p='ssa/union.go'
s=open(p).read()
old='''	case *types.Struct:
		fields := structFieldList(u)
		offsets := sizes.Offsetsof(fields)'''
assert s.count(old)==1
s=s.replace(old,'''	case *types.Struct:
		if true { // MUTANT: a struct member is integer storage
			break
		}
		fields := structFieldList(u)
		offsets := sizes.Offsetsof(fields)''')
open(p,'w').write(s)
PY
ulimit -s unlimited
chmod +x test.sh; ./test.sh --output_path /out/mut.xml new
