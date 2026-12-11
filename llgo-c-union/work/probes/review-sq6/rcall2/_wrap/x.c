#include <stdint.h>
static uint64_t h(const void *p, unsigned n){const uint8_t*b=p;uint64_t x=1469598103934665603ULL;for(unsigned i=0;i<n;i++){x^=b[i];x*=1099511628211ULL;}return x;}
typedef union { double d[2]; float f[4]; } U16f;
typedef union { float f[2]; int64_t l; } U8m;
typedef union { float f[3]; int32_t i; } U12;
typedef union { double d[3]; int64_t i; } U24;
typedef union { int64_t *p; uintptr_t u; } UPI;
typedef union { uint8_t b[3]; uint8_t c; } U1;
/* 9 U16f = 18 SSE eightbytes: some must go on the stack */
uint64_t manyF(U16f a, U16f b, U16f c, U16f d, U16f e, U16f f, U16f g, U16f h_, U16f i, double z){
  U16f v[9]={a,b,c,d,e,f,g,h_,i}; uint64_t x=0; for(int k=0;k<9;k++) x=x*131+h(&v[k],16); return x+(uint64_t)z;}
/* 7 U8m (INTEGER) + int: exhausts 6 GPRs */
uint64_t manyI(U8m a, U8m b, U8m c, U8m d, U8m e, U8m f, U8m g, int32_t k){
  U8m v[7]={a,b,c,d,e,f,g}; uint64_t x=0; for(int j=0;j<7;j++) x=x*131+h(&v[j],8); return x+k;}
/* mixed: U12 (INT+SSE) many times */
uint64_t manyM(U12 a, U12 b, U12 c, U12 d, U12 e, U12 f, U12 g, U24 m, U1 o){
  U12 v[7]={a,b,c,d,e,f,g}; uint64_t x=0; for(int j=0;j<7;j++) x=x*131+h(&v[j],12); return x*7+h(&m,24)+h(&o,3);}
uint64_t cUPI(UPI u){ return *u.p; }
UPI rUPI(int64_t *p){ UPI u; u.p=p; return u; }
