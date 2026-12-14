#include <stdint.h>
#include <string.h>
#include <stdbool.h>
#include <complex.h>
typedef union { uint8_t b[3]; } U1;            /* size 3 align 1 */
typedef union { int16_t s; uint8_t b[5]; } U2;  /* size 6 align 2 */
typedef union { float _Complex c; int32_t i; } U3; /* size 8 align 4 */
typedef union { bool b; float f; } U4;          /* size 4 align 4 */
typedef union { float f[3]; int32_t i; } U5;    /* 12 align 4 */
typedef union { double d; float f[2]; } U6;     /* 8 align 8 SSE */
typedef union { struct { float a; double d; } s; int64_t l; } U7; /* 16 */
typedef union { double d[3]; } U8;              /* 24 memory */
typedef struct { uint8_t c; U2 u; uint8_t t; } S2; /* 10 align 2 */
typedef struct { float x; U6 u; } S6;            /* 16 */
typedef struct { int8_t c; U1 u; int16_t s; } S1;  /* 6 */
typedef struct { float a; U4 u; float b; float c; } S4; /* 16 */
typedef struct { U3 u; float f; } S3;             /* 12 align 4 */

static uint32_t h(const void *p, int n) { const uint8_t *b = p; uint32_t x = 2166136261u; for (int i = 0; i < n; i++) { x ^= b[i]; x *= 16777619u; } return x; }
uint32_t hU1(U1 u) { return h(&u, sizeof u); }
uint32_t hU2(U2 u) { return h(&u, sizeof u); }
uint32_t hU3(U3 u) { return h(&u, sizeof u); }
uint32_t hU4(U4 u) { return h(&u, sizeof u); }
uint32_t hU5(U5 u) { return h(&u, sizeof u); }
uint32_t hU6(U6 u) { return h(&u, sizeof u); }
uint32_t hU7(U7 u) { return h(&u, sizeof u); }
uint32_t hU8(U8 u) { return h(&u, sizeof u); }
uint32_t hS2(S2 s) { return h(&s.c, 1) ^ h(&s.u, sizeof s.u) ^ h(&s.t, 1); }
uint32_t hS6(S6 s) { return h(&s, sizeof s); }
uint32_t hS1(S1 s) { return h(&s.c,1) ^ h(&s.u, 3) ^ h(&s.s, 2); }
uint32_t hS4(S4 s) { return h(&s, sizeof s); }
uint32_t hS3(S3 s) { return h(&s, sizeof s); }
/* mixed args: many floats to push into registers / stack */
double mix(double a, U6 u, float b, U4 v, U3 w, U2 x, U1 y, double c) { return a + u.d + b + v.f + crealf(w.c) + cimagf(w.c) + x.s + y.b[2] + c; }
U1 rU1(int k) { U1 u; u.b[0]=k; u.b[1]=k+1; u.b[2]=k+2; return u; }
U2 rU2(int k) { U2 u; memset(&u,0,sizeof u); u.b[0]=k; u.b[4]=k+4; return u; }
U3 rU3(float r, float i) { U3 u; u.c = r + i*I; return u; }
U4 rU4(float f) { U4 u; u.f = f; return u; }
U5 rU5(float a) { U5 u; u.f[0]=a; u.f[1]=a+1; u.f[2]=a+2; return u; }
U6 rU6(float a) { U6 u; u.f[0]=a; u.f[1]=a*2; return u; }
U7 rU7(double d) { U7 u; u.s.a = 1.5f; u.s.d = d; return u; }
U8 rU8(double d) { U8 u; u.d[0]=d; u.d[1]=d+1; u.d[2]=d+2; return u; }
S2 rS2(int k) { S2 s; memset(&s,0,sizeof s); s.c=k; s.u.b[4]=k+1; s.t=k+2; return s; }
S6 rS6(float x, double d) { S6 s; s.x=x; s.u.d=d; return s; }
S1 rS1(int k) { S1 s; memset(&s,0,sizeof s); s.c=k; s.u.b[2]=k+1; s.s=k+2; return s; }
S4 rS4(float k) { S4 s; s.a=k; s.u.f=k+1; s.b=k+2; s.c=k+3; return s; }
S3 rS3(float k) { S3 s; s.u.c = k + (k+1)*I; s.f = k+2; return s; }
