// Keep the large-year and coercion paths in Wasm date_core. Bound the
// integer arguments before entering the upstream C calendar primitives.
#include <ruby.h>
#include <assert.h>
#include <math.h>
#include "calendar.h"

static VALUE g_date_valid(VALUE self, VALUE kind, VALUE year, VALUE a, VALUE b) {
  long y = NUM2LONG(year), x = NUM2LONG(a), z = NUM2LONG(b);
  int rm, rd, jd, ns, valid;
  if (y < -9999 || y > 9999 || x < -366 || x > 366 || z < -31 || z > 31)
    rb_raise(rb_eArgError, "date outside SDK range");
  switch (NUM2LONG(kind)) {
  case 0: valid = c_valid_civil_p((int)y, (int)x, (int)z, ITALY, &rm, &rd, &jd, &ns); break;
  case 1: valid = c_valid_ordinal_p((int)y, (int)x, ITALY, &rd, &jd, &ns); break;
  case 2: valid = c_valid_commercial_p((int)y, (int)x, (int)z, ITALY, &rm, &rd, &jd, &ns); break;
  case 3: valid = c_gregorian_leap_p((int)y); break;
  case 4: valid = c_julian_leap_p((int)y); break;
  default: rb_raise(rb_eArgError, "unknown date operation");
  }
  return valid ? Qtrue : Qfalse;
}
void Init_gruby_date(void) {
  rb_define_singleton_method(rb_define_class("Date", rb_cObject),
                             "__native_valid", g_date_valid, 4);
}
