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

// Run console.c's mode transitions on a local termios value. No terminal
// descriptors or raw platform structures cross the guest boundary.
#include <termios.h>
typedef void (*gr_mode_fn)(struct termios *, void *);
static gr_mode_fn g_raw_mode, g_cooked_mode;
static VALUE g_terminal_mode(VALUE self, VALUE raw, VALUE min, VALUE time, VALUE intr) {
  struct termios t = {0};
  // rawmode_arg_t from the pinned io-console 0.9.6 source.
  struct { int vmin, vtime, intr; } options = {
    gr_console_integer((uintptr_t)min), gr_console_integer((uintptr_t)time), RTEST(intr)
  };
  g_cooked_mode(&t, NULL);
  t.c_cc[VMIN] = options.vmin;
  t.c_cc[VTIME] = options.vtime;
  if (RTEST(raw)) g_raw_mode(&t, &options);
  return rb_ary_new_from_args(6, INT2NUM(t.c_cc[VMIN]), INT2NUM(t.c_cc[VTIME]),
      (t.c_lflag & ECHO) ? Qtrue : Qfalse, (t.c_lflag & ICANON) ? Qtrue : Qfalse,
      (t.c_oflag & OPOST) ? Qtrue : Qfalse, (t.c_lflag & ISIG) ? Qtrue : Qfalse);
}
void gr_console_modes(gr_mode_fn raw, gr_mode_fn cooked) {
  g_raw_mode = raw;
  g_cooked_mode = cooked;
  rb_define_singleton_method(rb_define_class("IO", rb_cObject),
      "__terminal_mode", g_terminal_mode, 4);
}
