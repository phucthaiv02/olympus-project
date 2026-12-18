#ifndef DEMO_H
#define DEMO_H
#include <stdint.h>
typedef struct {
    int32_t d;
} flags_t;

typedef union {
    int32_t i;
    float f;
    uint8_t bytes[4];
} value_t;

typedef struct {
    int kind;
    value_t v;
    union { double d; int64_t l; } anon;
} tagged_t;

int32_t flags_sum(flags_t f);
flags_t flags_make(int a, int b, int c, int d);
value_t value_from_int(int32_t i);
int32_t value_get_int(value_t v);
double tagged_d(tagged_t *t);
#endif
