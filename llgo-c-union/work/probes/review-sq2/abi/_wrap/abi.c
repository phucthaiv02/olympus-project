#include <stdint.h>
#include <stddef.h>
#include <string.h>
#include <stdbool.h>
static unsigned char buf[256];
unsigned char *bufp(void) { return buf; }
typedef union { int32_t i; float f; } UIF;
void st_UIF(UIF v) { memcpy(buf, &v, sizeof v); }
UIF ld_UIF(void) { UIF v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UIF(void) { return sizeof(UIF); }
size_t al_UIF(void) { return _Alignof(UIF); }
typedef union { float f; float g; } UFF;
void st_UFF(UFF v) { memcpy(buf, &v, sizeof v); }
UFF ld_UFF(void) { UFF v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UFF(void) { return sizeof(UFF); }
size_t al_UFF(void) { return _Alignof(UFF); }
typedef union { double d; float f[2]; } UDF2;
void st_UDF2(UDF2 v) { memcpy(buf, &v, sizeof v); }
UDF2 ld_UDF2(void) { UDF2 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UDF2(void) { return sizeof(UDF2); }
size_t al_UDF2(void) { return _Alignof(UDF2); }
typedef union { float f[2]; int64_t l; } UF2L;
void st_UF2L(UF2L v) { memcpy(buf, &v, sizeof v); }
UF2L ld_UF2L(void) { UF2L v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UF2L(void) { return sizeof(UF2L); }
size_t al_UF2L(void) { return _Alignof(UF2L); }
typedef union { float f[3]; int32_t i; } UF3I;
void st_UF3I(UF3I v) { memcpy(buf, &v, sizeof v); }
UF3I ld_UF3I(void) { UF3I v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UF3I(void) { return sizeof(UF3I); }
size_t al_UF3I(void) { return _Alignof(UF3I); }
typedef union { float f[4]; double d[2]; } UF4;
void st_UF4(UF4 v) { memcpy(buf, &v, sizeof v); }
UF4 ld_UF4(void) { UF4 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UF4(void) { return sizeof(UF4); }
size_t al_UF4(void) { return _Alignof(UF4); }
typedef union { float f[4]; int32_t i; } UF4I;
void st_UF4I(UF4I v) { memcpy(buf, &v, sizeof v); }
UF4I ld_UF4I(void) { UF4I v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UF4I(void) { return sizeof(UF4I); }
size_t al_UF4I(void) { return _Alignof(UF4I); }
typedef union { uint8_t c[3]; uint16_t s; } UC3S;
void st_UC3S(UC3S v) { memcpy(buf, &v, sizeof v); }
UC3S ld_UC3S(void) { UC3S v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UC3S(void) { return sizeof(UC3S); }
size_t al_UC3S(void) { return _Alignof(UC3S); }
typedef union { uint8_t c[5]; uint8_t b; } UC5;
void st_UC5(UC5 v) { memcpy(buf, &v, sizeof v); }
UC5 ld_UC5(void) { UC5 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UC5(void) { return sizeof(UC5); }
size_t al_UC5(void) { return _Alignof(UC5); }
typedef union { uint8_t c[6]; uint16_t s; } UC6S;
void st_UC6S(UC6S v) { memcpy(buf, &v, sizeof v); }
UC6S ld_UC6S(void) { UC6S v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UC6S(void) { return sizeof(UC6S); }
size_t al_UC6S(void) { return _Alignof(UC6S); }
typedef union { float _Complex c; double d; } UCX;
void st_UCX(UCX v) { memcpy(buf, &v, sizeof v); }
UCX ld_UCX(void) { UCX v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UCX(void) { return sizeof(UCX); }
size_t al_UCX(void) { return _Alignof(UCX); }
typedef union { double _Complex z; int64_t i[2]; } UC128;
void st_UC128(UC128 v) { memcpy(buf, &v, sizeof v); }
UC128 ld_UC128(void) { UC128 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UC128(void) { return sizeof(UC128); }
size_t al_UC128(void) { return _Alignof(UC128); }
typedef union { double _Complex z; float f[4]; } UZF;
void st_UZF(UZF v) { memcpy(buf, &v, sizeof v); }
UZF ld_UZF(void) { UZF v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UZF(void) { return sizeof(UZF); }
size_t al_UZF(void) { return _Alignof(UZF); }
typedef union { int64_t a[3]; double d; } UBig;
void st_UBig(UBig v) { memcpy(buf, &v, sizeof v); }
UBig ld_UBig(void) { UBig v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UBig(void) { return sizeof(UBig); }
size_t al_UBig(void) { return _Alignof(UBig); }
typedef union { _Bool b; float f; } UBF;
void st_UBF(UBF v) { memcpy(buf, &v, sizeof v); }
UBF ld_UBF(void) { UBF v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UBF(void) { return sizeof(UBF); }
size_t al_UBF(void) { return _Alignof(UBF); }
typedef union { char *p; double d; } UP;
void st_UP(UP v) { memcpy(buf, &v, sizeof v); }
UP ld_UP(void) { UP v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UP(void) { return sizeof(UP); }
size_t al_UP(void) { return _Alignof(UP); }
typedef union { UFF inner; int32_t i; } UNest;
void st_UNest(UNest v) { memcpy(buf, &v, sizeof v); }
UNest ld_UNest(void) { UNest v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UNest(void) { return sizeof(UNest); }
size_t al_UNest(void) { return _Alignof(UNest); }
typedef union { UFF a; float b[1]; } UNest2;
void st_UNest2(UNest2 v) { memcpy(buf, &v, sizeof v); }
UNest2 ld_UNest2(void) { UNest2 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UNest2(void) { return sizeof(UNest2); }
size_t al_UNest2(void) { return _Alignof(UNest2); }
typedef union { double d; int32_t i; } UDI;
void st_UDI(UDI v) { memcpy(buf, &v, sizeof v); }
UDI ld_UDI(void) { UDI v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UDI(void) { return sizeof(UDI); }
size_t al_UDI(void) { return _Alignof(UDI); }
typedef union { struct { float a; int32_t b; } s; float f[2]; } USP;
void st_USP(USP v) { memcpy(buf, &v, sizeof v); }
USP ld_USP(void) { USP v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_USP(void) { return sizeof(USP); }
size_t al_USP(void) { return _Alignof(USP); }
typedef union { struct { double d; float f; } s; float g[4]; } UFD16;
void st_UFD16(UFD16 v) { memcpy(buf, &v, sizeof v); }
UFD16 ld_UFD16(void) { UFD16 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UFD16(void) { return sizeof(UFD16); }
size_t al_UFD16(void) { return _Alignof(UFD16); }
typedef union { struct { int32_t a; float b; double c; } s; double d[2]; } UMix16;
void st_UMix16(UMix16 v) { memcpy(buf, &v, sizeof v); }
UMix16 ld_UMix16(void) { UMix16 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UMix16(void) { return sizeof(UMix16); }
size_t al_UMix16(void) { return _Alignof(UMix16); }
typedef union { float f; int8_t c[8]; } UFI8;
void st_UFI8(UFI8 v) { memcpy(buf, &v, sizeof v); }
UFI8 ld_UFI8(void) { UFI8 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UFI8(void) { return sizeof(UFI8); }
size_t al_UFI8(void) { return _Alignof(UFI8); }
typedef union { float f[3]; } UF12;
void st_UF12(UF12 v) { memcpy(buf, &v, sizeof v); }
UF12 ld_UF12(void) { UF12 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UF12(void) { return sizeof(UF12); }
size_t al_UF12(void) { return _Alignof(UF12); }
typedef union { struct { float a; float b; float c; } s; double d; } UF1D;
void st_UF1D(UF1D v) { memcpy(buf, &v, sizeof v); }
UF1D ld_UF1D(void) { UF1D v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_UF1D(void) { return sizeof(UF1D); }
size_t al_UF1D(void) { return _Alignof(UF1D); }
typedef struct { int8_t a; int8_t b; UC3S u; float f; } S1;
void st_S1(S1 v) { memcpy(buf, &v, sizeof v); }
S1 ld_S1(void) { S1 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S1(void) { return sizeof(S1); }
size_t al_S1(void) { return _Alignof(S1); }
size_t off_S1_a(void) { return offsetof(S1, a); }
size_t off_S1_b(void) { return offsetof(S1, b); }
size_t off_S1_u(void) { return offsetof(S1, u); }
size_t off_S1_f(void) { return offsetof(S1, f); }
typedef struct { float a; UIF u; } S2;
void st_S2(S2 v) { memcpy(buf, &v, sizeof v); }
S2 ld_S2(void) { S2 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S2(void) { return sizeof(S2); }
size_t al_S2(void) { return _Alignof(S2); }
size_t off_S2_a(void) { return offsetof(S2, a); }
size_t off_S2_u(void) { return offsetof(S2, u); }
typedef struct { float a; UFF u; double c; } S3;
void st_S3(S3 v) { memcpy(buf, &v, sizeof v); }
S3 ld_S3(void) { S3 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S3(void) { return sizeof(S3); }
size_t al_S3(void) { return _Alignof(S3); }
size_t off_S3_a(void) { return offsetof(S3, a); }
size_t off_S3_u(void) { return offsetof(S3, u); }
size_t off_S3_c(void) { return offsetof(S3, c); }
typedef struct { int32_t k; UF3I u; } S4;
void st_S4(S4 v) { memcpy(buf, &v, sizeof v); }
S4 ld_S4(void) { S4 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S4(void) { return sizeof(S4); }
size_t al_S4(void) { return _Alignof(S4); }
size_t off_S4_k(void) { return offsetof(S4, k); }
size_t off_S4_u(void) { return offsetof(S4, u); }
typedef struct { UFF u[2]; float x; } S5;
void st_S5(S5 v) { memcpy(buf, &v, sizeof v); }
S5 ld_S5(void) { S5 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S5(void) { return sizeof(S5); }
size_t al_S5(void) { return _Alignof(S5); }
size_t off_S5_u(void) { return offsetof(S5, u); }
size_t off_S5_x(void) { return offsetof(S5, x); }
typedef struct { float a; UF2L u; } S6;
void st_S6(S6 v) { memcpy(buf, &v, sizeof v); }
S6 ld_S6(void) { S6 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S6(void) { return sizeof(S6); }
size_t al_S6(void) { return _Alignof(S6); }
size_t off_S6_a(void) { return offsetof(S6, a); }
size_t off_S6_u(void) { return offsetof(S6, u); }
typedef struct { int16_t a; UC3S u; UC3S v; int16_t b; } S7;
void st_S7(S7 v) { memcpy(buf, &v, sizeof v); }
S7 ld_S7(void) { S7 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S7(void) { return sizeof(S7); }
size_t al_S7(void) { return _Alignof(S7); }
size_t off_S7_a(void) { return offsetof(S7, a); }
size_t off_S7_u(void) { return offsetof(S7, u); }
size_t off_S7_v(void) { return offsetof(S7, v); }
size_t off_S7_b(void) { return offsetof(S7, b); }
typedef struct { UCX c; float f; } S8;
void st_S8(S8 v) { memcpy(buf, &v, sizeof v); }
S8 ld_S8(void) { S8 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S8(void) { return sizeof(S8); }
size_t al_S8(void) { return _Alignof(S8); }
size_t off_S8_c(void) { return offsetof(S8, c); }
size_t off_S8_f(void) { return offsetof(S8, f); }
typedef struct { float a; UNest2 u; float b; } S9;
void st_S9(S9 v) { memcpy(buf, &v, sizeof v); }
S9 ld_S9(void) { S9 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S9(void) { return sizeof(S9); }
size_t al_S9(void) { return _Alignof(S9); }
size_t off_S9_a(void) { return offsetof(S9, a); }
size_t off_S9_u(void) { return offsetof(S9, u); }
size_t off_S9_b(void) { return offsetof(S9, b); }
typedef struct { uint8_t a; UC5 u; uint16_t s; } S10;
void st_S10(S10 v) { memcpy(buf, &v, sizeof v); }
S10 ld_S10(void) { S10 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S10(void) { return sizeof(S10); }
size_t al_S10(void) { return _Alignof(S10); }
size_t off_S10_a(void) { return offsetof(S10, a); }
size_t off_S10_u(void) { return offsetof(S10, u); }
size_t off_S10_s(void) { return offsetof(S10, s); }
typedef struct { UBig u; int32_t x; } S11;
void st_S11(S11 v) { memcpy(buf, &v, sizeof v); }
S11 ld_S11(void) { S11 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S11(void) { return sizeof(S11); }
size_t al_S11(void) { return _Alignof(S11); }
size_t off_S11_u(void) { return offsetof(S11, u); }
size_t off_S11_x(void) { return offsetof(S11, x); }
typedef struct { float a; UFI8 u; } S12;
void st_S12(S12 v) { memcpy(buf, &v, sizeof v); }
S12 ld_S12(void) { S12 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S12(void) { return sizeof(S12); }
size_t al_S12(void) { return _Alignof(S12); }
size_t off_S12_a(void) { return offsetof(S12, a); }
size_t off_S12_u(void) { return offsetof(S12, u); }
typedef struct { float a; UF12 u; } S13;
void st_S13(S13 v) { memcpy(buf, &v, sizeof v); }
S13 ld_S13(void) { S13 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S13(void) { return sizeof(S13); }
size_t al_S13(void) { return _Alignof(S13); }
size_t off_S13_a(void) { return offsetof(S13, a); }
size_t off_S13_u(void) { return offsetof(S13, u); }
typedef struct { UF1D u; } S14;
void st_S14(S14 v) { memcpy(buf, &v, sizeof v); }
S14 ld_S14(void) { S14 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S14(void) { return sizeof(S14); }
size_t al_S14(void) { return _Alignof(S14); }
size_t off_S14_u(void) { return offsetof(S14, u); }
typedef struct { int8_t a; UFF u; float b; } S15;
void st_S15(S15 v) { memcpy(buf, &v, sizeof v); }
S15 ld_S15(void) { S15 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S15(void) { return sizeof(S15); }
size_t al_S15(void) { return _Alignof(S15); }
size_t off_S15_a(void) { return offsetof(S15, a); }
size_t off_S15_u(void) { return offsetof(S15, u); }
size_t off_S15_b(void) { return offsetof(S15, b); }
typedef struct { float a; float b; float c; UFF u; } S16;
void st_S16(S16 v) { memcpy(buf, &v, sizeof v); }
S16 ld_S16(void) { S16 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S16(void) { return sizeof(S16); }
size_t al_S16(void) { return _Alignof(S16); }
size_t off_S16_a(void) { return offsetof(S16, a); }
size_t off_S16_b(void) { return offsetof(S16, b); }
size_t off_S16_c(void) { return offsetof(S16, c); }
size_t off_S16_u(void) { return offsetof(S16, u); }
typedef struct { double d; UF3I u; } S17;
void st_S17(S17 v) { memcpy(buf, &v, sizeof v); }
S17 ld_S17(void) { S17 v; memcpy(&v, buf, sizeof v); return v; }
size_t sz_S17(void) { return sizeof(S17); }
size_t al_S17(void) { return _Alignof(S17); }
size_t off_S17_d(void) { return offsetof(S17, d); }
size_t off_S17_u(void) { return offsetof(S17, u); }
void st5_UF4(UF4 a, UF4 b, UF4 c, UF4 d, UF4 e) { memcpy(buf,&a,16); memcpy(buf+16,&b,16); memcpy(buf+32,&c,16); memcpy(buf+48,&d,16); memcpy(buf+64,&e,16); }
void st4_UC128(UC128 a, UC128 b, UC128 c, UC128 d) { memcpy(buf,&a,16); memcpy(buf+16,&b,16); memcpy(buf+32,&c,16); memcpy(buf+48,&d,16); }
void stmix(int8_t x, UIF a, double y, S3 b, UF3I c, float z, S6 d, UC3S e) { buf[0]=x; memcpy(buf+1,&a,4); memcpy(buf+5,&y,8); memcpy(buf+13,&b,16); memcpy(buf+29,&c,12); memcpy(buf+41,&z,4); memcpy(buf+45,&d,16); memcpy(buf+61,&e,3); }
