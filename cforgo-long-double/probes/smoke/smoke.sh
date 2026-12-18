#!/bin/bash
set -u
t(){ date +%s.%N; }; d(){ awk "BEGIN{printf \"%.1f\", $2-$1}"; }
cd /app
echo "== go/gcc"; go version; gcc --version | head -1; command -v c-for-go
echo "== existing tests (offline)"; S=$(t); go test ./... 2>&1 | tail -6; echo "go test: $(d $S $(t))s"
for ex in ex1 ex3; do
  rm -rf /tmp/$ex && cp -r /src/$ex /tmp/$ex && rm -rf /tmp/$ex/demo
done
# ex1 without bit-fields (baseline header that c-for-go handles)
sed -i "/a : 3\|b : 5\|c : 1/d" /tmp/ex1/inc/demo.h
sed -i "s/f.a + f.b + f.c + //; s/f.a=a; f.b=b; f.c=c; //" /tmp/ex1/inc/demo.c
for k in 1 2; do
  echo "// round $k" >> /app/generator/gen_bindings.go
  S=$(t); go build -o /tmp/cfg . ; B=$(t)
  cd /tmp/ex1 && rm -rf demo && /tmp/cfg -out . demo.yml >/dev/null 2>&1; cp inc/demo.c demo/demo_impl.c; sed -i "s#\"demo.h\"#\"../inc/demo.h\"#" demo/demo_impl.c; G=$(t)
  go build -o /tmp/ex1bin ./cmd 2>&1 | head -5; R=$(t); /tmp/ex1bin | tr '\n' ' '; E=$(t)
  echo; echo "round $k: build-tool $(d $S $B)s gen $(d $B $G)s cgo-build $(d $G $R)s run $(d $R $E)s total $(d $S $E)s"
  cd /app
done
git -C /app checkout -q generator/gen_bindings.go
echo "== long double header (current behaviour)"
cd /tmp/ex3 && /tmp/cfg -out . demo.yml >/dev/null 2>&1; cp inc/demo.c demo/demo_impl.c; sed -i "s#\"demo.h\"#\"../inc/demo.h\"#" demo/demo_impl.c; go build ./demo 2>&1 | head -3
echo "== C oracle (gcc)"
cat > /tmp/o.c <<'C'
#include <stdio.h>
#include <stddef.h>
typedef struct { int n; long double x; } sample_t;
typedef struct { sample_t s; int k; } outer_t;
long double ld_half(long double x){return x/2;}
int main(){ printf("%g %zu %zu %zu %zu\n", (double)ld_half(3), sizeof(sample_t), offsetof(sample_t,x), sizeof(outer_t), offsetof(outer_t,k)); return 0; }
C
gcc -O0 -o /tmp/o /tmp/o.c && /tmp/o
