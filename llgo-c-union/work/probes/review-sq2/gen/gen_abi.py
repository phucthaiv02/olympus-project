# Generates the C ABI probe (Go + C) for unions and structs containing unions.
# Each type: (name, C body, Go body, skip ranges (padding), struct field names for offsetof)
import os, sys

T = [
 ("UIF",  "union { int32_t i; float f; }", "//llgo:union\ntype UIF struct { I int32; F float32 }", [], []),
 ("UFF",  "union { float f; float g; }", "//llgo:union\ntype UFF struct { F float32; G float32 }", [], []),
 ("UDF2", "union { double d; float f[2]; }", "//llgo:union\ntype UDF2 struct { D float64; F [2]float32 }", [], []),
 ("UF2L", "union { float f[2]; int64_t l; }", "//llgo:union\ntype UF2L struct { F [2]float32; L int64 }", [], []),
 ("UF3I", "union { float f[3]; int32_t i; }", "//llgo:union\ntype UF3I struct { F [3]float32; I int32 }", [], []),
 ("UF4",  "union { float f[4]; double d[2]; }", "//llgo:union\ntype UF4 struct { F [4]float32; D [2]float64 }", [], []),
 ("UF4I", "union { float f[4]; int32_t i; }", "//llgo:union\ntype UF4I struct { F [4]float32; I int32 }", [], []),
 ("UC3S", "union { uint8_t c[3]; uint16_t s; }", "//llgo:union\ntype UC3S struct { C [3]uint8; S uint16 }", [(3,4)], []),
 ("UC5",  "union { uint8_t c[5]; uint8_t b; }", "//llgo:union\ntype UC5 struct { C [5]uint8; B uint8 }", [], []),
 ("UC6S", "union { uint8_t c[6]; uint16_t s; }", "//llgo:union\ntype UC6S struct { C [6]uint8; S uint16 }", [], []),
 ("UCX",  "union { float _Complex c; double d; }", "//llgo:union\ntype UCX struct { C complex64; D float64 }", [], []),
 ("UC128","union { double _Complex z; int64_t i[2]; }", "//llgo:union\ntype UC128 struct { Z complex128; I [2]int64 }", [], []),
 ("UZF",  "union { double _Complex z; float f[4]; }", "//llgo:union\ntype UZF struct { Z complex128; F [4]float32 }", [], []),
 ("UBig", "union { int64_t a[3]; double d; }", "//llgo:union\ntype UBig struct { A [3]int64; D float64 }", [], []),
 ("UBF",  "union { _Bool b; float f; }", "//llgo:union\ntype UBF struct { B bool; F float32 }", [], []),
 ("UP",   "union { char *p; double d; }", "//llgo:union\ntype UP struct { P *byte; D float64 }", [], []),
 ("UNest","union { UFF inner; int32_t i; }", "//llgo:union\ntype UNest struct { Inner UFF; I int32 }", [], []),
 ("UNest2","union { UFF a; float b[1]; }", "//llgo:union\ntype UNest2 struct { A UFF; B [1]float32 }", [], []),
 ("UDI",  "union { double d; int32_t i; }", "//llgo:union\ntype UDI struct { D float64; I int32 }", [], []),
 ("USP",  "union { struct { float a; int32_t b; } s; float f[2]; }", "//llgo:union\ntype USP struct { S struct { A float32; B int32 }; F [2]float32 }", [], []),
 ("UFD16","union { struct { double d; float f; } s; float g[4]; }", "//llgo:union\ntype UFD16 struct { S struct { D float64; F float32 }; G [4]float32 }", [], []),
 ("UMix16","union { struct { int32_t a; float b; double c; } s; double d[2]; }", "//llgo:union\ntype UMix16 struct { S struct { A int32; B float32; C float64 }; D [2]float64 }", [], []),
 ("UFI8","union { float f; int8_t c[8]; }", "//llgo:union\ntype UFI8 struct { F float32; C [8]int8 }", [], []),
 ("UF12","union { float f[3]; }", "//llgo:union\ntype UF12 struct { F [3]float32 }", [], []),
 ("UF1D","union { struct { float a; float b; float c; } s; double d; }", "//llgo:union\ntype UF1D struct { S struct { A, B, C float32 }; D float64 }", [(12,16)], []),
 ("S1", "struct { int8_t a; int8_t b; UC3S u; float f; }", "type S1 struct { A, B int8; U UC3S; F float32 }", [(5,8)], ["a","b","u","f"]),
 ("S2", "struct { float a; UIF u; }", "type S2 struct { A float32; U UIF }", [], ["a","u"]),
 ("S3", "struct { float a; UFF u; double c; }", "type S3 struct { A float32; U UFF; C float64 }", [], ["a","u","c"]),
 ("S4", "struct { int32_t k; UF3I u; }", "type S4 struct { K int32; U UF3I }", [], ["k","u"]),
 ("S5", "struct { UFF u[2]; float x; }", "type S5 struct { U [2]UFF; X float32 }", [], ["u","x"]),
 ("S6", "struct { float a; UF2L u; }", "type S6 struct { A float32; U UF2L }", [(4,8)], ["a","u"]),
 ("S7", "struct { int16_t a; UC3S u; UC3S v; int16_t b; }", "type S7 struct { A int16; U, V UC3S; B int16 }", [(5,6),(9,10)], ["a","u","v","b"]),
 ("S8", "struct { UCX c; float f; }", "type S8 struct { C UCX; F float32 }", [(12,16)], ["c","f"]),
 ("S9", "struct { float a; UNest2 u; float b; }", "type S9 struct { A float32; U UNest2; B float32 }", [], ["a","u","b"]),
 ("S10","struct { uint8_t a; UC5 u; uint16_t s; }", "type S10 struct { A uint8; U UC5; S uint16 }", [], ["a","u","s"]),
 ("S11","struct { UBig u; int32_t x; }", "type S11 struct { U UBig; X int32 }", [(28,32)], ["u","x"]),
 ("S12","struct { float a; UFI8 u; }", "type S12 struct { A float32; U UFI8 }", [], ["a","u"]),
 ("S13","struct { float a; UF12 u; }", "type S13 struct { A float32; U UF12 }", [], ["a","u"]),
 ("S14","struct { UF1D u; }", "type S14 struct { U UF1D }", [(12,16)], ["u"]),
 ("S15","struct { int8_t a; UFF u; float b; }", "type S15 struct { A int8; U UFF; B float32 }", [(1,4)], ["a","u","b"]),
 ("S16","struct { float a; float b; float c; UFF u; }", "type S16 struct { A, B, C float32; U UFF }", [], ["a","b","c","u"]),
 ("S17","struct { double d; UF3I u; }", "type S17 struct { D float64; U UF3I }", [], ["d","u"]),
]

