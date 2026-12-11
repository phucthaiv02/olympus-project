#include <stdio.h>
#include "../_wrap/x.c"
int main(void) {
  U1 u1 = {{1,2,3}}; U2 u2; memset(&u2,0,sizeof u2); u2.b[0]=1; u2.b[4]=5;
  U3 u3; u3.c = 1.5f + 2.5f*I; U4 u4; memset(&u4,0,4); u4.f = 3.25f;
  U5 u5; u5.f[0]=1; u5.f[1]=2; u5.f[2]=3; U6 u6; u6.f[0]=1; u6.f[1]=2;
  U7 u7; u7.s.a=1.5f; memset((char*)&u7+4,0,4); u7.s.d=2.5; U8 u8 = {{1,2,3}};
  S2 s2; memset(&s2,0,sizeof s2); s2.c=1; s2.u.b[4]=2; s2.t=3;
  S6 s6; s6.x=1.5f; memset((char*)&s6+4,0,4); s6.u.d=2.5;
  S1 s1; memset(&s1,0,sizeof s1); s1.c=1; s1.u.b[2]=2; s1.s=3;
  S4 s4; s4.a=1; s4.u.f=2; s4.b=3; s4.c=4;
  S3 s3; s3.u.c=1+2*I; s3.f=3;
  printf("sizes %zu/%zu %zu/%zu %zu/%zu %zu/%zu %zu/%zu %zu/%zu %zu/%zu %zu/%zu\n", sizeof(U1),_Alignof(U1),sizeof(U2),_Alignof(U2),sizeof(U3),_Alignof(U3),sizeof(U4),_Alignof(U4),sizeof(U5),_Alignof(U5),sizeof(U6),_Alignof(U6),sizeof(U7),_Alignof(U7),sizeof(U8),_Alignof(U8));
  printf("ssizes %zu/%zu off %zu %zu | %zu/%zu off %zu | %zu/%zu off %zu %zu | %zu %zu\n", sizeof(S2),_Alignof(S2),__builtin_offsetof(S2,u),__builtin_offsetof(S2,t),sizeof(S6),_Alignof(S6),__builtin_offsetof(S6,u),sizeof(S1),_Alignof(S1),__builtin_offsetof(S1,u),__builtin_offsetof(S1,s),sizeof(S4),sizeof(S3));
  printf("h %u %u %u %u %u %u %u %u\n", hU1(u1),hU2(u2),hU3(u3),hU4(u4),hU5(u5),hU6(u6),hU7(u7),hU8(u8));
  printf("hs %u %u %u %u %u\n", hS2(s2),hS6(s6),hS1(s1),hS4(s4),hS3(s3));
  printf("mix %g\n", mix(1, u6, 2, u4, u3, u2, u1, 4));
  U1 a=rU1(7); U2 b=rU2(7); U3 c=rU3(1.5f,2.5f); U4 d=rU4(3.5f); U5 e=rU5(1); U6 f=rU6(1.5f); U7 g=rU7(4.5); U8 k=rU8(1);
  printf("r %d %d %d | %d %d | %g %g | %g | %g %g %g | %g %g | %g %g | %g %g %g\n", a.b[0],a.b[1],a.b[2], b.b[0],b.b[4], crealf(c.c),cimagf(c.c), d.f, e.f[0],e.f[1],e.f[2], f.f[0],f.f[1], g.s.a,g.s.d, k.d[0],k.d[1],k.d[2]);
  S2 t2=rS2(7); S6 t6=rS6(1.5f,2.5); S1 t1=rS1(7); S4 t4=rS4(1); S3 t3=rS3(1);
  printf("rs %d %d %d | %g %g | %d %d %d | %g %g %g %g | %g %g %g\n", t2.c,t2.u.b[4],t2.t, t6.x,t6.u.d, t1.c,t1.u.b[2],t1.s, t4.a,t4.u.f,t4.b,t4.c, crealf(t3.u.c),cimagf(t3.u.c),t3.f);
  return 0;
}
