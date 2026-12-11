#include <stdint.h>
typedef union { float f[3]; int32_t i; } U12;
typedef union { double d[2]; int32_t i; } U16m;
typedef union { double d[3]; int64_t i; } U24;
typedef uint64_t (*cb_t)(U12, U16m, U24);
uint64_t apply(cb_t f, int32_t k){ U12 a; U16m b; U24 c; a.f[0]=1.5f; a.f[1]=2.5f; a.f[2]=3.5f; b.d[0]=4.25; b.d[1]=5.5; c.d[0]=6; c.d[1]=7; c.d[2]=8; a.i += k; return f(a,b,c); }
typedef U16m (*cbr_t)(U12);
double applyR(cbr_t f){ U12 a; a.f[0]=1; a.f[1]=2; a.f[2]=3; U16m r = f(a); return r.d[0]*10 + r.d[1]; }
