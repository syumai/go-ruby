// Exercise the VM teardown path without a Ruby ensure block.
#include <assert.h>
#include <stdint.h>
#include <string.h>

int callback_entry(int, unsigned char *, int, unsigned char *, int, uintptr_t *);
int main(void) {
  uintptr_t slot = 0;
  unsigned char memory[65536 + 32] = {0};
  uint32_t frame[] = {0, 0, 0, 0, 14, 32, 65536, 0};
  int n = callback_entry(-1, NULL, 0, memory, 65536, &slot);
  assert(n > 0 && !strcmp((char *)memory, "Flags~calculate/2"));
  for (int i = 0; i < 10; i++) {
    memcpy(memory, "Io\0\0\0\0\0i\1\0\0\0" "2\0", 14);
    n = callback_entry(0, memory, sizeof memory, (unsigned char *)frame, sizeof frame, &slot);
    assert(n > 5 && memory[32] == 'J');
    unsigned char stale[5] = {'X'};
    memcpy(stale + 1, memory + 33, 4);
    n = callback_entry(0, memory, sizeof memory, (unsigned char *)frame, sizeof frame, &slot);
    assert(n > 5 && memory[32] == 'J');
    memcpy(memory, stale, 5);
    frame[4] = 5;
    assert(callback_entry(0, memory, sizeof memory, (unsigned char *)frame, sizeof frame, &slot) < 0);
    frame[4] = 14;
    assert(callback_entry(-2, NULL, 0, NULL, 0, &slot) == 1);
  }
  callback_entry(-4, NULL, 0, NULL, 0, &slot);
  assert(!slot);
}
