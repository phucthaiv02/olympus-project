#include <stdint.h>
union FF { float f[2]; float g; };
struct KF { int32_t k; union FF u; };
struct FK { union FF u; int32_t k; };
union FT { float f[3]; float g; };            /* 12 bytes, align 4, all float */
struct KFT { int32_t k; union FT u; };          /* 16 bytes */
double ff_sum(union FF u) { return u.f[0]*10 + u.f[1]; }
union FF ff_make(float a, float b) { union FF u; u.f[0]=a; u.f[1]=b; return u; }
double kf_sum(struct KF s) { return s.k*100.0 + s.u.f[0]*10 + s.u.f[1]; }
struct KF kf_make(int32_t k, float a, float b) { struct KF s; s.k=k; s.u.f[0]=a; s.u.f[1]=b; return s; }
double fk_sum(struct FK s) { return s.k*100.0 + s.u.f[0]*10 + s.u.f[1]; }
double kft_sum(struct KFT s) { return s.k*1000.0 + s.u.f[0]*100 + s.u.f[1]*10 + s.u.f[2]; }
struct KFT kft_make(int32_t k) { struct KFT s; s.k=k; s.u.f[0]=1; s.u.f[1]=2; s.u.f[2]=3; return s; }
double ff9(union FF a, union FF b, union FF c, union FF d, union FF e, union FF f, union FF g, union FF h, union FF i) {
  return a.f[0]+b.f[0]*2+c.f[0]*3+d.f[0]*4+e.f[0]*5+f.f[0]*6+g.f[0]*7+h.f[0]*8+i.f[0]*9 + i.f[1]*1000; }
