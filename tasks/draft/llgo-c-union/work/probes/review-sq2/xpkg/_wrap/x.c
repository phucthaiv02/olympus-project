#include <stdint.h>
union U { float f[3]; int32_t i; };
struct S { int8_t k; union U u; int8_t z; };
double sumS(struct S s) { return s.k * 1000.0 + s.u.f[1] * 10.0 + s.z; }
struct S mkS(void) { struct S s = {0}; s.k = 3; s.u.f[2] = 4.5f; s.z = 5; return s; }
unsigned long szS(void) { return sizeof(struct S); }
