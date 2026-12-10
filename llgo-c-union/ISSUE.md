# Support C unions as Go struct types (`//llgo:union`)

(Local issue, written for this task; not posted to GitHub.)

I am binding a C library whose API passes a small tagged value by value:

```c
typedef union { int32_t i; double d; char *p; } Value;
typedef struct { int32_t kind; Value v; } Item;

double  value_as_double(Value v);   // reads v.d
Value   value_from_double(double d);
Item    item_make(int32_t kind, double d);
```

Today LLGo has no way to say "these fields overlap". The options I have:

- Write the union as a Go struct: every field gets its own offset, so `Item`
  is 24 bytes instead of 16 and `v` is at the wrong place.
- Use a byte or word carrier (what llcppg generates, `_xgo_union [1]uint64`,
  goplus/llcppg#764) and reach members with `(*float64)(unsafe.Pointer(&u))`.
  Size and alignment can be made right, but the calling convention is decided
  by the carrier's element type, not by the members. For example
  `union { double d; float f[2]; }` is passed in an SSE register by clang on
  x86-64, while a `[1]uint64` or `[8]byte` carrier goes in an integer
  register, so the C side reads garbage. llcppg #1123 B6 shows exactly this: a
  `union { struct Floats a, b; }` carrier `[1]uint64` passes size/align checks
  but returns `(3,5)` instead of `(4,7)` on arm64. A pointer kept only in a
  `[N]byte` carrier is also invisible to the collector, because the carrier
  type has no pointers and is allocated as no-scan memory.

## What I would like

```go
//llgo:union
type Value struct {
	I int32
	D float64
	P *byte
}
```

All fields start at offset 0 and share storage, exactly like the C union.
Size is the largest member rounded up to the largest member alignment; the
type can be embedded in structs and arrays, passed to and returned from C
functions declared with `//go:linkname`, used as a map key, through
reflection, in generics, and with local type declarations, and it must give
the same results as the C program compiled with clang.

Expected (linux/amd64, same as clang):

```go
unsafe.Sizeof(Value{})        // 8
unsafe.Offsetof(Item{}.V)     // 8, Sizeof(Item{}) == 16
var v Value; v.D = 1.5
value_as_double(v)            // 1.5
```

Current: the directive is ignored, `Sizeof(Value{})` is 24, and the C side
reads garbage.

## Why it fits the project

- `//llgo:cdecl`, `//llgo:stdcall` and (proposal #2954, accepted) `//llgo:link`
  / `//llgo:align` already attach C semantics to Go type declarations; draft
  #2937 adds `//llgo:packed` / `//llgo:pack N` in the same position.
- #2982 (accepted) explicitly lists "C unions" as something `structs.HostLayout`
  does not provide, and llcppg #764 / #1123 B6 / #1033 §6 show the carrier
  representation cannot express every target's calling convention.
- `doc/Type-Mapping-between-C-and-Go.md` maps every C type except unions.

Equality: C has no `==` for unions. Two values compare equal exactly when all
their bytes are equal (for `==` and map keys), which is what a carrier would
also do.
