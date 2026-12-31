// A DH object exports domain parameters even when it holds a key pair.
#include "openssl_api.h"
#undef GetPKey
#define GetPKey(v, key) ((key) = (EVP_PKEY *)(v))
BIGNUM *gr_key_param_bn(const BIGNUM *);
#define ossl_bn_new(n) ((VALUE)gr_key_param_bn(n))
static VALUE ossl_dh_get_p(VALUE);
static VALUE ossl_dh_get_g(VALUE);
static VALUE ossl_dh_get_q(VALUE);
static VALUE ossl_dh_get_pub_key(VALUE);
static VALUE ossl_dh_get_priv_key(VALUE);
// d2i_KeyParams can return a legacy key without provider parameters.
VALUE gr_dh_component(EVP_PKEY *key, const char *name) {
  if (!strcmp(name, "p")) return ossl_dh_get_p((VALUE)key);
  if (!strcmp(name, "g")) return ossl_dh_get_g((VALUE)key);
  if (!strcmp(name, "q")) return ossl_dh_get_q((VALUE)key);
  if (!strcmp(name, "pub")) return ossl_dh_get_pub_key((VALUE)key);
  if (!strcmp(name, "priv")) return ossl_dh_get_priv_key((VALUE)key);
  gr_ssl_fail(0);
}
VALUE gr_ssl_output(BIO *);
#define ossl_membio2str gr_ssl_output
#undef ossl_str_adjust
#define ossl_str_adjust(s, p) gr_ssl_size((s), (char *)(p) - gr_ssl_ptr(s))
static VALUE ossl_dh_export(VALUE);
static VALUE ossl_dh_to_der(VALUE);
static VALUE ossl_dh_check_params(VALUE);
VALUE gr_dh_export(EVP_PKEY *key, int pem) {
  return pem ? ossl_dh_export((VALUE)key) : ossl_dh_to_der((VALUE)key);
}
VALUE gr_dh_check(EVP_PKEY *key) {
  return ossl_dh_check_params((VALUE)key);
}
