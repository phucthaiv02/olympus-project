#include "demo.h"
int32_t flags_sum(flags_t f){ return f.a + f.b + f.c + f.d; }
flags_t flags_make(int a, int b, int c, int d){ flags_t f; f.a=a; f.b=b; f.c=c; f.d=d; return f; }
value_t value_from_int(int32_t i){ value_t v; v.i = i; return v; }
int32_t value_get_int(value_t v){ return v.i; }
double tagged_d(tagged_t *t){ return t->anon.d; }
