#include <ruby.h>

static VALUE reverse(VALUE self, VALUE text) {
  long len = RSTRING_LEN(text);
  if (len > 4096)
    return Qnil;
  char buf[4096];
  for (long i = 0; i < len; i++)
    buf[i] = RSTRING_PTR(text)[len - 1 - i];
  return rb_str_new(buf, len);
}
static VALUE twice(VALUE self, VALUE n) { return LONG2NUM(NUM2INT(n) * 2LL); }
void Init_demo(void) {
  VALUE demo = rb_define_module("Demo");
  rb_define_singleton_method(demo, "reverse", reverse, 1);
  rb_define_module_function(demo, "twice", twice, 1);
}
