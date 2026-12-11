#include "x.c"
#include <stdio.h>
static void fill(void *p, unsigned n, uint8_t s){uint8_t*b=p;for(unsigned i=0;i<n;i++)b[i]=(uint8_t)(s+i*7);}
int main(void){ U12 t[7]; P12 p[7]; for(int i=0;i<7;i++){fill(&t[i],12,i*29+2);fill(&p[i],12,i*29+2);} U24 m; U1 o; fill(&m,24,5); fill(&o,3,6);
 printf("U12 hashes:"); for(int i=0;i<7;i++) printf(" %llu",(unsigned long long)h(&t[i],12)); printf("\nU24 %llu U1 %llu\n",(unsigned long long)h(&m,24),(unsigned long long)h(&o,3)); return 0;}
