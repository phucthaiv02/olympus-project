#include <stdint.h>
#include <string.h>
typedef struct { int32_t i; float f[2]; } P12;
typedef struct { int32_t i; float f; } P8;     /* INT only, one eightbyte */
typedef struct { int64_t i; double f; } P16;   /* INT + SSE, 16 bytes, no tail */
uint8_t B[7][16];
uint8_t getB(int a, int i){ return B[a][i]; }
void r7P12(P12 a,P12 b,P12 c,P12 d,P12 e,P12 f,P12 g){P12 v[7]={a,b,c,d,e,f,g};for(int k=0;k<7;k++)memcpy(B[k],&v[k],12);}
void r7P16(P16 a,P16 b,P16 c,P16 d,P16 e,P16 f,P16 g){P16 v[7]={a,b,c,d,e,f,g};for(int k=0;k<7;k++)memcpy(B[k],&v[k],16);}
void r6P16(P16 a,P16 b,P16 c,P16 d,P16 e,P16 f){P16 v[6]={a,b,c,d,e,f};for(int k=0;k<6;k++)memcpy(B[k],&v[k],16);}
void r7P8(P8 a,P8 b,P8 c,P8 d,P8 e,P8 f,P8 g){P8 v[7]={a,b,c,d,e,f,g};for(int k=0;k<7;k++)memcpy(B[k],&v[k],8);}
/* 9 doubles-only structs exhaust xmm only */
typedef struct { double a, b; } D16;
void r5D16(D16 a,D16 b,D16 c,D16 d,D16 e){D16 v[5]={a,b,c,d,e};for(int k=0;k<5;k++)memcpy(B[k],&v[k],16);}
