// Compiled with ossl_ns_spki.c. Use a local output slot for construction
// and only native pointers validated by the dispatcher for later calls.
#include "openssl_api.h"
#undef TypedData_Get_Struct
#undef RTYPEDDATA_DATA
#undef ossl_want_uninitialized
#undef ossl_str_adjust
#define TypedData_Get_Struct(obj, type, desc, ptr) ((ptr) = (type *)(obj))
#define RTYPEDDATA_DATA(obj) (*(void **)(obj))
#define ossl_want_uninitialized(obj, type) do { if (RTYPEDDATA_DATA(obj)) gr_ssl_fail(0); } while (0)
#define ossl_str_adjust(str, p) gr_ssl_size(str, (char *)(p) - gr_ssl_ptr(str))
#define GetPKeyPtr(key) ((EVP_PKEY *)(key))
#define GetPrivPKeyPtr(key) ((EVP_PKEY *)(key))
#define ossl_pkey_check_public_key(k) do { if (EVP_PKEY_missing_parameters(k)) gr_ssl_fail(0); } while (0)
#define ossl_pkey_wrap(k) ((VALUE)(k))
VALUE gr_ssl_line(char *);
VALUE gr_ssl_output(BIO *);
VALUE gr_ssl_asn1_string(const ASN1_STRING *);
#define ossl_buf2str gr_ssl_line
#define ossl_membio2str gr_ssl_output
#define asn1str_to_str gr_ssl_asn1_string

static VALUE ossl_spki_initialize(int, VALUE *, VALUE);
static VALUE ossl_spki_to_der(VALUE);
static VALUE ossl_spki_to_pem(VALUE);
static VALUE ossl_spki_print(VALUE);
static VALUE ossl_spki_get_public_key(VALUE);
static VALUE ossl_spki_set_public_key(VALUE, VALUE);
static VALUE ossl_spki_get_challenge(VALUE);
static VALUE ossl_spki_set_challenge(VALUE, VALUE);
static VALUE ossl_spki_sign(VALUE, VALUE, VALUE);
static VALUE ossl_spki_verify(VALUE, VALUE);

NETSCAPE_SPKI *gr_spki_read(VALUE data) {
  void *ptr = NULL;
  ossl_spki_initialize(data ? 1 : 0, &data, (VALUE)&ptr);
  return ptr;
}
VALUE gr_spki_encode(NETSCAPE_SPKI *spki, int format) {
  if (format == 1) return ossl_spki_to_pem((VALUE)spki);
  if (format == 2) return ossl_spki_print((VALUE)spki);
  return ossl_spki_to_der((VALUE)spki);
}
EVP_PKEY *gr_spki_key(NETSCAPE_SPKI *spki) {
  return (EVP_PKEY *)ossl_spki_get_public_key((VALUE)spki);
}
VALUE gr_spki_challenge(NETSCAPE_SPKI *spki) {
  return ossl_spki_get_challenge((VALUE)spki);
}
void gr_spki_fields(NETSCAPE_SPKI *spki, EVP_PKEY *key, VALUE challenge) {
  ossl_spki_set_public_key((VALUE)spki, (VALUE)key);
  ossl_spki_set_challenge((VALUE)spki, challenge);
}
void gr_spki_sign(NETSCAPE_SPKI *spki, EVP_PKEY *key, VALUE digest) {
  ossl_spki_sign((VALUE)spki, (VALUE)key, digest);
}
VALUE gr_spki_verify(NETSCAPE_SPKI *spki, EVP_PKEY *key) {
  return ossl_spki_verify((VALUE)spki, (VALUE)key);
}
