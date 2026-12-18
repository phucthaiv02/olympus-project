#ifndef DEMO_H
#define DEMO_H
#include <stdint.h>
#include <stdbool.h>
#include <complex.h>
typedef struct { float complex z; double complex w; double complex arr[3]; } cplx_t;
typedef void (*cplx_cb)(double complex z, cplx_t c, void *ud);
double complex c_mul(double complex a, double complex b);
float complex c_conj(float complex a);
cplx_t c_make(double re, double im);
void c_scale(double complex *zs, int n, double k);
double complex c_sum3(double complex zs[3]);
void c_call(cplx_cb cb, void *ud);
extern double complex g_unit;
typedef struct { int n; int (*fn)(int); int grid[2][3]; } fnp_t;
int fnp_apply(fnp_t *p, int x);
#endif
