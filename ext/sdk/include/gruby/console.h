#include <ruby.h>
// The IO object is an opaque reference in a resumable call. All writes
// and flushes go to the original Ruby receiver, never to a host fd.
#define rb_io_write(io, s) rb_funcall(io, "write", 1, s)
#define rb_io_flush(io) rb_funcall(io, "flush", 0)
static VALUE g_console_format(const char *fmt, ...) {
  char buf[64];
  va_list args;
  va_start(args, fmt);
  int n = vsnprintf(buf, sizeof(buf), fmt, args);
  va_end(args);
  if (n < 0 || (size_t)n >= sizeof(buf)) g_fail();
  return rb_str_new(buf, n);
}
#define rb_sprintf g_console_format
#define rb_str_catf(s, ...) do { VALUE seq = g_console_format(__VA_ARGS__); \
  rb_str_cat(s, seq->ptr, (long)seq->len); } while (0)
static int g_console_int(VALUE v) {
  if (!RB_INTEGER_TYPE_P(v)) rb_raise(rb_eTypeError, "expected an integer");
  int64_t n = NUM2LL(v);
  if (v->type == 'U' || n <= INT_MIN || n >= INT_MAX)
    rb_raise(rb_eArgError, "console coordinate out of range");
  return (int)n;
}
#undef NUM2INT
#undef NUM2UINT
#define NUM2INT g_console_int
#define NUM2UINT g_console_int
// Resumable calls keep arrays in the guest. Read coordinates through
// the original receiver to avoid carrying pointers across callbacks.
#define rb_convert_type(v, t, name, conversion) rb_funcall(v, conversion, 0)
#undef RARRAY_LEN
#undef RARRAY_AREF
#define RARRAY_LEN(v) NUM2LONG(rb_funcall(v, "length", 0))
#define RARRAY_AREF(v, i) rb_funcall(v, "[]", 1, INT2NUM(i))
#include "terminal.h"
