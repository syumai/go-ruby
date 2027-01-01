// The Wasm BigDecimal owns the Ruby object. Transfer finite decimals by
// split components. Never share a pointer to a Real between the two ABIs.
#include <ruby.h>
#include <sys/types.h>
#include "decimal_wire.h"
static gr_decimal_op g_compute;
_Noreturn void gr_dec_error(void) { rb_raise(rb_eArgError, "unsupported BigDecimal operation"); }
void *gr_dec_alloc(size_t n) {
  if (n > 8192) gr_dec_error();
  return memset(g_data_storage(n), 0, n);
}

static void g_decimal_read(VALUE parts, gr_decimal *out) {
  if (RARRAY_LEN(parts) != 4) rb_raise(rb_eArgError, "invalid decimal");
  int64_t sign = NUM2LL(rb_ary_entry(parts, 0));
  VALUE digits = rb_ary_entry(parts, 1);
  int64_t exponent = NUM2LL(rb_ary_entry(parts, 3));
  long len = RSTRING_LEN(digits);
  const char *s = RSTRING_PTR(digits);
  if ((sign != -1 && sign != 1) || len < 1 || len > 1143 ||
      NUM2LL(rb_ary_entry(parts, 2)) != 10)
    rb_raise(rb_eArgError, "decimal outside SDK range");
  out->sign = (int)sign;
  int pad = (int)((9 - exponent % 9) % 9);
  out->exponent = exponent / 9 + (exponent % 9 > 0);
  out->count = (size_t)(pad + len + 8) / 9;
  for (size_t i = 0; i < out->count * 9; ++i) {
    long j = (long)i - pad;
    int digit = j >= 0 && j < len ? s[j] - '0' : 0;
    if (digit < 0 || digit > 9) rb_raise(rb_eArgError, "invalid decimal digit");
    out->digits[i / 9] = out->digits[i / 9] * 10 + (unsigned)digit;
  }
}
static VALUE g_decimal(VALUE self, VALUE lhs, VALUE rhs, VALUE multiply) {
  gr_decimal a = {0}, b = {0}, c = {0};
  g_decimal_read(lhs, &a);
  g_decimal_read(rhs, &b);
  if (!RTEST(multiply)) return INT2NUM(g_compute(&a, &b, NULL));
  // VpMult adds the component exponents before normalizing the product.
  // Preserve the guest's overflow behavior even if normalization would
  // bring the result back into range.
  int64_t sum = a.exponent + b.exponent;
  if (sum > INT64_MAX / 9 || sum < (INT64_MIN + 8) / 9 + 1) return Qnil;
  g_compute(&a, &b, &c);
  // Leave room for one component when the guest parses the literal.
  int64_t blocks = c.exponent - (int64_t)c.count;
  if (blocks < INT64_MIN / 9 + 1) return Qnil;
  int64_t scale = blocks * 9;
  char text[9 * 256 + 32], *p = text;
  if (c.sign < 0) *p++ = '-';
  for (size_t i = 0; i < c.count; ++i)
    p += snprintf(p, 10, "%09u", (unsigned)c.digits[i]);
  snprintf(p, 31, "e%lld", (long long)scale);
  return rb_str_new_cstr(text);
}
void gr_dec_register(gr_decimal_op fn) {
  g_compute = fn;
  rb_define_singleton_method(rb_define_class("BigDecimal", rb_cObject),
                             "__native_decimal", g_decimal, 3);
}
