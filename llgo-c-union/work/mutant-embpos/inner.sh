set -u; cd /app && git config --global --add safe.directory /app
git apply /patches/test.patch || exit 97
git apply /patches/solution.patch || exit 98
python3 - <<'PY' || exit 96
p='cl/union.go'
s=open(p).read()
old='positions = append(positions, embeddedStructFieldPos(field.Type))'
assert s.count(old)==1
s=s.replace(old,'positions = append(positions, field.Type.Pos()) // MUTANT: position of the type expression')
open(p,'w').write(s)
PY
ulimit -s unlimited
chmod +x test.sh; ./test.sh --output_path /out/mut.xml new
