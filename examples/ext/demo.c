#include <ruby.h>
// Deliberately exported by both example objects to test symbol isolation.
volatile int gruby_shared_test_symbol = 2;

static VALUE reverse(VALUE self, VALUE text) {
  long len = RSTRING_LEN(text);
  if (len > 4096)
    return Qnil;
  char buf[4096];
  for (long i = 0; i < len; i++)
    buf[i] = RSTRING_PTR(text)[len - 1 - i];
  return rb_str_new(buf, len);
}
static VALUE twice(VALUE self, VALUE n) { return LONG2NUM(NUM2INT(n) * (long long)gruby_shared_test_symbol); }
// CRuby owns the buffer. Its address is valid only during this call.
static VALUE swap_ends(VALUE self, VALUE text) {
  rb_str_modify(text);
  long n = RSTRING_LEN(text);
  if (n > 1) {
    char *bytes = RSTRING_PTR(text);
    RUBY_ASSERT(bytes == (char *)gruby_memory_at(gruby_string_offset(text), n));
    char first = bytes[0];
    bytes[0] = bytes[n - 1];
    bytes[n - 1] = first;
  }
  return text;
}
void Init_demo(void) {
  VALUE demo = rb_define_module("Demo");
  rb_define_singleton_method(demo, "swap_ends!", swap_ends, 1);
  rb_define_singleton_method(demo, "reverse", reverse, 1);
  rb_define_module_function(demo, "twice", twice, 1);
}
