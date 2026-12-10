#include <stdint.h>
#include <string.h>
static unsigned char buf[64];
unsigned char *pbufp(void) { return buf; }
typedef struct { float a; int64_t l; } PS6;
void st_PS6(PS6 v) { memcpy(buf, &v, sizeof v); }
