state=closed reason=completed closed=2026-09-22T07:25:32Z author=xushiwei
## Summary

Go has no union type, so llcppg needs a convention for turning a C/C++ `union` into something an LLGo program can declare, embed in other structs, pass to C functions, and read or write member by member.

This proposal builds on the [Virtual Fields](https://github.com/goplus/xgo/issues/2860) proposal. Union members are exposed as **virtual fields** in the *reference form*, so XGo code reads and writes them with the same syntax the C source uses: `v.i = 42`, `echo v.f`.

Throughout this document:

- `U` is a C/C++ union type.
- `X` is the Go type llcppg generates for `U`. It is named by the same rules llcppg uses for structs (typedef name or tag name, after prefix trimming), except for tagless inline unions, which are named as described in section 5.
- `foo` is the C name of a member of `U`, and `T` is the Go type llcppg generates for that member's C type, exactly as it would for a struct field of the same C type.

The proposal has two parts:

1. `X` is a struct that owns a block of storage with the same size and alignment as `U`.
2. For every accessible member `foo` of `U`, llcppg generates a reference-form virtual-field method

   ```go
   func (*X) XGof_ref_foo() *T
   ```

   that returns a pointer to that member inside the storage of the receiver. With this method in place, the member is an ordinary-looking field:

   ```go
   var v Value
   v.i = 42          // write the int member
   echo v.i          // read it back
   ```

Plain Go code and other tools see only the method, and use it directly:

```go
*v.XGof_ref_i() = 42
```

This proposal defines no new language rules. It only decides what llcppg generates for a union, and relies on the compiler's virtual-field lowering for the rest.

## Motivation

A union binding has to get three things right:

- **Size and alignment.** `X` must have exactly the size and alignment of `U`. Otherwise structs that contain it, arrays of it, and functions that take it by value all break.
- **Member access.** Users must be able to reach every member with its proper Go type, without writing `unsafe.Pointer` casts at every call site, and ideally with the same spelling the C code uses (`v.i`, not `v.GetI()` or `*v.I()`).
- **ABI.** Passing a union by value to a C function must follow the C calling convention, which on some targets depends on whether the union's scalars are floating-point or integer.

A plain `[N]byte` blob solves only the first point, and only when the alignment happens to be 1. The design below covers all three.

Union members are the textbook case for the reference form of virtual fields: every member really lives at an addressable location (offset 0 of the union, or a fixed offset inside an unnamed struct member), so handing out a pointer is both cheap and exact. Bit-fields, which have no address, are the case for the getter/setter form and are handled by the companion bit-field proposal.

## Design

### 1. Go representation

`X` is a struct with a single unexported field named `_xgo_union`. Its type is an array chosen so that the size and alignment of `X` equal those of `U`:

```c
typedef union {
    int            i;
    double         d;
    char          *s;
    unsigned char  raw[8];
} Value;
```

```go
type Value struct {
	_xgo_union [1]uint64 // size 8, alignment 8
}
```

The array type is decided in three steps.

**Step 1: the element width `W`.** Let `A` be the alignment of `U` in bytes and `S` its size in bytes, both as reported by libclang for the target. Since a C union's size is always a multiple of its alignment, `S / A` is a whole number. If `A` is 1, 2, 4 or 8, the element width is `A` bytes and the array length is `S / A`.

**Step 2: integer or floating-point elements.** Flatten every member of `U` into its scalar leaves (arrays contribute their element type, nested structs and unions contribute their own leaves). If every leaf is a floating-point type of the same width `A` (so `float` with `A = 4`, or `double` with `A = 8`), the elements are `float32` or `float64`. Otherwise they are `uint8`, `uint16`, `uint32` or `uint64`. This matters only for by-value passing: on ABIs that classify aggregates by their scalars, a union of doubles is passed differently from a union that also contains an integer, and the storage type has to reproduce that.

**Step 3: unions that cannot be represented exactly.**

- If `A` is larger than 8 (for example a `long double` or `__int128` member), no Go scalar has that alignment. llcppg emits `[S/8]uint64`, which preserves the size but lowers the alignment to 8, and prints a warning. Such a union must not be relied on where its full alignment matters.
- If `S` is 0 (an empty GNU-extension union) or `U` is only forward-declared, it is treated as opaque (see section 7).

Consequences and guarantees:

- Because `X` has the same size and alignment as `U`, a parent struct containing `X` keeps the layout of the C parent, provided the struct conversion is layout-faithful for its other fields.
- The zero value of `X` is valid. Users create unions with `var v Value` or `Value{}`.
- Packed unions come out naturally as `[S]uint8`.

### 2. Member access through virtual fields

For each accessible direct member `foo` of `U`, llcppg generates one reference-form virtual-field method:

```go
func (p *X) XGof_ref_foo() *T
```

For `Value` above:

```go
func (p *Value) XGof_ref_i() *c.Int     { return (*c.Int)(unsafe.Pointer(p)) }
func (p *Value) XGof_ref_d() *c.Double  { return (*c.Double)(unsafe.Pointer(p)) }
func (p *Value) XGof_ref_s() **c.Char   { return (**c.Char)(unsafe.Pointer(p)) }
func (p *Value) XGof_ref_raw() *[8]byte { return (*[8]byte)(unsafe.Pointer(p)) }
```

Client code in XGo then reads like the C source:

```go
var v Value
v.i = 0x3f800000
echo v.d              // reinterprets the same storage as a double
v.d = 3.14
v.raw[3] = 0xff       // array members can be indexed directly
v.i++                 // compound assignment and ++/-- work as for any field
p := &v.d             // *c.Double pointing into v's storage
```

Each form is lowered by the compiler as described in the Virtual Fields proposal, so the generated Go stays plain Go:

| Source | Lowered to |
|---|---|
| `v.d` (read) | `*v.XGof_ref_d()` |
| `v.d = x` | `*v.XGof_ref_d() = x` |
| `v.d op= x`, `v.d++` | `*v.XGof_ref_d() op= x` |
| `&v.d` | `v.XGof_ref_d()` |

**Why the pointer conversion is valid.** Every direct member of a C union lives at offset 0. The alignment of `U` is the largest alignment among its members, and its size is the largest member size rounded up to that alignment. Hence the storage of `X` is large enough for every member and aligned at least as strictly as any of them, so `(*T)(unsafe.Pointer(p))` is always a properly aligned pointer to a `T` inside the storage.

**Semantics.**

- The pointer returned by the accessor, and therefore `&v.d`, aliases the storage of the receiver. It is not a copy, and it is valid as long as the receiver is.
- Reading a member other than the one last written is type punning, exactly as in C. There is no tag checking.
- The receiver is a pointer, so the union must be addressable, following the usual rule for virtual fields with pointer receivers. `ValueFromInt(7).i` does not compile because a function result is not addressable. Assign the result to a variable first:

  ```go
  v := ValueFromInt(7)
  echo v.i
  ```

- Accessors are ordinary Go code. They carry no `llgo:link` directive and involve no C call.
- Each accessor's doc comment carries the original C member declaration.

**What a virtual field is not.** Members of a union are not real struct fields. They cannot be used as keys in a struct literal (`Value{i: 1}` is an error; write `var v Value; v.i = 1`), and they are invisible to `reflect` and to encoders that walk struct fields, which see only the unexported `_xgo_union` storage. Code that must set a union in a single expression can go through a small helper function that takes the value and assigns the member.

**Plain Go and other tools.** Because the accessors are exported methods, Go code that does not go through the XGo compiler calls them directly:

```go
*v.XGof_ref_d() = 3.14
v.XGof_ref_raw()[3] = 0xff
```

### 3. Naming rules

Accessor names are deliberately mechanical, so a reader can go from a C member to its Go virtual field, and back, without knowing any llcppg configuration:

- **The C member name is kept verbatim.** There is no PascalCase conversion and no `trimPrefixes` handling. A member named `value_string` becomes the virtual field `value_string`, backed by `XGof_ref_value_string`. The field name is everything after `XGof_ref_`, as the Virtual Fields proposal defines it.
- **The form is always the reference form.** The first segment after `XGof_` decides the form, so a member whose name happens to start with `get_`, `set_` or `ref_` (say `get_count`) yields `XGof_ref_get_count` and causes no ambiguity.
- **Members named like language keywords.** A member called `type` or `func` still gets the method `XGof_ref_type` or `XGof_ref_func`, but `v.type` is not valid syntax. Such members are reached by calling the method directly: `*v.XGof_ref_type() = 1`. llcppg does not rename them, so the mapping stays reversible.
- **`XGof_` is a reserved namespace.** Methods llcppg derives from C functions never start with `XGof_` or `XGo_`, so accessors cannot collide with them. C forbids duplicate member names within a union, so accessors cannot collide with each other either.
- **The name is exported.** It begins with an uppercase `X`, so the virtual fields are accessible from other packages whatever the case of the member name.
- **Same namespace as fields and methods.** A virtual field takes part in selector resolution together with real fields and methods. The only real field of `X` is `_xgo_union`, and methods llcppg derives from C functions are PascalCase, so a clash needs a C member whose name equals such a method (for example a member `Reset` next to a converted function that becomes `Reset`). In that case `v.Reset` is an ambiguity error at the use site. llcppg still generates the accessor, prints a warning, and the member stays reachable through `v.XGof_ref_Reset()`.
- **It pairs with the storage field.** The field is `_xgo_union` and the methods are `XGof_ref_<member>`, in line with other `xgo`-prefixed helpers llcppg generates, such as `XGo_vptr()` for C++ virtual tables.

### 4. Unions used inside structs

A union-typed field in a struct keeps its position and has type `X`:

```c
typedef struct {
    int   kind;
    Value val;
} Variant;
```

```go
type Variant struct {
	Kind c.Int
	Val  Value
}
```

```go
var v Variant
v.Kind = 1
v.Val.d = 2.5
```

### 5. Nested and anonymous declarations

Go methods cannot be attached to an anonymous struct type, so a union declared inline without a tag must become a named Go type. This is called hoisting.

**Which unions are hoisted.** Only tagless unions declared inline as a member type are hoisted. An inline union that has a tag (`union Tag { ... } u;`) is a named union in C, so it is converted like any other named union, under its tag name, and the field simply has type `X`.

**Naming of hoisted unions.** Every hoisted union is named `_llcppg_union_<order>`:

- `<order>` is a counter for the whole generated Go package. It starts at 0 and is written in decimal.
- Numbers are assigned in the order llcppg reaches the declarations while converting the headers: headers in the order they are processed, declarations in source order within a header. A hoisted union nested inside another hoisted union is numbered after its enclosing union.
- Only hoisted unions consume numbers. Named unions keep their ordinary names.
- The `_llcppg_` prefix is reserved for llcppg-generated names.
- The name is unexported. Code outside the generated package cannot name the type, but it can reach it through the enclosing struct and use its virtual fields, because the `XGof_` methods are exported. Numbers may shift when headers change, which is harmless because nothing outside the package can depend on the name.

There are three cases.

**5.1 Tagless union with a field name.** The field keeps its converted name and has the hoisted type:

```c
typedef struct {
    int family;
    union {
        unsigned char v4[4];
        unsigned char v6[16];
    } addr;
} IPAddr;
```

```go
type IPAddr struct {
	Family c.Int
	Addr   _llcppg_union_0
}

type _llcppg_union_0 struct {
	_xgo_union [16]uint8
}

func (p *_llcppg_union_0) XGof_ref_v4() *[4]byte  { return (*[4]byte)(unsafe.Pointer(p)) }
func (p *_llcppg_union_0) XGof_ref_v6() *[16]byte { return (*[16]byte)(unsafe.Pointer(p)) }
```

Usage:

```go
var a IPAddr
a.Family = 2
a.Addr.v4[0] = 127
```

**5.2 C11 anonymous union in a struct (no field name).** In C the members are reached directly on the struct, as `r.fd`. The hoisted type is embedded in the parent. Virtual fields are promoted through embedded structs like ordinary members, following Go's depth rules, so `r.fd` works on the parent, exactly as in C. Promotion works even though the embedded type is unexported, because the `XGof_` methods are exported.

```c
typedef struct {
    int kind;
    union {
        int   fd;
        void *handle;
    };
} Resource;
```

```go
type Resource struct {
	Kind c.Int
	_llcppg_union_1
}

type _llcppg_union_1 struct {
	_xgo_union [1]uint64
}

func (p *_llcppg_union_1) XGof_ref_fd() *c.Int         { return (*c.Int)(unsafe.Pointer(p)) }
func (p *_llcppg_union_1) XGof_ref_handle() *c.Pointer { return (*c.Pointer)(unsafe.Pointer(p)) }
```

Usage:

```go
var r Resource
r.Kind = 1
r.fd = 3
echo r.fd
```

The numbers 0 and 1 in these two examples assume that `IPAddr` and `Resource` are the first two declarations in the package that contain a tagless union.

This case requires the struct generator to emit an embedded field. If it cannot, the fallback is to keep a named unexported field and generate forwarding reference-form accessors on the parent with the same names, for example `func (p *Resource) XGof_ref_fd() *c.Int`, which delegates to the hoisted union. Client code is unchanged.

**5.3 Unnamed struct or union inside a union.** The members of an unnamed struct member are members of `U` in C. They get virtual fields on `X` too, at the byte offset of the enclosing unnamed member (from libclang). For a direct member the offset is 0 and the body is the plain conversion shown above. For a promoted member it uses `unsafe.Add`:

```c
typedef union {
    struct { int lo; int hi; };
    long long whole;
} Wide;
```

```go
type Wide struct {
	_xgo_union [1]uint64
}

func (p *Wide) XGof_ref_lo() *c.Int         { return (*c.Int)(unsafe.Pointer(p)) }
func (p *Wide) XGof_ref_hi() *c.Int         { return (*c.Int)(unsafe.Add(unsafe.Pointer(p), 4)) }
func (p *Wide) XGof_ref_whole() *c.LongLong { return (*c.LongLong)(unsafe.Pointer(p)) }
```

```go
var w Wide
w.whole = 0x0000000200000001
echo w.lo, w.hi       // 1 2 on a little-endian target
```

No Go type is generated for the unnamed struct itself. A named struct-typed member of a union (`struct { int a; int b; } pair;`) is an ordinary direct member: its struct type is hoisted by llcppg's existing handling of nested structs, which this proposal does not change, and `XGof_ref_pair` returns a pointer to that type, so `w.pair.a = 1` works.

### 6. Members without accessors

Two kinds of members get no reference-form accessor. Each is reported by a comment in the generated file, and neither affects the size or alignment of `X`, which come from `U`:

- Bit-field members. They have no addressable Go form, so the reference form cannot express them. They belong to the companion bit-field proposal, which uses the getter/setter form of virtual fields.
- Members whose C type llcppg cannot convert.

### 7. Opaque unions

A union that is only forward-declared, has size 0, or is used only through pointers is treated like an opaque struct: an empty Go struct type with no accessors. `union Value *` maps to `*Value` in function signatures, as for structs.

### 8. C++ notes

- `union` and `typedef union` follow the same rules in C++ mode. A tagless union declared in class scope is hoisted and named as in section 5. A tagged union declared in class scope follows llcppg's existing handling of nested class-scope types.
- Member functions declared inside a C++ union are handled the same way as for other classes and do not affect layout.
- A union whose members have non-trivial constructors or destructors still gets a correct layout and accessors, but constructing and destroying those members remains the user's responsibility. The generated doc comment on `X` says so.

## Assumptions

The design depends on the following. Each should be checked before implementation.

1. libclang reports the size, alignment, and (for promoted members) field offsets for the target being generated.
2. When LLGo passes a Go struct by value to a C function, it lowers it according to the platform C ABI, based on the struct's field types. The integer-versus-floating-point storage rule in section 1 relies on this.
3. LLGo targets are 64-bit, where the Go alignment of `uintN` and `floatN` equals their width.
4. LLGo's garbage collector scans memory conservatively, so a pointer stored in an integer-typed storage array (for example a `char *` member) is still seen as a pointer. Union bindings are not intended for a toolchain with a precise collector.
5. The XGo compiler implements the Virtual Fields proposal, at least the reference form and promotion through embedded structs. Without it, the generated bindings remain valid Go and every member is reached by calling its `XGof_ref_` method.

## Complete example

C header:

```c
typedef union {
    int            i;
    double         d;
    char          *s;
    unsigned char  raw[8];
} Value;

typedef struct {
    int   kind;
    Value val;
} Variant;

void variant_print(const Variant *v);
Value value_from_int(int i);
```

Generated Go (abridged):

```go
type Value struct {
	_xgo_union [1]uint64
}

func (p *Value) XGof_ref_i() *c.Int     { return (*c.Int)(unsafe.Pointer(p)) }
func (p *Value) XGof_ref_d() *c.Double  { return (*c.Double)(unsafe.Pointer(p)) }
func (p *Value) XGof_ref_s() **c.Char   { return (**c.Char)(unsafe.Pointer(p)) }
func (p *Value) XGof_ref_raw() *[8]byte { return (*[8]byte)(unsafe.Pointer(p)) }

type Variant struct {
	Kind c.Int
	Val  Value
}

//go:linkname VariantPrint C.variant_print
func VariantPrint(v *Variant)

//go:linkname ValueFromInt C.value_from_int
func ValueFromInt(i c.Int) Value
```

User code:

```go
v := ValueFromInt(7)
echo v.i              // 7
v.d = 1.5             // reuses the same storage

var x Variant
x.Kind = 2
x.Val.s = c.Str("hello")
VariantPrint(&x)
```

## Open questions

1. **Bit-fields inside unions.** Union members that are bit-fields have no reference-form accessor. The companion bit-field proposal should say whether such members are exposed through the getter/setter form on the union type, using the offset of the enclosing unnamed member where there is one.
2. **Members named like keywords.** Members such as `type` or `func` keep their exact C name and are reachable only through an explicit `XGof_ref_type()` call. If this turns out to be common in real headers, the language could offer an escape for keyword selectors, but that is a language question and not part of this proposal.
3. **By-value ABI coverage.** Assumption 2 should be confirmed with by-value pass and return tests on each supported target, for at least an all-`double` union, an all-`float` union, and a mixed union.

