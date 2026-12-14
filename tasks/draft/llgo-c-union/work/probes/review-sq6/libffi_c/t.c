#include <ffi.h>
#include <stdio.h>
#include <stdint.h>
#include <string.h>
typedef struct { int64_t i; double f; } P16;
void r6(P16 a,P16 b,P16 c,P16 d,P16 e,P16 f){P16 v[6]={a,b,c,d,e,f};for(int k=0;k<6;k++)printf("arg%d i=%lld f=%g\n",k,(long long)v[k].i,v[k].f);}
int main(void){
  ffi_type *el[3]={&ffi_type_sint64,&ffi_type_double,NULL};
  ffi_type st; memset(&st,0,sizeof st); st.type=FFI_TYPE_STRUCT; st.elements=el;
  ffi_type *at[6]; void *av[6]; P16 p[6];
  for(int k=0;k<6;k++){at[k]=&st;p[k].i=k+1;p[k].f=(k+1)*1.5;av[k]=&p[k];}
  ffi_cif cif; if(ffi_prep_cif(&cif,FFI_DEFAULT_ABI,6,&ffi_type_void,at)!=FFI_OK) return 1;
  puts("direct:"); r6(p[0],p[1],p[2],p[3],p[4],p[5]);
  puts("ffi_call:"); ffi_call(&cif,FFI_FN(r6),NULL,av);
  return 0;}
