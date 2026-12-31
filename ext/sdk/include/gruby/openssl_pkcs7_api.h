// Included in the unmodified ossl_pkcs7.c. Only the typed wrappers below
// receive native pointers. Allocations belong to the current dispatch.
#include "openssl_api.h"
void **gr_p7_slot(void);
void gr_p7_attribute(const char *, VALUE);
STACK_OF(X509) *gr_message_take_chain(void);
VALUE gr_ssl_output(BIO *);
static BIO *gr_p7_input(VALUE *v) {
  BIO *in = BIO_new_mem_buf(gr_ssl_ptr(*v), (int)gr_ssl_len(*v));
  if (!in) gr_ssl_fail(0);
  return in;
}
static int gr_p7_no_prompt(char *buf, int size, int rw, void *arg) { return -1; }
static inline VALUE gr_p7_string(const char *s) { return gr_ssl_new(s, strlen(s)); }
#undef TypedData_Get_Struct
#undef TypedData_Wrap_Struct
#undef RTYPEDDATA_DATA
#undef ossl_want_uninitialized
#undef rb_iv_set
#undef rb_iv_get
#undef rb_ivar_set
#undef rb_str_new_cstr
#undef ossl_str_adjust
#define TypedData_Get_Struct(obj, type, desc, ptr) ((ptr) = (type *)(obj))
#define TypedData_Wrap_Struct(...) ((VALUE)gr_p7_slot())
#define RTYPEDDATA_DATA(obj) (*(void **)(obj))
#define ossl_want_uninitialized(obj, type) do { if (RTYPEDDATA_DATA(obj)) gr_ssl_fail(0); } while (0)
#define rb_iv_set(o, name, v) gr_p7_attribute(name, v)
#define rb_iv_get(o, name) Qnil
#define rb_ivar_set(o, name, v) ((void)0)
#define rb_str_new_cstr(s) gr_p7_string(s)
#define ossl_str_adjust(str, p) gr_ssl_size(str, (char *)(p) - gr_ssl_ptr(str))
#define ossl_obj2bio gr_p7_input
#define ossl_membio2str gr_ssl_output
#define ossl_to_der_if_possible(arg) (arg)
#define PEM_read_bio_PKCS7(in, obj, cb, arg) PEM_read_bio_PKCS7(in, obj, gr_p7_no_prompt, NULL)
#define GetX509CertPtr(v) ((X509 *)(v))
#define GetPrivPKeyPtr(v) ((EVP_PKEY *)(v))
#define GetX509StorePtr(v) ((X509_STORE *)(v))
#define ossl_evp_cipher_fetch(v, holder) ((const EVP_CIPHER *)(v))
#define ossl_protect_x509_ary2sk(certs, status) gr_message_take_chain()
#define ossl_cb_state_begin() ((void)0)
#define ossl_cb_state_end() 0

static VALUE ossl_pkcs7_initialize(int, VALUE *, VALUE);
static VALUE ossl_pkcs7_s_read_smime(VALUE, VALUE);
static VALUE ossl_pkcs7_s_write_smime(int, VALUE *, VALUE);
static VALUE ossl_pkcs7_s_sign(int, VALUE *, VALUE);
static VALUE ossl_pkcs7_s_encrypt(int, VALUE *, VALUE);
static VALUE ossl_pkcs7_decrypt(int, VALUE *, VALUE);
static VALUE ossl_pkcs7_verify(int, VALUE *, VALUE);
static VALUE ossl_pkcs7_to_der(VALUE);
static VALUE ossl_pkcs7_to_pem(VALUE);
static VALUE ossl_pkcs7_to_text(VALUE);
static VALUE ossl_pkcs7_get_detached(VALUE);
static VALUE ossl_pkcs7_add_data(VALUE, VALUE);
static VALUE ossl_pkcs7_add_signer(VALUE, VALUE);
static VALUE ossl_pkcs7_add_certificate(VALUE, VALUE);
static STACK_OF(X509) *pkcs7_get_certs(VALUE);
static STACK_OF(X509_CRL) *pkcs7_get_crls(VALUE);

void gr_p7_read(VALUE data, int smime) {
  if (smime) ossl_pkcs7_s_read_smime(Qnil, data);
  else ossl_pkcs7_initialize(1, &data, (VALUE)gr_p7_slot());
}
void gr_p7_sign(X509 *cert, EVP_PKEY *key, VALUE data, VALUE flags) {
  VALUE args[] = {(VALUE)cert, (VALUE)key, data, Qtrue, flags};
  ossl_pkcs7_s_sign(5, args, Qnil);
}
void gr_p7_encrypt(VALUE data, const EVP_CIPHER *cipher, VALUE flags) {
  VALUE args[] = {Qtrue, data, (VALUE)cipher, flags};
  ossl_pkcs7_s_encrypt(4, args, Qnil);
}
VALUE gr_p7_decrypt(PKCS7 *obj, EVP_PKEY *key, X509 *cert, VALUE flags) {
  VALUE args[] = {(VALUE)key, (VALUE)cert, flags};
  return ossl_pkcs7_decrypt(3, args, (VALUE)obj);
}
VALUE gr_p7_verify(PKCS7 *obj, X509_STORE *store, VALUE data, VALUE flags) {
  VALUE args[] = {Qtrue, (VALUE)store, data, flags};
  return ossl_pkcs7_verify(4, args, (VALUE)obj);
}
VALUE gr_p7_smime(PKCS7 *obj, VALUE data, VALUE flags) {
  VALUE args[] = {(VALUE)obj, data, flags};
  return ossl_pkcs7_s_write_smime(3, args, Qnil);
}
VALUE gr_p7_encode(PKCS7 *obj, int format) {
  if (format == 1) return ossl_pkcs7_to_pem((VALUE)obj);
  if (format == 2) return ossl_pkcs7_to_text((VALUE)obj);
  return ossl_pkcs7_to_der((VALUE)obj);
}
VALUE gr_p7_detached(PKCS7 *obj) { return ossl_pkcs7_get_detached((VALUE)obj); }
void gr_p7_data(PKCS7 *obj, VALUE data) { ossl_pkcs7_add_data((VALUE)obj, data); }
void gr_p7_add_signer(PKCS7 *obj, PKCS7_SIGNER_INFO *si) {
  ossl_pkcs7_add_signer((VALUE)obj, (VALUE)si);
}
void gr_p7_add_cert(PKCS7 *obj, X509 *cert) { ossl_pkcs7_add_certificate((VALUE)obj, (VALUE)cert); }
STACK_OF(X509) *gr_p7_certs(PKCS7 *obj) { return pkcs7_get_certs((VALUE)obj); }
STACK_OF(X509_CRL) *gr_p7_crls(PKCS7 *obj) { return pkcs7_get_crls((VALUE)obj); }
