#include <stdint.h>
union U6 { float f[3]; int32_t i; };
struct S13 { int32_t k; union U6 u; };
double sum13(struct S13 s) { return s.k*1000.0 + s.u.f[1]*10.0 + s.u.f[2]; }
struct S13 mk13(void) { struct S13 s; s.k = 7; s.u.f[0] = 0.5f; s.u.f[1] = 2; s.u.f[2] = 3; return s; }
union U14 { struct { float a; int32_t b; } s; float f[2]; };
struct S15 { float a; union U14 u; float b; };
double sum15(struct S15 s) { return s.a*1000.0 + s.u.s.a*100.0 + s.u.s.b*10.0 + s.b; }
struct S15 mk15(void) { struct S15 s; s.a = 1; s.u.s.a = 2; s.u.s.b = 3; s.b = 4; return s; }
/* union of two floats at offset 4 next to an int */
union UF { float f; uint32_t pad_never; };
union UFF { float f; float g; };
struct S16 { int32_t k; union UFF u; double d; };
double sum16(struct S16 s) { return s.k*100.0 + s.u.f*10.0 + s.d; }
struct S16 mk16(void) { struct S16 s; s.k = 5; s.u.f = 6; s.d = 7; return s; }
/* float-only struct with a float union at offset 4 */
struct S17 { float a; union UFF u; float b; float c; };
double sum17(struct S17 s) { return s.a*1000 + s.u.f*100 + s.b*10 + s.c; }
struct S17 mk17(void) { struct S17 s; s.a = 9; s.u.f = 8; s.b = 7; s.c = 6; return s; }
