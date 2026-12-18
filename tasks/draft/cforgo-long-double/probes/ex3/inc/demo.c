#include "demo.h"
long double ld_half(long double x){return x/2;}
real_t ld_twice(real_t x){return x*2;}
ld_t ld_make(long double x){ld_t t; t.n=3; t.x=x; for(int i=0;i<3;i++) t.arr[i]=x*i; t.r=x/3; return t;}
long double ld_get(ld_t *p){return p->x + p->arr[2] + p->r;}
void ld_scale(long double *xs, int n, long double k){for(int i=0;i<n;i++) xs[i]*=k;}
long double ld_call(ld_cb cb, long double x){ld_t t = ld_make(x); return cb(x, &t);}
