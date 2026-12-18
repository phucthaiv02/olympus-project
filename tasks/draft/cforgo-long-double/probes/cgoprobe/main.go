package main
/*
#include <stddef.h>
#include <stdlib.h>
typedef struct { int n; long double x; } ld_t;
typedef struct { ld_t in; int k; } outer_t;
static ld_t* mk(void){ ld_t *t = malloc(sizeof *t); t->n=1; t->x=2.5L; return t; }
static int getn(ld_t *p){ return p->n; }
static size_t sz(void){ return sizeof(ld_t); }
static size_t offx(void){ return offsetof(ld_t, x); }
static size_t osz(void){ return sizeof(outer_t); }
static size_t offk(void){ return offsetof(outer_t, k); }
*/
import "C"
import "fmt"
func main(){
  p := C.mk()
  fmt.Println(C.getn(p), C.sz(), C.offx(), C.osz(), C.offk())
}
