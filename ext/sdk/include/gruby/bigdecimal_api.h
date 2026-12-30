#include <bigdecimal.h>
#include "mri.h"
#undef HAVE_RB_EXT_RACTOR_SAFE
#undef rb_define_global_function
#define rb_define_global_function(...) ((void)0)
#define rb_define_singleton_method(...) ((void)0)
#define rb_undef_alloc_func(...) ((void)0)
void gr_dec_error(void) __attribute__((noreturn));
void *gr_dec_alloc(size_t);
#define rb_data_typed_object_zalloc(k,n,t) ((VALUE)gr_dec_alloc(n))
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(v,ty,t,p) ((p) = (ty *)(v))
#undef RB_OBJ_FREEZE
#define RB_OBJ_FREEZE(v) ((void)0)
#undef rb_typeddata_is_kind_of
#define rb_typeddata_is_kind_of(v,t) ((v) != Qnil)
#undef TYPE
#define TYPE(v) T_DATA
#define rb_thread_local_aref(...) Qnil
#define rb_thread_local_aset(...) Qnil
#define rb_raise(...) gr_dec_error()
#undef rb_funcall
#define rb_funcall(...) (gr_dec_error(),Qnil)
// Init_bigdecimal creates these literals before the VM can run Ruby code.
static VALUE gr_dec_literal(const char *s) {
  Real *r = gr_dec_alloc(sizeof(Real) + sizeof(DECDIG));
  r->MaxPrec = 1;
  if (!strcmp(s, "+0") || !strcmp(s, "-0")) VpSetZero(r, *s == '-' ? -1 : 1);
  else if (!strcmp(s, "-Infinity") || !strcmp(s, "+Infinity")) VpSetInf(r, *s == '-' ? -1 : 1);
  else if (!strcmp(s, "NaN")) VpSetNaN(r);
  else gr_dec_error();
  return (VALUE)r;
}
#undef rb_str_new_cstr
#define rb_str_new_cstr gr_dec_literal
#undef rb_scan_args
#define rb_scan_args(n,a,fmt,...) gr_dec_args(n,a,(VALUE *[]){__VA_ARGS__})
static inline int gr_dec_args(int n, VALUE *a, VALUE **out) {
  if (n != 1) gr_dec_error();
  *out[0] = a[0];
  return 1;
}
#define rb_opts_exception_p gr_dec_exception
static inline int gr_dec_exception(VALUE opts, int default_value) {return default_value;}
#undef rb_eTypeError
#define rb_eTypeError Qnil
#define rb_exc_new_str(...) Qnil
#define rb_exc_raise(...) gr_dec_error()
#define rb_inspect(...) (gr_dec_error(),Qnil)
#define rb_num_coerce_bin(...) (gr_dec_error(),Qnil)
#define rb_str_cat(...) (gr_dec_error(),Qnil)
#define rb_str_dup(...) (gr_dec_error(),Qnil)
#define ruby_xcalloc calloc
#define ruby_xfree free
#include "decimal_wire.h"
static VALUE BigDecimal_mult(VALUE, VALUE);
static Real *gr_dec_input(const gr_decimal *src) {
  _Static_assert(sizeof(DECDIG) == sizeof(uint32_t) && BIGDECIMAL_COMPONENT_FIGURES == 9,
                 "unexpected BigDecimal component size");
  Real *r = gr_dec_alloc(sizeof(Real) + src->count * sizeof(DECDIG));
  r->MaxPrec = r->Prec = src->count;
  r->exponent = src->exponent;
  VpSetSign(r, src->sign);
  memcpy(r->frac, src->digits, src->count * sizeof(DECDIG));
  VpNmlz(r);
  return r;
}
static int gr_dec_compute(const gr_decimal *lhs, const gr_decimal *rhs, gr_decimal *out) {
  Real *a = gr_dec_input(lhs), *b = gr_dec_input(rhs);
  if (!out) return VpComp(a, b);
  Real *r = (Real *)BigDecimal_mult((VALUE)a, (VALUE)b);
  if (!VpIsDef(r) || r->Prec > 256) gr_dec_error();
  out->sign = VpGetSign(r);
  out->count = r->Prec;
  out->exponent = r->exponent;
  memcpy(out->digits, r->frac, r->Prec * sizeof(DECDIG));
  return 0;
}
#undef rb_define_method
#define rb_define_method(m,n,f,a) do { \
  if (!strcmp(n, "*")) gr_dec_register(gr_dec_compute); \
} while (0)
