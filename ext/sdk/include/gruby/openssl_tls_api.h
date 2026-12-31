// Only the SDK dispatcher supplies the SSL pointer, never a guest VALUE.
#include "openssl_api.h"
#undef rb_str_new_cstr
static inline VALUE gr_tls_string(const char *s) { return gr_ssl_new(s, strlen(s)); }
#define rb_str_new_cstr(s) gr_tls_string(s)
#undef GetSSL
#define GetSSL(obj, ptr) ((ptr) = (SSL *)(obj))
#define ossl_pkey_wrap(key) ((VALUE)(key))
static VALUE ossl_ssl_tmp_key(VALUE);
EVP_PKEY *gr_tls_tmp_key(SSL *ssl) { return (EVP_PKEY *)ossl_ssl_tmp_key((VALUE)ssl); }
VALUE gr_tls_number(int);
#undef INT2NUM
#define INT2NUM(n) gr_tls_number(n)
static VALUE ossl_ssl_get_version(VALUE);
static VALUE ossl_ssl_pending(VALUE);
VALUE gr_tls_version(SSL *ssl) { return ossl_ssl_get_version((VALUE)ssl); }
VALUE gr_tls_pending(SSL *ssl) { return ossl_ssl_pending((VALUE)ssl); }

VALUE gr_ssl_array(void);
VALUE gr_ssl_push(VALUE, VALUE);
#undef rb_ary_new2
#undef rb_ary_push
#define rb_ary_new2(n) gr_ssl_array()
#define rb_ary_push gr_ssl_push
static VALUE ossl_ssl_get_cipher(VALUE);
#ifdef HAVE_SSL_GET0_PEER_SIGNATURE_NAME
static VALUE ossl_ssl_get_sigalg(VALUE);
static VALUE ossl_ssl_get_peer_sigalg(VALUE);
#endif
#ifdef HAVE_SSL_GET0_GROUP_NAME
static VALUE ossl_ssl_get_group(VALUE);
#endif
static VALUE ossl_ssl_get_finished(VALUE);
static VALUE ossl_ssl_get_peer_finished(VALUE);
static VALUE ossl_ssl_session_reused(VALUE);
VALUE gr_tls_info(SSL *ssl, int field) {
  switch (field) {
  case 36: return ossl_ssl_get_finished((VALUE)ssl);
  case 37: return ossl_ssl_get_peer_finished((VALUE)ssl);
  case 38: return ossl_ssl_session_reused((VALUE)ssl);
  case 20: return ossl_ssl_get_cipher((VALUE)ssl);
#ifdef HAVE_SSL_GET0_PEER_SIGNATURE_NAME
  case 21: return ossl_ssl_get_sigalg((VALUE)ssl);
  case 22: return ossl_ssl_get_peer_sigalg((VALUE)ssl);
#endif
#ifdef HAVE_SSL_GET0_GROUP_NAME
  case 23: return ossl_ssl_get_group((VALUE)ssl);
#endif
  default: gr_ssl_fail(0);
  }
}

static VALUE ossl_ssl_export_keying_material(int, VALUE *, VALUE);
VALUE gr_tls_export(SSL *ssl, VALUE label, VALUE length, VALUE context) {
  VALUE argv[] = {label, length, context};
  return ossl_ssl_export_keying_material(3, argv, (VALUE)ssl);
}

static VALUE ossl_ssl_cipher_to_ary(const SSL_CIPHER *);
VALUE gr_tls_ciphers(SSL *ssl) {
  STACK_OF(SSL_CIPHER) *list = SSL_get_ciphers(ssl);
  VALUE result = gr_ssl_array();
  for (int i = 0; i < sk_SSL_CIPHER_num(list); ++i)
    gr_ssl_push(result, ossl_ssl_cipher_to_ary(sk_SSL_CIPHER_value(list, i)));
  return result;
}

static VALUE ossl_ssl_alpn_protocol(VALUE);
VALUE gr_tls_alpn(SSL *ssl) { return ossl_ssl_alpn_protocol((VALUE)ssl); }
