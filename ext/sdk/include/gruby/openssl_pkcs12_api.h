// Called only with SDK-decoded keys and certificates. The guest retains DER
// and Ruby attributes. No native wrapper survives the dispatcher call.
#include "openssl_api.h"
PKCS12 **gr_p12_slot(void);
STACK_OF(X509) *gr_p12_take_chain(void);
void gr_p12_key(EVP_PKEY *);
int gr_p12_cert(X509 *);
int gr_p12_chain(STACK_OF(X509) *);

#undef ossl_want_uninitialized
#define ossl_want_uninitialized(...) ((void)0)
#undef TypedData_Wrap_Struct
#define TypedData_Wrap_Struct(...) ((VALUE)gr_p12_slot())
#undef RTYPEDDATA_DATA
#define RTYPEDDATA_DATA(o) (*gr_p12_slot())
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(o, t, d, p) ((p) = *gr_p12_slot())
#undef rb_check_frozen
#define rb_check_frozen(o) ((void)0)
#undef rb_iv_set
#define rb_iv_set(o, k, v) ((void)(v))
#define GetPKeyPtr(k) ((EVP_PKEY *)(k))
#define GetX509CertPtr(c) ((X509 *)(c))
#define ossl_x509_ary2sk(ca) gr_p12_take_chain()
#define ossl_obj2bio(v) gr_p12_bio(*(v))
static BIO *gr_p12_bio(VALUE v) {
  BIO *bio = BIO_new_mem_buf(RSTRING_PTR(v), RSTRING_LENINT(v));
  if (!bio) gr_ssl_fail(0);
  return bio;
}

// PKCS12_parse transfers key ownership. The extension frees its original
// certificate and stack after these callbacks, so retain references.
#undef rb_protect
#define rb_protect(fn, arg, status) gr_capture_##fn(arg, status)
static VALUE gr_capture_ossl_pkey_wrap_i(VALUE key, int *status) {
  gr_p12_key((EVP_PKEY *)key);
  return Qnil;
}
static VALUE gr_capture_ossl_x509_new_i(VALUE cert, int *status) {
  if (!gr_p12_cert((X509 *)cert)) *status = 1;
  return Qnil;
}
static VALUE gr_capture_ossl_x509_sk2ary_i(VALUE chain, int *status) {
  if (!gr_p12_chain((STACK_OF(X509) *)chain)) *status = 1;
  return Qnil;
}

static VALUE ossl_pkcs12_s_create(int, VALUE *, VALUE);
static VALUE ossl_pkcs12_initialize(int, VALUE *, VALUE);
static VALUE ossl_pkcs12_to_der(VALUE);
static VALUE pkcs12_set_mac(int, VALUE *, VALUE);
VALUE gr_p12_op(int op, VALUE *args) {
  VALUE view = (VALUE)gr_p12_slot();
  switch (op) {
    case 0: ossl_pkcs12_initialize(2, args, view); return Qnil;
    case 1: ossl_pkcs12_s_create(10, args, Qnil); break;
    case 2: pkcs12_set_mac(4, args, view); break;
    default: gr_ssl_fail(0);
  }
  return ossl_pkcs12_to_der(view);
}
