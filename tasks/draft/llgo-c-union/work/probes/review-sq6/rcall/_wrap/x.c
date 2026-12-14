#include <stdint.h>
#include <string.h>
#include <stdio.h>
static uint64_t h(const void *p, unsigned n){const uint8_t*b=p;uint64_t x=1469598103934665603ULL;for(unsigned i=0;i<n;i++){x^=b[i];x*=1099511628211ULL;}return x;}
static void fill(void *p, unsigned n, uint8_t s){uint8_t*b=p;for(unsigned i=0;i<n;i++)b[i]=(uint8_t)(s+i*7);}
typedef union { uint8_t b[3]; uint8_t c; } U1;
uint64_t cU1(U1 a){return h(&a,sizeof a);}
U1 rU1(uint8_t s){U1 a; fill(&a,sizeof a,s); return a;}
uint64_t c2U1(double x, U1 a, int32_t k, U1 b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sU1(void){return sizeof(U1)*100+_Alignof(U1);}
typedef union { int16_t s; uint8_t b[5]; } U2;
uint64_t cU2(U2 a){return h(&a,sizeof a);}
U2 rU2(uint8_t s){U2 a; fill(&a,sizeof a,s); return a;}
uint64_t c2U2(double x, U2 a, int32_t k, U2 b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sU2(void){return sizeof(U2)*100+_Alignof(U2);}
typedef union { uint8_t b[7]; int16_t s; } U2b;
uint64_t cU2b(U2b a){return h(&a,sizeof a);}
U2b rU2b(uint8_t s){U2b a; fill(&a,sizeof a,s); return a;}
uint64_t c2U2b(double x, U2b a, int32_t k, U2b b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sU2b(void){return sizeof(U2b)*100+_Alignof(U2b);}
typedef union { float f; float g; } UF4;
uint64_t cUF4(UF4 a){return h(&a,sizeof a);}
UF4 rUF4(uint8_t s){UF4 a; fill(&a,sizeof a,s); return a;}
uint64_t c2UF4(double x, UF4 a, int32_t k, UF4 b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sUF4(void){return sizeof(UF4)*100+_Alignof(UF4);}
typedef union { float f; int32_t i; } U4m;
uint64_t cU4m(U4m a){return h(&a,sizeof a);}
U4m rU4m(uint8_t s){U4m a; fill(&a,sizeof a,s); return a;}
uint64_t c2U4m(double x, U4m a, int32_t k, U4m b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sU4m(void){return sizeof(U4m)*100+_Alignof(U4m);}
typedef union { float f[2]; int64_t l; } U8m;
uint64_t cU8m(U8m a){return h(&a,sizeof a);}
U8m rU8m(uint8_t s){U8m a; fill(&a,sizeof a,s); return a;}
uint64_t c2U8m(double x, U8m a, int32_t k, U8m b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sU8m(void){return sizeof(U8m)*100+_Alignof(U8m);}
typedef union { double d; float f[2]; } U8f;
uint64_t cU8f(U8f a){return h(&a,sizeof a);}
U8f rU8f(uint8_t s){U8f a; fill(&a,sizeof a,s); return a;}
uint64_t c2U8f(double x, U8f a, int32_t k, U8f b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sU8f(void){return sizeof(U8f)*100+_Alignof(U8f);}
typedef union { float f[3]; int32_t i; } U12;
uint64_t cU12(U12 a){return h(&a,sizeof a);}
U12 rU12(uint8_t s){U12 a; fill(&a,sizeof a,s); return a;}
uint64_t c2U12(double x, U12 a, int32_t k, U12 b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sU12(void){return sizeof(U12)*100+_Alignof(U12);}
typedef union { double d[2]; float f[4]; } U16f;
uint64_t cU16f(U16f a){return h(&a,sizeof a);}
U16f rU16f(uint8_t s){U16f a; fill(&a,sizeof a,s); return a;}
uint64_t c2U16f(double x, U16f a, int32_t k, U16f b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sU16f(void){return sizeof(U16f)*100+_Alignof(U16f);}
typedef union { double d[2]; int32_t i; } U16m;
uint64_t cU16m(U16m a){return h(&a,sizeof a);}
U16m rU16m(uint8_t s){U16m a; fill(&a,sizeof a,s); return a;}
uint64_t c2U16m(double x, U16m a, int32_t k, U16m b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sU16m(void){return sizeof(U16m)*100+_Alignof(U16m);}
typedef union { double d[3]; int64_t i; } U24;
uint64_t cU24(U24 a){return h(&a,sizeof a);}
U24 rU24(uint8_t s){U24 a; fill(&a,sizeof a,s); return a;}
uint64_t c2U24(double x, U24 a, int32_t k, U24 b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sU24(void){return sizeof(U24)*100+_Alignof(U24);}
typedef union { struct { float a; int32_t b; } s; double d; } UST;
uint64_t cUST(UST a){return h(&a,sizeof a);}
UST rUST(uint8_t s){UST a; fill(&a,sizeof a,s); return a;}
uint64_t c2UST(double x, UST a, int32_t k, UST b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sUST(void){return sizeof(UST)*100+_Alignof(UST);}
typedef union { UF4 u; int8_t i; } UN;
uint64_t cUN(UN a){return h(&a,sizeof a);}
UN rUN(uint8_t s){UN a; fill(&a,sizeof a,s); return a;}
uint64_t c2UN(double x, UN a, int32_t k, UN b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sUN(void){return sizeof(UN)*100+_Alignof(UN);}
typedef union { float _Complex c; double d; } UC;
uint64_t cUC(UC a){return h(&a,sizeof a);}
UC rUC(uint8_t s){UC a; fill(&a,sizeof a,s); return a;}
uint64_t c2UC(double x, UC a, int32_t k, UC b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sUC(void){return sizeof(UC)*100+_Alignof(UC);}
typedef struct { int8_t c; U1 u; int8_t d; } S1;
uint64_t cS1(S1 a){return h(&a,sizeof a);}
S1 rS1(uint8_t s){S1 a; fill(&a,sizeof a,s); return a;}
uint64_t c2S1(double x, S1 a, int32_t k, S1 b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sS1(void){return sizeof(S1)*100+_Alignof(S1);}
typedef struct { int16_t c; U2 u; } S2;
uint64_t cS2(S2 a){return h(&a,sizeof a);}
S2 rS2(uint8_t s){S2 a; fill(&a,sizeof a,s); return a;}
uint64_t c2S2(double x, S2 a, int32_t k, S2 b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sS2(void){return sizeof(S2)*100+_Alignof(S2);}
typedef struct { float a; UF4 u; float b; float c; } S4;
uint64_t cS4(S4 a){return h(&a,sizeof a);}
S4 rS4(uint8_t s){S4 a; fill(&a,sizeof a,s); return a;}
uint64_t c2S4(double x, S4 a, int32_t k, S4 b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sS4(void){return sizeof(S4)*100+_Alignof(S4);}
typedef struct { int32_t a; UF4 u; double d; } S4d;
uint64_t cS4d(S4d a){return h(&a,sizeof a);}
S4d rS4d(uint8_t s){S4d a; fill(&a,sizeof a,s); return a;}
uint64_t c2S4d(double x, S4d a, int32_t k, S4d b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sS4d(void){return sizeof(S4d)*100+_Alignof(S4d);}
typedef struct { float a[3]; UF4 u; } S12;
uint64_t cS12(S12 a){return h(&a,sizeof a);}
S12 rS12(uint8_t s){S12 a; fill(&a,sizeof a,s); return a;}
uint64_t c2S12(double x, S12 a, int32_t k, S12 b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sS12(void){return sizeof(S12)*100+_Alignof(S12);}
typedef struct { float a[3]; U4m u; } S12m;
uint64_t cS12m(S12m a){return h(&a,sizeof a);}
S12m rS12m(uint8_t s){S12m a; fill(&a,sizeof a,s); return a;}
uint64_t c2S12m(double x, S12m a, int32_t k, S12m b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sS12m(void){return sizeof(S12m)*100+_Alignof(S12m);}
typedef struct { float a; float b; U8f u; } S8u;
uint64_t cS8u(S8u a){return h(&a,sizeof a);}
S8u rS8u(uint8_t s){S8u a; fill(&a,sizeof a,s); return a;}
uint64_t c2S8u(double x, S8u a, int32_t k, S8u b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sS8u(void){return sizeof(S8u)*100+_Alignof(S8u);}
typedef struct { U16f u; float f; int32_t i; } S24;
uint64_t cS24(S24 a){return h(&a,sizeof a);}
S24 rS24(uint8_t s){S24 a; fill(&a,sizeof a,s); return a;}
uint64_t c2S24(double x, S24 a, int32_t k, S24 b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sS24(void){return sizeof(S24)*100+_Alignof(S24);}
typedef struct { UF4 u[2]; U2 v[1]; int16_t w; } SA;
uint64_t cSA(SA a){return h(&a,sizeof a);}
SA rSA(uint8_t s){SA a; fill(&a,sizeof a,s); return a;}
uint64_t c2SA(double x, SA a, int32_t k, SA b){return h(&a,sizeof a)*31+h(&b,sizeof b)+(uint64_t)(x*4)+k;}
unsigned sSA(void){return sizeof(SA)*100+_Alignof(SA);}
