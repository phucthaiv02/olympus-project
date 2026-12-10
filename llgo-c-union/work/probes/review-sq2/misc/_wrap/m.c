#include <stdint.h>
#include <stddef.h>
union Z { int64_t a[0]; uint8_t b[3]; };
union One { struct { float a; int32_t b; } s; };
union In { int16_t x; uint8_t y[3]; };
union Outer { union In in; int32_t z; uint8_t w[5]; };
struct W { int8_t k; union Outer u; int8_t t; };
size_t szZ(void) { return sizeof(union Z); } size_t alZ(void) { return _Alignof(union Z); }
size_t szOuter(void) { return sizeof(union Outer); } size_t alOuter(void) { return _Alignof(union Outer); }
size_t szW(void) { return sizeof(struct W); } size_t offWt(void) { return offsetof(struct W, t); } size_t offWu(void) { return offsetof(struct W, u); }
