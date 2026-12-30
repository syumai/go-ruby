#pragma once
#include <ruby.h>
#include <ruby/ractor.h>
#include "mri.h"
// The adapter passes bounded immediate integers to the MRI validators.
#undef NUM2DBL
#undef NUM2INT
#undef FIX2INT
#define FIX2INT(v) ((int)FIX2LONG(v))
#undef rb_rational_new2
#define NUM2DBL(v) ((double)FIX2LONG(v))
#define NUM2INT(v) ((int)FIX2LONG(v))
#define rb_obj_is_kind_of(v,k) (FIXNUM_P(v) ? Qtrue : Qfalse)
#define rb_ractor_make_shareable(v) (v)
#define rb_rational_new2(...) Qnil
#define rb_rational_num(v) (gr_date_error(), Qnil)
#define rb_warning(...) ((void)0)
#undef rb_funcall
#define rb_raise(...) gr_date_error()
void gr_date_error(void) __attribute__((noreturn));
// date_core splits Julian days with Integer#div and Integer#%.
#undef rb_intern
#define rb_intern(s) (!strcmp((s), "div") ? (ID)256 : (ID)(uintptr_t)(s))
static inline VALUE gr_date_send(VALUE v, ID op, int count, ...) {
  if (!FIXNUM_P(v) || count != 1 || (op != 256 && op != '%')) gr_date_error();
  va_list ap;
  va_start(ap, count);
  VALUE arg = va_arg(ap, VALUE);
  va_end(ap);
  if (!FIXNUM_P(arg) || FIX2LONG(arg) <= 0) gr_date_error();
  long a = FIX2LONG(v), b = FIX2LONG(arg);
  long rem = a % b;
  return LONG2FIX(op == 256 ? a / b - (rem < 0) : rem + (rem < 0 ? b : 0));
}
#define rb_funcall gr_date_send
#undef rb_scan_args
#define rb_scan_args(argc,argv,fmt,...) gr_date_args(argc,argv,(VALUE *[]){__VA_ARGS__})
static inline int gr_date_args(int n, VALUE *args, VALUE **dest) {
  for (int i=0; i<n; ++i) *dest[i]=args[i];
  return n;
}
typedef VALUE (*gr_date_validator)(int,VALUE *,VALUE);
typedef VALUE (*gr_date_leap)(VALUE,VALUE);
void gr_date_register(gr_date_validator,gr_date_validator,gr_date_validator,
                      gr_date_leap,gr_date_leap, VALUE,
                      int (*)(int),void (*)(int,double,int *,int *),
                      void (*)(int,double,int *,int *,int *));
#define rb_define_singleton_method(m,n,f,a) do { \
  if (!strcmp(n,"valid_date?")) \
    gr_date_register(date_s_valid_civil_p, date_s_valid_ordinal_p, date_s_valid_commercial_p, \
                     date_s_gregorian_leap_p, date_s_julian_leap_p, Qtrue, \
                     c_jd_to_wday, c_jd_to_ordinal, c_jd_to_commercial); \
} while (0)
