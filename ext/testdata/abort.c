// Exercise the VM teardown path without a Ruby ensure block.
#include <assert.h>
#include <stdint.h>
#include <string.h>

int callback_entry(int, unsigned char *, int, unsigned char *, int);
int main(void) {
  unsigned char memory[65536 + 32] = {0};
  uint32_t frame[] = {0, 0, 0, 0, 14, 32, 65536, 0};
  int n = callback_entry(-1, NULL, 0, memory, 65536);
  assert(n > 0 && !strcmp((char *)memory, "Flags~calculate/2"));
  for (int i = 0; i < 10; i++) {
    memcpy(memory, "Io\0\0\0\0\0i\1\0\0\0" "2\0", 14);
    n = callback_entry(0, memory, sizeof memory, (unsigned char *)frame, sizeof frame);
    assert(n > 65536 && memory[32] == 'B');
    assert(callback_entry(-2, NULL, 0, NULL, 0) == 1);
  }
}
