#include "x.c"
int main(void){
  { U1 a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "U1", sU1(), (unsigned long long)cU1(a), (unsigned long long)c2U1(1.5,a,7,b)); }
  { U2 a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "U2", sU2(), (unsigned long long)cU2(a), (unsigned long long)c2U2(1.5,a,7,b)); }
  { U2b a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "U2b", sU2b(), (unsigned long long)cU2b(a), (unsigned long long)c2U2b(1.5,a,7,b)); }
  { UF4 a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "UF4", sUF4(), (unsigned long long)cUF4(a), (unsigned long long)c2UF4(1.5,a,7,b)); }
  { U4m a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "U4m", sU4m(), (unsigned long long)cU4m(a), (unsigned long long)c2U4m(1.5,a,7,b)); }
  { U8m a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "U8m", sU8m(), (unsigned long long)cU8m(a), (unsigned long long)c2U8m(1.5,a,7,b)); }
  { U8f a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "U8f", sU8f(), (unsigned long long)cU8f(a), (unsigned long long)c2U8f(1.5,a,7,b)); }
  { U12 a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "U12", sU12(), (unsigned long long)cU12(a), (unsigned long long)c2U12(1.5,a,7,b)); }
  { U16f a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "U16f", sU16f(), (unsigned long long)cU16f(a), (unsigned long long)c2U16f(1.5,a,7,b)); }
  { U16m a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "U16m", sU16m(), (unsigned long long)cU16m(a), (unsigned long long)c2U16m(1.5,a,7,b)); }
  { U24 a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "U24", sU24(), (unsigned long long)cU24(a), (unsigned long long)c2U24(1.5,a,7,b)); }
  { UST a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "UST", sUST(), (unsigned long long)cUST(a), (unsigned long long)c2UST(1.5,a,7,b)); }
  { UN a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "UN", sUN(), (unsigned long long)cUN(a), (unsigned long long)c2UN(1.5,a,7,b)); }
  { UC a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "UC", sUC(), (unsigned long long)cUC(a), (unsigned long long)c2UC(1.5,a,7,b)); }
  { S1 a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "S1", sS1(), (unsigned long long)cS1(a), (unsigned long long)c2S1(1.5,a,7,b)); }
  { S2 a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "S2", sS2(), (unsigned long long)cS2(a), (unsigned long long)c2S2(1.5,a,7,b)); }
  { S4 a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "S4", sS4(), (unsigned long long)cS4(a), (unsigned long long)c2S4(1.5,a,7,b)); }
  { S4d a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "S4d", sS4d(), (unsigned long long)cS4d(a), (unsigned long long)c2S4d(1.5,a,7,b)); }
  { S12 a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "S12", sS12(), (unsigned long long)cS12(a), (unsigned long long)c2S12(1.5,a,7,b)); }
  { S12m a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "S12m", sS12m(), (unsigned long long)cS12m(a), (unsigned long long)c2S12m(1.5,a,7,b)); }
  { S8u a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "S8u", sS8u(), (unsigned long long)cS8u(a), (unsigned long long)c2S8u(1.5,a,7,b)); }
  { S24 a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "S24", sS24(), (unsigned long long)cS24(a), (unsigned long long)c2S24(1.5,a,7,b)); }
  { SA a,b; fill(&a,sizeof a,3); fill(&b,sizeof b,11); printf("%s size %u want %llu want2 %llu\n", "SA", sSA(), (unsigned long long)cSA(a), (unsigned long long)c2SA(1.5,a,7,b)); }
return 0;}
