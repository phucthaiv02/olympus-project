import sys, os
out = sys.argv[1]
# name, C typedef, Go typedef, has C (bool)
T = [
 ("U1",  "typedef union { uint8_t b[3]; uint8_t c; } U1;", "//llgo:union\ntype U1 struct{ B [3]uint8; C uint8 }"),
 ("U2",  "typedef union { int16_t s; uint8_t b[5]; } U2;", "//llgo:union\ntype U2 struct{ S int16; B [5]uint8 }"),
 ("U2b", "typedef union { uint8_t b[7]; int16_t s; } U2b;", "//llgo:union\ntype U2b struct{ B [7]uint8; S int16 }"),
 ("UF4", "typedef union { float f; float g; } UF4;", "//llgo:union\ntype UF4 struct{ F float32; G float32 }"),
 ("U4m", "typedef union { float f; int32_t i; } U4m;", "//llgo:union\ntype U4m struct{ F float32; I int32 }"),
 ("U8m", "typedef union { float f[2]; int64_t l; } U8m;", "//llgo:union\ntype U8m struct{ F [2]float32; L int64 }"),
 ("U8f", "typedef union { double d; float f[2]; } U8f;", "//llgo:union\ntype U8f struct{ D float64; F [2]float32 }"),
 ("U12", "typedef union { float f[3]; int32_t i; } U12;", "//llgo:union\ntype U12 struct{ F [3]float32; I int32 }"),
 ("U16f","typedef union { double d[2]; float f[4]; } U16f;", "//llgo:union\ntype U16f struct{ D [2]float64; F [4]float32 }"),
 ("U16m","typedef union { double d[2]; int32_t i; } U16m;", "//llgo:union\ntype U16m struct{ D [2]float64; I int32 }"),
 ("U24", "typedef union { double d[3]; int64_t i; } U24;", "//llgo:union\ntype U24 struct{ D [3]float64; I int64 }"),
 ("UST", "typedef union { struct { float a; int32_t b; } s; double d; } UST;", "//llgo:union\ntype UST struct{ S struct{ A float32; B int32 }; D float64 }"),
 ("UN",  "typedef union { UF4 u; int8_t i; } UN;", "//llgo:union\ntype UN struct{ U UF4; I int8 }"),
 ("UC",  "typedef union { float _Complex c; double d; } UC;", "//llgo:union\ntype UC struct{ C complex64; D float64 }"),
 ("S1",  "typedef struct { int8_t c; U1 u; int8_t d; } S1;", "type S1 struct{ C int8; U U1; D int8 }"),
 ("S2",  "typedef struct { int16_t c; U2 u; } S2;", "type S2 struct{ C int16; U U2 }"),
 ("S4",  "typedef struct { float a; UF4 u; float b; float c; } S4;", "type S4 struct{ A float32; U UF4; B, C float32 }"),
 ("S4d", "typedef struct { int32_t a; UF4 u; double d; } S4d;", "type S4d struct{ A int32; U UF4; D float64 }"),
 ("S12", "typedef struct { float a[3]; UF4 u; } S12;", "type S12 struct{ A [3]float32; U UF4 }"),
 ("S12m","typedef struct { float a[3]; U4m u; } S12m;", "type S12m struct{ A [3]float32; U U4m }"),
 ("S8u", "typedef struct { float a; float b; U8f u; } S8u;", "type S8u struct{ A, B float32; U U8f }"),
 ("S24", "typedef struct { U16f u; float f; int32_t i; } S24;", "type S24 struct{ U U16f; F float32; I int32 }"),
 ("SA",  "typedef struct { UF4 u[2]; U2 v[1]; int16_t w; } SA;", "type SA struct{ U [2]UF4; V [1]U2; W int16 }"),
]
GOONLY = [("A2", "type A2 = [2]UF4"), ("A3", "type A3 = [3]U2"), ("A1", "type A1 = [1]U16m")]

c = ["#include <stdint.h>", "#include <string.h>", "#include <stdio.h>",
     "static uint64_t h(const void *p, unsigned n){const uint8_t*b=p;uint64_t x=1469598103934665603ULL;for(unsigned i=0;i<n;i++){x^=b[i];x*=1099511628211ULL;}return x;}",
     "static void fill(void *p, unsigned n, uint8_t s){uint8_t*b=p;for(unsigned i=0;i<n;i++)b[i]=(uint8_t)(s+i*7);}"]
for n, cd, gd in T:
    c.append(cd)
    c.append(f"uint64_t c{n}({n} a){{return h(&a,sizeof a);}}")
    c.append(f"{n} r{n}(uint8_t s){{{n} a; fill(&a,sizeof a,s); return a;}}")
    c.append(f"uint64_t c2{n}(double x, {n} a, int32_t k, {n} b){{return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}}")
    c.append(f"unsigned s{n}(void){{return sizeof({n})*100+_Alignof({n});}}")
open(os.path.join(out, "_wrap", "x.c"), "w").write("\n".join(c) + "\n")
# C reference main
ref = ['#include "x.c"', "int main(void){"]
for n, _, _ in T:
    ref.append(f'  {{ {n} a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\\n", "{n}", s{n}(), (unsigned long long)c{n}(a), (unsigned long long)c2{n}(1.5,a,7,b)); }}')
ref.append("return 0;}")
os.makedirs(os.path.join(out, "_ref"), exist_ok=True)
open(os.path.join(out, "_ref", "ref.c"), "w").write("\n".join(ref) + "\n")

