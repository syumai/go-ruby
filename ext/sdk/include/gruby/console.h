// ABI bridge for console.c built against the gem's original mkmf headers.
// Treat VALUE words as opaque SDK descriptors. No host libruby is linked.
#include <ruby.h>
#undef rb_intern
uintptr_t rb_intern(const char *name) { return (uintptr_t)name; }

void gr_console_define(const char *name, void (*fn)(void), int arity) {
  VALUE io = rb_define_class("IO", rb_cObject);
  g_define(io, name, (g_func)fn, arity, 4);
}
uintptr_t gr_console_call(uintptr_t io, const char *method, uintptr_t arg) {
  return (uintptr_t)rb_funcall((VALUE)io, method, arg ? 1 : 0, (VALUE)arg);
}
uintptr_t gr_console_str(const char *s) { return (uintptr_t)rb_str_new_cstr(s); }
static VALUE g_console_format(const char *fmt, va_list args) {
  char buf[64];
  int n = vsnprintf(buf, sizeof(buf), fmt, args);
  if (n < 0 || (size_t)n >= sizeof(buf)) g_fail();
  return rb_str_new(buf, n);
}
uintptr_t gr_console_fmt(const char *fmt, ...) {
  va_list args;
  va_start(args, fmt);
  VALUE result = g_console_format(fmt, args);
  va_end(args);
  return (uintptr_t)result;
}
uintptr_t gr_console_cat(uintptr_t str, const char *fmt, ...) {
  va_list args;
  va_start(args, fmt);
  VALUE seq = g_console_format(fmt, args);
  va_end(args);
  rb_str_cat((VALUE)str, seq->ptr, (long)seq->len);
  return str;
}
int gr_console_integer_p(uintptr_t word) {
  return RB_INTEGER_TYPE_P((VALUE)word);
}
int gr_console_integer(uintptr_t word) {
  VALUE v = (VALUE)word;
  if (!RB_INTEGER_TYPE_P(v)) rb_raise(rb_eTypeError, "expected an integer");
  int64_t n = NUM2LL(v);
  if (v->type == 'U' || n <= INT_MIN || n >= INT_MAX)
    rb_raise(rb_eArgError, "console coordinate out of range");
  return (int)n;
}
uintptr_t gr_console_number(int n) { return (uintptr_t)INT2NUM(n); }
long gr_console_length(uintptr_t array) {
  return NUM2LONG(rb_funcall((VALUE)array, "length", 0));
}
uintptr_t gr_console_at(uintptr_t array, int i) {
  return (uintptr_t)rb_funcall((VALUE)array, "[]", 1, INT2NUM(i));
}
_Noreturn void gr_console_error(const char *s) { rb_raise(rb_eArgError, "%s", s); }
