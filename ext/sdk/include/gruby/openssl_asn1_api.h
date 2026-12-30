// Bind ossl_asn1.c to SDK arrays. Each row holds value, tag, class,
// tagging, indefinite length and unused bits. Slot 6 is the default tag
// supplied by the guest class when encoding.
#include "openssl_api.h"
static VALUE sym_UNIVERSAL = 1, sym_APPLICATION = 2, sym_CONTEXT_SPECIFIC = 3,
             sym_PRIVATE = 4, sym_EXPLICIT = 5, sym_IMPLICIT = 6;
static ID sivVALUE = 0, sivTAG = 1, sivTAG_CLASS = 2, sivTAGGING = 3,
          sivINDEFINITE_LENGTH = 4, sivUNUSED_BITS = 5;
VALUE gr_ssl_array(void);
VALUE gr_ssl_push(VALUE, VALUE);
VALUE gr_ssl_integer(long);
VALUE gr_asn1_set(VALUE, ID, VALUE);
VALUE gr_asn1_get(VALUE, ID);
VALUE gr_asn1_protect(const char *, VALUE, int *);
VALUE gr_asn1_bytes(const char *, long, int *);
void gr_asn1_error(const char *) __attribute__((noreturn));
#undef ossl_raise
#define ossl_raise(k, msg, ...) gr_asn1_error(msg)
#undef rb_ivar_set
#undef rb_attr_get
#define rb_ivar_set gr_asn1_set
#define rb_attr_get gr_asn1_get
#undef rb_obj_alloc
#define rb_obj_alloc(c) gr_ssl_array()
#undef CLASS_OF
#define CLASS_OF(v) (v)
#define rb_hash_lookup(h, v) gr_asn1_get(v, 6)
#define rb_class_superclass(v) Qnil
#undef SYMBOL_P
#define SYMBOL_P(v) ((v) >= 1 && (v) <= 6)
#undef rb_ary_new
#undef rb_ary_push
#define rb_ary_new() gr_ssl_array()
static inline VALUE gr_asn1_push(VALUE ary, VALUE item) {
  if (item >= sym_UNIVERSAL && item <= sym_PRIVATE)
    item = gr_ssl_integer(item);
  return gr_ssl_push(ary, item);
}
#define rb_ary_push gr_asn1_push
#undef rb_str_new4
#define rb_str_new4(s) (s)
#define ossl_to_der_if_possible(s) (s)
#undef INT2NUM
#undef INT2FIX
#undef LONG2NUM
#undef LEN2NUM
#define INT2NUM gr_ssl_integer
#define INT2FIX gr_ssl_integer
#define LONG2NUM gr_ssl_integer
#define LEN2NUM gr_ssl_integer
#define rb_protect(fn, obj, status) gr_asn1_protect(#fn, obj, status)
#define ossl_str_new gr_asn1_bytes
void gr_asn1_event(VALUE);
#define rb_yield(v) gr_asn1_event(v)
static VALUE ossl_asn1_traverse(VALUE, VALUE);
void gr_asn1_traverse(VALUE bytes) { ossl_asn1_traverse(Qnil, bytes); }

static VALUE ossl_asn1_decode(VALUE, VALUE);
static VALUE ossl_asn1_decode_all(VALUE, VALUE);
static VALUE to_der_internal(VALUE, int, int, VALUE);
VALUE gr_asn1_decode(VALUE bytes, int all) {
  return all ? ossl_asn1_decode_all(Qnil, bytes) : ossl_asn1_decode(Qnil, bytes);
}
VALUE gr_asn1_encode(VALUE row, int constructed, int indefinite, VALUE body) {
  return to_der_internal(row, constructed, indefinite, body);
}