def gofield(f):
    return f[0].upper()+f[1:]

out = sys.argv[1]
os.makedirs(out+"/_wrap", exist_ok=True)
c = ["#include <stdint.h>", "#include <stddef.h>", "#include <string.h>", "#include <stdbool.h>",
     "static unsigned char buf[256];", "unsigned char *bufp(void) { return buf; }"]
for name, cb, gb, skip, flds in T:
    c.append(f"typedef {cb} {name};")
    c.append(f"void st_{name}({name} v) {{ memcpy(buf, &v, sizeof v); }}")
    c.append(f"{name} ld_{name}(void) {{ {name} v; memcpy(&v, buf, sizeof v); return v; }}")
    c.append(f"size_t sz_{name}(void) {{ return sizeof({name}); }}")
    c.append(f"size_t al_{name}(void) {{ return _Alignof({name}); }}")
    for f in flds:
        c.append(f"size_t off_{name}_{f}(void) {{ return offsetof({name}, {f}); }}")
# multi-arg register pressure
c.append("void st5_UF4(UF4 a, UF4 b, UF4 c, UF4 d, UF4 e) { memcpy(buf,&a,16); memcpy(buf+16,&b,16); memcpy(buf+32,&c,16); memcpy(buf+48,&d,16); memcpy(buf+64,&e,16); }")
c.append("void st4_UC128(UC128 a, UC128 b, UC128 c, UC128 d) { memcpy(buf,&a,16); memcpy(buf+16,&b,16); memcpy(buf+32,&c,16); memcpy(buf+48,&d,16); }")
c.append("void stmix(int8_t x, UIF a, double y, S3 b, UF3I c, float z, S6 d, UC3S e) { buf[0]=x; memcpy(buf+1,&a,4); memcpy(buf+5,&y,8); memcpy(buf+13,&b,16); memcpy(buf+29,&c,12); memcpy(buf+41,&z,4); memcpy(buf+45,&d,16); memcpy(buf+61,&e,3); }")
open(out+"/_wrap/abi.c","w").write("\n".join(c)+"\n")

