#include "x.c"
#include <stdio.h>
#include <string.h>
static uint64_t cb(U12 a, U16m b, U24 c){ uint32_t ai; memcpy(&ai,&a,4); return (uint64_t)ai*1000003 + (uint64_t)(a.f[1]*100) + (uint64_t)(a.f[2]*10) + (uint64_t)(b.d[0]*100) + (uint64_t)(b.d[1]*10) + (uint64_t)(c.d[0]+c.d[1]*10+c.d[2]*100); }
static U16m cbr(U12 a){ U16m r; r.d[0]=a.f[0]+a.f[1]; r.d[1]=a.f[2]; return r; }
int main(void){ printf("apply %llu applyR %g\n",(unsigned long long)apply(cb,5), applyR(cbr)); return 0; }
