// The Wasm BigDecimal owns the Ruby object. Transfer finite decimals by
// split components. Never share a pointer to a Real between the two ABIs.
#include <ruby.h>
#include <sys/types.h>
#define SIGNED_VALUE int64_t
#define FLEXIBLE_ARRAY_SIZE 256
#include "real.h"
#define BASE BIGDECIMAL_BASE
#define BASE_FIG BIGDECIMAL_COMPONENT_FIGURES
#define VP_EXPORT static
#define VpIsDefOP(c,a,b,op) (VpIsDef(a) && VpIsDef(b))
// The maximum input is 1143 digits plus 8 padding digits. The NTT branch
// cannot be reached, and exponents stay within +/- 2 million.
#define ntt_multiply(...) g_fail()
static int AddExponent(Real *a, SIGNED_VALUE n) {
  a->exponent += n;
  return 1;
}
static void VpAsgn(Real *c, Real *a, int sign) {
  *c = *a;
  if (sign < 0) c->sign = -c->sign;
}
#include "decimal_ops.h"

static void g_decimal_read(VALUE parts, Real *out) {
  if (RARRAY_LEN(parts) != 4) rb_raise(rb_eArgError, "invalid decimal");
  int64_t sign = NUM2LL(rb_ary_entry(parts, 0));
  VALUE digits = rb_ary_entry(parts, 1);
  int64_t exponent = NUM2LL(rb_ary_entry(parts, 3));
  long len = RSTRING_LEN(digits);
  const char *s = RSTRING_PTR(digits);
  if ((sign != -1 && sign != 1) || len < 1 || len > 1143 ||
      NUM2LL(rb_ary_entry(parts, 2)) != 10 || exponent < -1000000 || exponent > 1000000)
    rb_raise(rb_eArgError, "decimal outside SDK range");
  out->MaxPrec = FLEXIBLE_ARRAY_SIZE;
  VpSetSign(out, sign);
  int pad = (int)((9 - exponent % 9) % 9);
  out->exponent = (exponent + pad) / 9;
  out->Prec = (size_t)(pad + len + 8) / 9;
  for (size_t i = 0; i < out->Prec * 9; ++i) {
    long j = (long)i - pad;
    int digit = j >= 0 && j < len ? s[j] - '0' : 0;
    if (digit < 0 || digit > 9) rb_raise(rb_eArgError, "invalid decimal digit");
    out->frac[i / 9] = out->frac[i / 9] * 10 + (unsigned)digit;
  }
  VpNmlz(out);
}
static VALUE g_decimal(VALUE self, VALUE lhs, VALUE rhs, VALUE multiply) {
  Real a = {0}, b = {0}, c = {.MaxPrec = FLEXIBLE_ARRAY_SIZE};
  g_decimal_read(lhs, &a);
  g_decimal_read(rhs, &b);
  if (!RTEST(multiply)) return INT2NUM(VpComp(&a, &b));
  VpMult(&c, &a, &b);
  char text[9 * FLEXIBLE_ARRAY_SIZE + 32], *p = text;
  if (VpGetSign(&c) < 0) *p++ = '-';
  for (size_t i = 0; i < c.Prec; ++i)
    p += snprintf(p, 10, "%09u", (unsigned)c.frac[i]);
  snprintf(p, 31, "e%lld", (long long)(c.exponent - (SIGNED_VALUE)c.Prec) * 9);
  return rb_str_new_cstr(text);
}
void Init_gruby_bigdecimal(void) {
  rb_define_singleton_method(rb_define_class("BigDecimal", rb_cObject),
                             "__native_decimal", g_decimal, 3);
}
