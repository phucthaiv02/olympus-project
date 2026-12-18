#ifndef DEMO_H
#define DEMO_H
typedef long double real_t;
typedef struct { int n; long double x; long double arr[3]; real_t r; } ld_t;
typedef long double (*ld_cb)(long double x, ld_t *p);
long double ld_half(long double x);
real_t ld_twice(real_t x);
ld_t ld_make(long double x);
long double ld_get(ld_t *p);
void ld_scale(long double *xs, int n, long double k);
long double ld_call(ld_cb cb, long double x);
#endif
