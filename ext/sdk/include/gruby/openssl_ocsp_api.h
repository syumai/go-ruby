// These entry points are compiled in ossl_ocsp.c. Object arguments here
// are native pointers decoded by the dispatcher, never guest handles.
#include "openssl_api.h"
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(obj, type, desc, ptr) ((ptr) = (type *)(obj))
#undef ossl_str_adjust
#define ossl_str_adjust(str, p) gr_ssl_size(str, (char *)(p) - gr_ssl_ptr(str))
#undef INT2NUM
VALUE gr_ocsp_integer(int);
#define INT2NUM(n) gr_ocsp_integer(n)
#define GetX509CertPtr(v) ((X509 *)(v))
#define GetPrivPKeyPtr(v) ((EVP_PKEY *)(v))
#define GetX509StorePtr(v) ((X509_STORE *)(v))
STACK_OF(X509) *gr_message_take_chain(void);
#define ossl_x509_ary2sk(v) gr_message_take_chain()
#define ossl_cb_state_begin() ((void)0)
#define ossl_cb_state_end() 0

static VALUE ossl_ocspcid_to_der(VALUE);
static VALUE ossl_ocspreq_to_der(VALUE);
static VALUE ossl_ocspbres_to_der(VALUE);
static VALUE ossl_ocspsres_to_der(VALUE);
static VALUE ossl_ocspres_to_der(VALUE);
static VALUE ossl_ocspreq_signed_p(VALUE);
static VALUE ossl_ocspreq_add_nonce(int, VALUE *, VALUE);
static VALUE ossl_ocspreq_add_certid(VALUE, VALUE);
static VALUE ossl_ocspreq_check_nonce(VALUE, VALUE);
static VALUE ossl_ocspbres_add_nonce(int, VALUE *, VALUE);
static VALUE ossl_ocspbres_copy_nonce(VALUE, VALUE);
static VALUE ossl_ocspreq_sign(int, VALUE *, VALUE);
static VALUE ossl_ocspbres_sign(int, VALUE *, VALUE);
static VALUE ossl_ocspreq_verify(int, VALUE *, VALUE);
static VALUE ossl_ocspbres_verify(int, VALUE *, VALUE);
static VALUE ossl_ocspsres_check_validity(int, VALUE *, VALUE);
static VALUE ossl_ocspres_status(VALUE);

VALUE gr_ocsp_der(int kind, void *ptr) {
  switch (kind) {
  case 0: return ossl_ocspcid_to_der((VALUE)ptr);
  case 1: return ossl_ocspreq_to_der((VALUE)ptr);
  case 2: return ossl_ocspbres_to_der((VALUE)ptr);
  case 3: return ossl_ocspsres_to_der((VALUE)ptr);
  case 4: return ossl_ocspres_to_der((VALUE)ptr);
  default: gr_ssl_fail(0);
  }
}
VALUE gr_ocsp_signed(OCSP_REQUEST *req) { return ossl_ocspreq_signed_p((VALUE)req); }
VALUE gr_ocsp_status(OCSP_RESPONSE *res) { return ossl_ocspres_status((VALUE)res); }
void gr_ocsp_add_id(OCSP_REQUEST *req, OCSP_CERTID *id) {
  ossl_ocspreq_add_certid((VALUE)req, (VALUE)id);
}
void gr_ocsp_nonce(int basic, void *ptr, VALUE nonce) {
  if (basic) ossl_ocspbres_add_nonce(1, &nonce, (VALUE)ptr);
  else ossl_ocspreq_add_nonce(1, &nonce, (VALUE)ptr);
}
VALUE gr_ocsp_copy(OCSP_BASICRESP *res, OCSP_REQUEST *req) {
  return ossl_ocspbres_copy_nonce((VALUE)res, (VALUE)req);
}
VALUE gr_ocsp_check(OCSP_REQUEST *req, OCSP_BASICRESP *res) {
  return ossl_ocspreq_check_nonce((VALUE)req, (VALUE)res);
}
VALUE gr_ocsp_valid(OCSP_SINGLERESP *res, VALUE skew, VALUE age) {
  VALUE args[] = {skew, age};
  return ossl_ocspsres_check_validity(2, args, (VALUE)res);
}
void gr_ocsp_sign(int basic, void *ptr, X509 *cert, EVP_PKEY *key,
                  VALUE chain, VALUE flags, VALUE digest) {
  VALUE args[] = {(VALUE)cert, (VALUE)key, chain, flags, digest};
  if (basic) ossl_ocspbres_sign(5, args, (VALUE)ptr);
  else ossl_ocspreq_sign(5, args, (VALUE)ptr);
}
VALUE gr_ocsp_verify(int basic, void *ptr, X509_STORE *store, VALUE flags) {
  VALUE args[] = {Qtrue, (VALUE)store, flags};
  return basic ? ossl_ocspbres_verify(3, args, (VALUE)ptr)
               : ossl_ocspreq_verify(3, args, (VALUE)ptr);
}

