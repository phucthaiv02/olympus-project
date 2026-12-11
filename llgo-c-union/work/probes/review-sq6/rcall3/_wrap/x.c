#include <stdint.h>
static uint64_t h(const void *p, unsigned n){const uint8_t*b=p;uint64_t x=1469598103934665603ULL;for(unsigned i=0;i<n;i++){x^=b[i];x*=1099511628211ULL;}return x;}
typedef union { float f[3]; int32_t i; } U12;
typedef struct { int32_t i; float f[2]; } P12;   /* plain struct with the same classification */
typedef union { double d[3]; int64_t i; } U24;
typedef union { uint8_t b[3]; uint8_t c; } U1;
uint64_t H[16];
uint64_t getH(int i){ return H[i]; }
#define R7(T) void r7##T(T a,T b,T c,T d,T e,T f,T g){T v[7]={a,b,c,d,e,f,g};for(int k=0;k<7;k++)H[k]=h(&v[k],sizeof(T));}
R7(U12) R7(P12)
void r6U12tail(U12 a,U12 b,U12 c,U12 d,U12 e,U12 f,U24 m,U1 o){U12 v[6]={a,b,c,d,e,f};for(int k=0;k<6;k++)H[k]=h(&v[k],12);H[6]=h(&m,24);H[7]=h(&o,3);}
void rtail(U24 m,U1 o){H[0]=h(&m,24);H[1]=h(&o,3);}
void r7U12U1(U12 a,U12 b,U12 c,U12 d,U12 e,U12 f,U12 g,U1 o){U12 v[7]={a,b,c,d,e,f,g};for(int k=0;k<7;k++)H[k]=h(&v[k],12);H[7]=h(&o,3);}
void r7U12U24(U12 a,U12 b,U12 c,U12 d,U12 e,U12 f,U12 g,U24 m){U12 v[7]={a,b,c,d,e,f,g};for(int k=0;k<7;k++)H[k]=h(&v[k],12);H[7]=h(&m,24);}
void r7P12U1(P12 a,P12 b,P12 c,P12 d,P12 e,P12 f,P12 g,U1 o){P12 v[7]={a,b,c,d,e,f,g};for(int k=0;k<7;k++)H[k]=h(&v[k],12);H[7]=h(&o,3);}
/* 6 ints then one U12: INT part has no GPR left, whole union goes to stack while XMMs are free */
void r6iU12(int64_t a,int64_t b,int64_t c,int64_t d,int64_t e,int64_t f,U12 u,double z){H[0]=h(&u,12);H[1]=(uint64_t)z;}
void r6iP12(int64_t a,int64_t b,int64_t c,int64_t d,int64_t e,int64_t f,P12 u,double z){H[0]=h(&u,12);H[1]=(uint64_t)z;}