g = ["package main", "", "import (", '\t"fmt"', '\t"reflect"', '\t"unsafe"', ")", "",
     'const LLGoFiles = "_wrap/abi.c"', "",
     "//go:linkname bufp C.bufp", "func bufp() *[256]byte", "",
     "var gobuf [256]byte", "var fails int", "",
     "func bytesOf[T any](p *T) []byte { return unsafe.Slice((*byte)(unsafe.Pointer(p)), unsafe.Sizeof(*p)) }",
     "func fill(b []byte, seed int) { for i := range b { b[i] = byte(seed + i*37 + 11) } }",
     """func check(what string, got, want []byte, skip [][2]int) {
	for i := range want {
		pad := false
		for _, s := range skip {
			if i >= s[0] && i < s[1] {
				pad = true
			}
		}
		if !pad && got[i] != want[i] {
			fails++
			fmt.Printf("FAIL %s: byte %d got %#x want %#x\\n  got  % x\\n  want % x\\n", what, i, got[i], want[i], got[:len(want)], want)
			return
		}
	}
}
func eqn(what string, got, want uintptr) {
	if got != want {
		fails++
		fmt.Printf("FAIL %s: got %d want %d (clang)\\n", what, got, want)
	}
}
"""]
for name, cb, gb, skip, flds in T:
    g.append(gb)
    g.append(f"//go:linkname st_{name} C.st_{name}\nfunc st_{name}(v {name})")
    g.append(f"//go:linkname ld_{name} C.ld_{name}\nfunc ld_{name}() {name}")
    g.append(f"//go:linkname sz_{name} C.sz_{name}\nfunc sz_{name}() uintptr")
    g.append(f"//go:linkname al_{name} C.al_{name}\nfunc al_{name}() uintptr")
    for f in flds:
        g.append(f"//go:linkname off_{name}_{f} C.off_{name}_{f}\nfunc off_{name}_{f}() uintptr")
    g.append(f"func goSt_{name}(v {name}) {{ copy(gobuf[:], bytesOf(&v)) }}")
    g.append(f"func goLd_{name}() {name} {{ var v {name}; copy(bytesOf(&v), gobuf[:]); return v }}")
    sk = "[][2]int{" + ",".join(f"{{{a},{b}}}" for a,b in skip) + "}"
    body = [f"func test_{name}(seed int) {{",
            f"\tskip := {sk}",
            f"\tvar x {name}",
            f"\teqn(\"sizeof {name}\", unsafe.Sizeof(x), sz_{name}())",
            f"\teqn(\"alignof {name}\", unsafe.Alignof(x), al_{name}())",
            f"\teqn(\"reflect size {name}\", reflect.TypeOf(x).Size(), sz_{name}())"]
    for f in flds:
        body.append(f"\teqn(\"offsetof {name}.{f}\", unsafe.Offsetof(x.{gofield(f)}), off_{name}_{f}())")
        body.append(f"\t{{ sf, _ := reflect.TypeOf(x).FieldByName(\"{gofield(f)}\"); eqn(\"reflect offset {name}.{f}\", sf.Offset, off_{name}_{f}()) }}")
    body += [
     "\twant := make([]byte, unsafe.Sizeof(x))",
     "\tfill(want, seed); fill(bytesOf(&x), seed)",
     f"\tst_{name}(x); check(\"C arg {name}\", bufp()[:], want, skip)",
     "\tfill(want, seed+1); fill(bufp()[:len(want)], seed+1)",
     f"\ty := ld_{name}(); check(\"C ret {name}\", bytesOf(&y), want, skip)",
     "\tfill(want, seed+2); fill(bytesOf(&x), seed+2)",
     f"\treflect.ValueOf(st_{name}).Call([]reflect.Value{{reflect.ValueOf(x)}}); check(\"reflect.Call C arg {name}\", bufp()[:], want, skip)",
     "\tfill(want, seed+3); fill(bufp()[:len(want)], seed+3)",
     f"\tr := reflect.ValueOf(ld_{name}).Call(nil)[0].Interface().({name}); check(\"reflect.Call C ret {name}\", bytesOf(&r), want, skip)",
     "\tfill(want, seed+4); fill(bytesOf(&x), seed+4)",
     f"\treflect.ValueOf(goSt_{name}).Call([]reflect.Value{{reflect.ValueOf(x)}}); check(\"reflect.Call Go arg {name}\", gobuf[:], want, skip)",
     "\tfill(want, seed+5); fill(gobuf[:len(want)], seed+5)",
     f"\tr2 := reflect.ValueOf(goLd_{name}).Call(nil)[0].Interface().({name}); check(\"reflect.Call Go ret {name}\", bytesOf(&r2), want, skip)",
     "}"]
    g += body
