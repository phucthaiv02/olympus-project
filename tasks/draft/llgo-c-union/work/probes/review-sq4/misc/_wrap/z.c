#include <stdint.h>
typedef union { char c; int64_t x[0]; } UZ;
typedef struct { union { float f; int32_t i; } u; int32_t z[0]; } SZ;
uint64_t uz_size(void) { return sizeof(UZ) * 100 + _Alignof(UZ); }
uint64_t sz_size(void) { return sizeof(SZ); }
int64_t sumv(int n, UZ *p) { int64_t s = 0; for (int i = 0; i < n; i++) s += p[i].c; return s; }