// Construction is the only operation that writes a typed data slot.
// Its receiver is a local, zero-initialized output slot.
#undef RTYPEDDATA_DATA
#define RTYPEDDATA_DATA(obj) (*(void **)(obj))
#undef ossl_want_uninitialized
#define ossl_want_uninitialized(obj, type) do { if (RTYPEDDATA_DATA(obj)) gr_ssl_fail(0); } while (0)
#define ossl_to_der_if_possible(obj) (obj)
static VALUE ossl_ocspcid_initialize(int, VALUE *, VALUE);
static VALUE ossl_ocspcid_get_issuer_name_hash(VALUE);
static VALUE ossl_ocspcid_get_issuer_key_hash(VALUE);
static VALUE ossl_ocspcid_cmp(VALUE, VALUE);
static VALUE ossl_ocspcid_cmp_issuer(VALUE, VALUE);
OCSP_CERTID *gr_ocsp_create_id(X509 *subject, X509 *issuer, VALUE digest) {
  void *ptr = NULL;
  VALUE args[] = {(VALUE)subject, (VALUE)issuer, digest};
  ossl_ocspcid_initialize(3, args, (VALUE)&ptr);
  return ptr;
}
VALUE gr_ocsp_hash(OCSP_CERTID *cid, int key) {
  return key ? ossl_ocspcid_get_issuer_key_hash((VALUE)cid)
             : ossl_ocspcid_get_issuer_name_hash((VALUE)cid);
}
VALUE gr_ocsp_compare(OCSP_CERTID *cid, OCSP_CERTID *other, int issuer) {
  return issuer ? ossl_ocspcid_cmp_issuer((VALUE)cid, (VALUE)other)
                : ossl_ocspcid_cmp((VALUE)cid, (VALUE)other);
}

// The dispatcher normalizes relative timestamps once before replay. The
// upstream method owns and frees the resulting ASN1_TIME values.
static VALUE gr_ocsp_time(VALUE arg, int *status) {
  ASN1_TIME *t = ASN1_TIME_set(NULL, *(const time_t *)arg);
  *status = !t;
  return (VALUE)t;
}
#undef rb_protect
#define rb_protect(fn, arg, status) gr_ocsp_time(arg, status)
static VALUE ossl_ocspbres_add_status(VALUE, VALUE, VALUE, VALUE, VALUE, VALUE, VALUE, VALUE);
void gr_ocsp_add_status(OCSP_BASICRESP *res, OCSP_CERTID *id, VALUE status,
                        VALUE reason, time_t *times, int has_next) {
  ossl_ocspbres_add_status((VALUE)res, (VALUE)id, status, reason, (VALUE)&times[0],
                           (VALUE)&times[1], has_next ? (VALUE)&times[2] : Qnil, Qnil);
}
