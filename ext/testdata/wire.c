// Exercise protocol 8 directly, including inputs the Ruby encoder rejects.
#include <assert.h>
#include <ruby.h>
#include <ruby/wire.h>

g_module GRUBY_MODULE = {.active = &GRUBY_MODULE.base};

static VALUE decode(char tag, const uint32_t *words, uint32_t bytes, int depth) {
  unsigned char record[38] = {0};
  assert(bytes <= sizeof(record) - 6);
  record[0] = tag;
  memcpy(record + 1, &bytes, 4);
  memcpy(record + 5, words, bytes);
  memset(&gruby_sdk_state, 0, sizeof(gruby_sdk_state));
  if (setjmp(gruby_sdk_state.trap))
    return Qnil;
  unsigned char *cursor = record;
  int len = bytes + 6;
  return g_decode(&cursor, &len, depth);
}

int main(void) {
  uint32_t words[] = {0xc0000000, 0x3fffffff, 0x40000001, 0x40000002};
  VALUE v = decode('p', words, 16, 0);
  assert(v && v->frozen && v->type == T_ARRAY);
  assert(v->items[0] == v->items[2] && v->items[1] == v->items[3]);
  assert(NUM2INT(v->items[0]) == -(1 << 30));
  assert(NUM2INT(v->items[1]) == (1 << 30) - 1);
  assert(decode('W', words, 16, 0)->type == T_HASH);
  assert(!decode('W', words, 12, 0));
  assert(!decode('P', words, 15, 0));
  assert(!decode('P', words, 16, 16));
  words[0] = 0x40000000; // self is not an integer
  assert(!decode('P', words, 16, 0));
  words[0] = 0x40000001; // forward reference
  assert(!decode('P', words, 16, 0));
  words[0] = 0x80000000; // reserved
  assert(!decode('P', words, 16, 0));
}