g.append("//go:linkname st5_UF4 C.st5_UF4\nfunc st5_UF4(a, b, c, d, e UF4)")
g.append("//go:linkname st4_UC128 C.st4_UC128\nfunc st4_UC128(a, b, c, d UC128)")
g.append("//go:linkname stmix C.stmix\nfunc stmix(x int8, a UIF, y float64, b S3, c UF3I, z float32, d S6, e UC3S)")
g.append("""func testMulti() {
	var a [5]UF4
	want := make([]byte, 80)
	fill(want, 3)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&a)), 80), want)
	st5_UF4(a[0], a[1], a[2], a[3], a[4]); check("C 5xUF4 args", bufp()[:], want, nil)
	reflect.ValueOf(st5_UF4).Call([]reflect.Value{reflect.ValueOf(a[0]), reflect.ValueOf(a[1]), reflect.ValueOf(a[2]), reflect.ValueOf(a[3]), reflect.ValueOf(a[4])}); check("reflect C 5xUF4 args", bufp()[:], want, nil)
	var b [4]UC128
	want = make([]byte, 64)
	fill(want, 5)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&b)), 64), want)
	st4_UC128(b[0], b[1], b[2], b[3]); check("C 4xUC128 args", bufp()[:], want, nil)
	var ua UIF; var sb S3; var uc UF3I; var sd S6; var ue UC3S
	fill(bytesOf(&ua), 1); fill(bytesOf(&sb), 2); fill(bytesOf(&uc), 3); fill(bytesOf(&sd), 4); fill(bytesOf(&ue), 5)
	y := 2.5
	var z float32 = 7.25
	want = make([]byte, 64)
	want[0] = 0x7f
	copy(want[1:], bytesOf(&ua)); copy(want[5:], bytesOf(&y)); copy(want[13:], bytesOf(&sb)); copy(want[29:], bytesOf(&uc)); copy(want[41:], bytesOf(&z)); copy(want[45:], bytesOf(&sd)); copy(want[61:], bytesOf(&ue)[:3])
	skip := [][2]int{{45 + 4, 45 + 8}}
	stmix(0x7f, ua, y, sb, uc, z, sd, ue); check("C mixed args", bufp()[:], want, skip)
	reflect.ValueOf(stmix).Call([]reflect.Value{reflect.ValueOf(int8(0x7f)), reflect.ValueOf(ua), reflect.ValueOf(y), reflect.ValueOf(sb), reflect.ValueOf(uc), reflect.ValueOf(z), reflect.ValueOf(sd), reflect.ValueOf(ue)}); check("reflect C mixed args", bufp()[:], want, skip)
}""")
g.append("func main() {")
for i, t in enumerate(T):
    g.append(f"\ttest_{t[0]}({i*13+1})")
g.append("\ttestMulti()")
g.append('\tfmt.Println("abi done, fails =", fails)')
g.append("}")
open(out+"/main.go","w").write("\n".join(g)+"\n")
