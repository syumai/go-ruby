// Keep the large-year and coercion paths in Wasm date_core. Bound the
// integer arguments before entering the upstream C calendar primitives.
#include <ruby.h>
#include <assert.h>
#include <math.h>
#define ITALY 2299161
typedef uintptr_t (*gr_date_validator)(int, uintptr_t *, uintptr_t);
typedef uintptr_t (*gr_date_leap)(uintptr_t, uintptr_t);
static gr_date_validator g_validators[3];
static gr_date_leap g_leaps[2];
static uintptr_t g_date_true;
static int (*c_jd_to_wday)(int);
static void (*c_jd_to_ordinal)(int, double, int *, int *);
static void (*c_jd_to_commercial)(int, double, int *, int *, int *);
_Noreturn void gr_date_error(void) { rb_raise(rb_eArgError, "date outside SDK range"); }
static uintptr_t g_fixnum(long n) { return ((uintptr_t)n << 1) | 1; }

static VALUE g_date_valid(VALUE self, VALUE kind, VALUE year, VALUE a, VALUE b) {
  long y = NUM2LONG(year), x = NUM2LONG(a), z = NUM2LONG(b);
  long op = NUM2LONG(kind);
  if (op < 0 || op > 4 || y < -9999 || y > 9999 || x < -366 || x > 366 || z < -31 || z > 31)
    gr_date_error();
  uintptr_t args[] = {g_fixnum(y), g_fixnum(x), g_fixnum(z)};
  uintptr_t result = op >= 3 ? g_leaps[op-3](0, args[0])
                             : g_validators[op](op == 1 ? 2 : 3, args, 0);
  return result == g_date_true ? Qtrue : Qfalse;
}
static VALUE g_date_field(VALUE self, VALUE day, VALUE reform, VALUE field) {
  long jd = NUM2LONG(day), start = NUM2LONG(reform);
  if (jd < 0 || jd > 5373484 || (start != ITALY && start != 2361222))
    rb_raise(rb_eArgError, "date outside SDK range");
  int y, w, d;
  long op = NUM2LONG(field);
  if (op == 0) return INT2NUM(c_jd_to_wday((int)jd));
  if (op == 1) {
    c_jd_to_ordinal((int)jd, start, &y, &d);
    return INT2NUM(d);
  }
  if (op < 2 || op > 4) rb_raise(rb_eArgError, "unknown date field");
  c_jd_to_commercial((int)jd, start, &y, &w, &d);
  return INT2NUM(op == 2 ? y : op == 3 ? w : d);
}

void gr_date_register(gr_date_validator civil, gr_date_validator ordinal,
                      gr_date_validator commercial, gr_date_leap gregorian,
                      gr_date_leap julian, uintptr_t truth, int (*weekday)(int),
                      void (*yday)(int, double, int *, int *),
                      void (*iso)(int, double, int *, int *, int *)) {
  g_validators[0] = civil;
  g_validators[1] = ordinal;
  g_validators[2] = commercial;
  g_leaps[0] = gregorian;
  g_leaps[1] = julian;
  g_date_true = truth;
  c_jd_to_wday = weekday;
  c_jd_to_ordinal = yday;
  c_jd_to_commercial = iso;
  VALUE date = rb_define_class("Date", rb_cObject);
  rb_define_singleton_method(date, "__native_field", g_date_field, 3);
  rb_define_singleton_method(date,
                             "__native_valid", g_date_valid, 4);
}
