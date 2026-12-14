#include "../abi/_wrap/abi.c"
#include <stdio.h>
static void fill(unsigned char *b, int n, int seed) { for (int i = 0; i < n; i++) b[i] = (unsigned char)(seed + i*37 + 11); }
int main(void) {
  UFD16 x; fill((unsigned char*)&x, 16, 20*13+1);
  st_UFD16(x);
  printf("clang C arg UFD16: "); for (int i = 0; i < 16; i++) printf("%02x ", buf[i]); printf("\n");
  printf("want             : "); for (int i = 0; i < 16; i++) printf("%02x ", ((unsigned char*)&x)[i]); printf("\n");
  fill(buf, 16, 20*13+2);
  UFD16 y = ld_UFD16();
  printf("clang C ret UFD16: "); for (int i = 0; i < 16; i++) printf("%02x ", ((unsigned char*)&y)[i]); printf("\n");
  return 0;
}
