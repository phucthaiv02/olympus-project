#include "demo.h"
double complex g_unit = 1.0*I;
double complex c_mul(double complex a, double complex b){return a*b;}
float complex c_conj(float complex a){return conjf(a);}
cplx_t c_make(double re, double im){cplx_t c; c.z = re + im*I; c.w = c.z*2; for(int i=0;i<3;i++) c.arr[i]=c.w*i; return c;}
void c_scale(double complex *zs, int n, double k){for(int i=0;i<n;i++) zs[i]*=k;}
double complex c_sum3(double complex zs[3]){return zs[0]+zs[1]+zs[2];}
void c_call(cplx_cb cb, void *ud){cplx_t c = c_make(1,2); cb(3+4*I, c, ud);}
int fnp_apply(fnp_t *p, int x){return p->fn(x)+p->grid[1][2];}
