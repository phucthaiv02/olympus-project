set -e
rm -rf /src-rev2 && cp -a /src /src-rev2
cd /src-rev2
# M2: revert the cheap-mismatch hunk in runtime structequal (union fields compared member by member there).
python3 - <<'PY'
p='runtime/internal/runtime/alg.go'
s=open(p).read()
old='''		if t.TFlag&abi.TFlagRegularMemory != 0 {
			// Regular memory compares equal exactly when its bytes do. This
			// is also how C unions (//llgo:union) compare: their overlapping
			// members must not be compared one by one.
			return !memequal(p, q, t.Size_)
		}
'''
assert old in s
s=s.replace(old,'',1)
open(p,'w').write(s)
PY
git diff runtime/internal/runtime/alg.go > /tmp/m2.diff || true
mkdir -p /tmp/bin-rev2 && go build -o /tmp/bin-rev2/llgo ./cmd/llgo
LLGO_ROOT=/src-rev2 XDG_CACHE_HOME=/tmp/llcache-rev2 PATH=/tmp/bin-rev2:$PATH llgo test -count=1 ./test/cunion_4f7a 2>&1 | tail -60
