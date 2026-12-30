// Supply the SDK's bounded output arena to the upstream packer helpers.
#include <ruby.h>
#include "sysdep.h"
typedef struct {
  VALUE buffer;
  bool compatibility_mode;
  int depth;
} msgpack_packer_t;
#define PACKER_BUFFER_(pk) ((pk)->buffer)
#define Qundef ((VALUE)&g_msgpack_undef)
static char g_msgpack_undef;
static inline void msgpack_buffer_ensure_writable(VALUE b, size_t n) {
  if (n > b->capacity - b->len)
    rb_raise(rb_eArgError, "MessagePack result exceeds SDK frame");
}
static inline void msgpack_buffer_write_1(VALUE b, int byte) {
  msgpack_buffer_ensure_writable(b, 1);
  b->ptr[b->len++] = (char)byte;
}
static inline void msgpack_buffer_write_2(VALUE b, int a, int c) {
  msgpack_buffer_write_1(b, a);
  msgpack_buffer_write_1(b, c);
}
static inline void msgpack_buffer_write_byte_and_data(VALUE b, int byte,
                                                      const void *p, size_t n) {
  msgpack_buffer_write_1(b, byte);
  msgpack_buffer_ensure_writable(b, n);
  memcpy(b->ptr + b->len, p, n);
  b->len += n;
}
static inline void msgpack_buffer_append_string(VALUE b, VALUE str) {
  msgpack_buffer_ensure_writable(b, str->len);
  memcpy(b->ptr + b->len, str->ptr, str->len);
  b->len += str->len;
}
static void msgpack_packer_write_value(msgpack_packer_t *, VALUE);
#include "writers.h"
static void msgpack_packer_write_value(msgpack_packer_t *pk, VALUE v) {
  if (++pk->depth > 32)
    rb_raise(rb_eArgError, "MessagePack nesting too deep");
  switch (TYPE(v)) {
  case T_NIL: msgpack_packer_write_nil(pk); break;
  case T_TRUE: msgpack_packer_write_true(pk); break;
  case T_FALSE: msgpack_packer_write_false(pk); break;
  case 'i': msgpack_packer_write_long_long(pk, NUM2LL(v)); break;
  case 'U': msgpack_packer_write_u64(pk, NUM2ULL(v)); break;
  case 'd': msgpack_packer_write_double(pk, NUM2DBL(v)); break;
  case T_STRING:
  case T_SYMBOL:
    if (TYPE(v) == T_STRING && v->encoding == 's')
      msgpack_packer_write_bin_header(pk, (unsigned int)v->len);
    else
      msgpack_packer_write_raw_header(pk, (unsigned int)v->len);
    msgpack_buffer_append_string(pk->buffer, v);
    break;
  case T_ARRAY: msgpack_packer_write_array_value(pk, v); break;
  case T_HASH: msgpack_packer_write_hash_value(pk, v); break;
  default: rb_raise(rb_eTypeError, "unsupported MessagePack object");
  }
  pk->depth--;
}
static VALUE g_pack(VALUE self, VALUE value) {
  size_t left = sizeof(gruby_sdk_state.strings) - gruby_sdk_state.offset;
  if (left < 256) rb_raise(rb_eArgError, "MessagePack input too large");
  VALUE b = rb_str_new(NULL, left > 65000 ? 65000 : (long)left - 128);
  b->len = 0;
  msgpack_packer_t pk = {.buffer = b};
  msgpack_packer_write_value(&pk, value);
  return b;
}
void Init_gruby_msgpack(void) {
  rb_define_singleton_method(rb_define_module("MessagePack"), "__native_pack", g_pack, 1);
}
