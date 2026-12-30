#include <ruby.h>
typedef size_t (*gr_mp_writer)(uintptr_t, char *, size_t);
static gr_mp_writer g_mp_write;
_Noreturn void gr_mp_error(void) {
  rb_raise(rb_eArgError, "unsupported MessagePack value or SDK frame exceeded");
}
char gr_mp_tag(uintptr_t v) { return TYPE((VALUE)v); }
long gr_mp_len(uintptr_t word) {
  VALUE v = (VALUE)word;
  return (long)(TYPE(v) == T_HASH ? RHASH_SIZE(v) : v->len);
}
int gr_mp_binary(uintptr_t word) {
  VALUE v = (VALUE)word;
  return TYPE(v) == T_STRING && v->encoding == 's';
}
long gr_mp_long(uintptr_t v) { return NUM2LONG((VALUE)v); }
unsigned long long gr_mp_u64(uintptr_t v) { return NUM2ULL((VALUE)v); }
double gr_mp_double(uintptr_t v) { return NUM2DBL((VALUE)v); }
uintptr_t gr_mp_item(uintptr_t v, long i) { return (uintptr_t)rb_ary_entry((VALUE)v, i); }
void gr_mp_each(uintptr_t word, int (*visit)(uintptr_t,uintptr_t,uintptr_t), uintptr_t arg) {
  VALUE h = (VALUE)word;
  Check_Type(h, T_HASH);
  for (size_t i = 0; i < h->len; i += 2)
    visit((uintptr_t)h->items[i], (uintptr_t)h->items[i+1], arg);
}
void gr_mp_copy(uintptr_t word, char *dst) {
  VALUE v = (VALUE)word;
  if (TYPE(v) != T_STRING && TYPE(v) != T_SYMBOL) gr_mp_error();
  memcpy(dst, v->ptr, v->len);
}
// Public callers can invoke the low-level entry with cycles or aliases.
static void g_mp_validate(VALUE v, int depth, unsigned *left) {
  if (depth > 32 || !*left) gr_mp_error();
  --*left;
  if (TYPE(v) == T_ARRAY || TYPE(v) == T_HASH)
    for (size_t i = 0; i < v->len; ++i)
      g_mp_validate(v->items[i], depth + 1, left);
}
static VALUE g_pack(VALUE self, VALUE value) {
  unsigned budget = 65536;
  g_mp_validate(value, 0, &budget);
  size_t left = sizeof(gruby_sdk_state.strings) - gruby_sdk_state.offset;
  if (left < 256) gr_mp_error();
  VALUE b = rb_str_new(NULL, left > 65000 ? 65000 : (long)left - 128);
  b->len = g_mp_write((uintptr_t)value, b->ptr, b->capacity);
  return b;
}
void gr_mp_register(gr_mp_writer fn) {
  g_mp_write = fn;
  rb_define_singleton_method(rb_define_module("MessagePack"), "__native_pack", g_pack, 1);
}