g = ['package main', '', 'import (', '\t"fmt"', '\t"reflect"', '\t"unsafe"', ')', '', 'const LLGoFiles = "_wrap/x.c"', '',
 'func hb[T any](p *T) uint64 { b := unsafe.Slice((*uint8)(unsafe.Pointer(p)), unsafe.Sizeof(*p)); x := uint64(1469598103934665603); for _, c := range b { x ^= uint64(c); x *= 1099511628211 }; return x }',
 'func fill[T any](p *T, s uint8) { b := unsafe.Slice((*uint8)(unsafe.Pointer(p)), unsafe.Sizeof(*p)); for i := range b { b[i] = s + uint8(i*7) } }',
 'func mk[T any](s uint8) T { var a T; fill(&a, s); return a }',
 'var bad int',
 'func eq(name, what string, got, want uint64) { if got != want { bad++; fmt.Println("MISMATCH", name, what, got, want) } }',
 '']
for n, cd, gd in T:
    g.append(gd)
    g.append(f"//go:linkname c{n} C.c{n}\nfunc c{n}({n}) uint64")
    g.append(f"//go:linkname r{n} C.r{n}\nfunc r{n}(uint8) {n}")
    g.append(f"//go:linkname c2{n} C.c2{n}\nfunc c2{n}(float64, {n}, int32, {n}) uint64")
    g.append(f"func g{n}(a {n}) uint64 {{ return hb(&a) }}")
    g.append(f"func q{n}(s uint8) {n} {{ return mk[{n}](s) }}")
    g.append(f"func g2{n}(x float64, a {n}, k int32, b {n}) uint64 {{ return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }}")
for n, gd in GOONLY:
    g.append(gd)
    g.append(f"func g{n}(a {n}) uint64 {{ return hb(&a) }}")
    g.append(f"func q{n}(s uint8) {n} {{ return mk[{n}](s) }}")
    g.append(f"func g2{n}(x float64, a {n}, k int32, b {n}) uint64 {{ return hb(&a)*31 + hb(&b) + uint64(x*4) + uint64(k) }}")
g.append("func V(x any) reflect.Value { return reflect.ValueOf(x) }")
g.append("func main() {")
for n, _, _ in T + [(a, None, None) for a, _ in GOONLY]:
    isC = n not in [a for a, _ in GOONLY]
    g.append(f"\t{{ a, b := mk[{n}](3), mk[{n}](11); w := hb(&a); w2 := hb(&a)*31 + hb(&b) + 6 + 7")
    g.append(f'\t\tfmt.Println("{n}", "size", unsafe.Sizeof(a)*100+unsafe.Alignof(a), "want", w, "want2", w2)')
    g.append(f'\t\teq("{n}", "go direct", g{n}(a), w); eq("{n}", "go reflect", V(g{n}).Call([]reflect.Value{{V(a)}})[0].Uint(), w)')
    g.append(f'\t\teq("{n}", "go2 direct", g2{n}(1.5, a, 7, b), w2); eq("{n}", "go2 reflect", V(g2{n}).Call([]reflect.Value{{V(1.5), V(a), V(int32(7)), V(b)}})[0].Uint(), w2)')
    g.append(f'\t\tr := q{n}(3); eq("{n}", "go ret direct", hb(&r), w); rr := V(q{n}).Call([]reflect.Value{{V(uint8(3))}})[0].Interface().({n}); eq("{n}", "go ret reflect", hb(&rr), w)')
    if isC:
        g.append(f'\t\teq("{n}", "C direct", c{n}(a), w); eq("{n}", "C reflect", V(c{n}).Call([]reflect.Value{{V(a)}})[0].Uint(), w)')
        g.append(f'\t\teq("{n}", "C2 direct", c2{n}(1.5, a, 7, b), w2); eq("{n}", "C2 reflect", V(c2{n}).Call([]reflect.Value{{V(1.5), V(a), V(int32(7)), V(b)}})[0].Uint(), w2)')
        g.append(f'\t\tcr := r{n}(3); eq("{n}", "C ret direct", hb(&cr), w); crr := V(r{n}).Call([]reflect.Value{{V(uint8(3))}})[0].Interface().({n}); eq("{n}", "C ret reflect", hb(&crr), w)')
    # MakeFunc of func(float64, T, int32, T) uint64 and func(uint8) T
    g.append(f'\t\tvar mf func(float64, {n}, int32, {n}) uint64; V(&mf).Elem().Set(reflect.MakeFunc(V(mf).Type(), func(in []reflect.Value) []reflect.Value {{ x, y := in[1].Interface().({n}), in[3].Interface().({n}); return []reflect.Value{{V(hb(&x)*31 + hb(&y) + uint64(in[0].Float()*4) + uint64(in[2].Int()))}} }}))')
    g.append(f'\t\teq("{n}", "makefunc args", mf(1.5, a, 7, b), w2)')
    g.append(f'\t\tvar mr func(uint8) {n}; V(&mr).Elem().Set(reflect.MakeFunc(V(mr).Type(), func(in []reflect.Value) []reflect.Value {{ return []reflect.Value{{V(mk[{n}](uint8(in[0].Uint())))}} }}))')
    g.append(f'\t\tmrv := mr(3); eq("{n}", "makefunc ret", hb(&mrv), w)')
    g.append(f'\t\tmrr := V(mr).Call([]reflect.Value{{V(uint8(3))}})[0].Interface().({n}); eq("{n}", "reflect call of makefunc ret", hb(&mrr), w)')
    g.append(f'\t\teq("{n}", "reflect call of makefunc args", V(mf).Call([]reflect.Value{{V(1.5), V(a), V(int32(7)), V(b)}})[0].Uint(), w2)')
    g.append("\t}")
g.append('\tfmt.Println("bad", bad)')
g.append("}")
open(os.path.join(out, "main.go"), "w").write("\n".join(g) + "\n")
