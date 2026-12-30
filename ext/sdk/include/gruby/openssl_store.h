#include <openssl/x509v3.h>

extern void gr_store_result(X509_STORE_CTX *, word *);

static void g_store_settings(X509_VERIFY_PARAM *param, VALUE settings) {
  Check_Type(settings, T_ARRAY);
  if (!param || RARRAY_LEN(settings) != 4) gr_ssl_fail(0);
  VALUE purpose = rb_ary_entry(settings, 1), trust = rb_ary_entry(settings, 2);
  VALUE time = rb_ary_entry(settings, 3);
  long flags = NUM2LONG(rb_ary_entry(settings, 0));
  if (flags < 0 || !X509_VERIFY_PARAM_set_flags(param, flags)) gr_ssl_fail(0);
  if (!NIL_P(purpose) && !X509_VERIFY_PARAM_set_purpose(param, NUM2INT(purpose))) gr_ssl_fail(0);
  if (!NIL_P(trust) && !X509_VERIFY_PARAM_set_trust(param, NUM2INT(trust))) gr_ssl_fail(0);
  if (!NIL_P(time)) X509_VERIFY_PARAM_set_time(param, NUM2LONG(time));
}

// No host lookup methods or paths. Only the explicitly supplied anchors
// are trusted. Untrusted intermediates are kept alive until context cleanup.
static VALUE g_store_verify(VALUE self, VALUE anchors, VALUE leaf, VALUE intermediates, VALUE settings) {
  gr_ssl_reset();
  ERR_clear_error();
  Check_Type(anchors, T_ARRAY);
  Check_Type(intermediates, T_ARRAY);
  Check_Type(leaf, T_STRING);
  if (RARRAY_LEN(anchors) > 256 || RARRAY_LEN(intermediates) > 64)
    rb_raise(rb_eArgError, "too many certificates");
  g_crypto *s = g_crypto_state();
  s->store = X509_STORE_new();
  s->verify = X509_STORE_CTX_new();
  s->untrusted = sk_X509_new_null();
  if (!s->store || !s->verify || !s->untrusted) gr_ssl_fail(0);
  for (int trusted = 0; trusted <= 1; ++trusted) {
    VALUE list = trusted ? anchors : intermediates;
    for (long i = 0; i < RARRAY_LEN(list); ++i) {
      VALUE der = rb_ary_entry(list, i);
      Check_Type(der, T_STRING);
      X509 *cert = g_cert_build(der, 1);
      if (trusted) {
        if (!X509_STORE_add_cert(s->store, cert)) gr_ssl_fail(0);
        X509_free(cert);
      } else if (!sk_X509_push(s->untrusted, cert)) {
        gr_ssl_fail(0);
      }
      s->certs[1] = NULL;
    }
  }
  X509 *target = g_cert_build(leaf, 0);
  if (X509_STORE_CTX_init(s->verify, s->store, target, s->untrusted) != 1) gr_ssl_fail(0);
  g_store_settings(X509_STORE_CTX_get0_param(s->verify), settings);
  int ok = X509_verify_cert(s->verify);
  if (ok < 0) gr_ssl_fail(0);
  word result[3];
  gr_store_result(s->verify, result);
  STACK_OF(X509) *chain = X509_STORE_CTX_get0_chain(s->verify);
  VALUE ders = rb_ary_new();
  for (int i = 0; i < sk_X509_num(chain); ++i)
    rb_ary_push(ders, (VALUE)gr_cert_op(sk_X509_value(chain, i), 0, NULL, 0));
  X509 *current = X509_STORE_CTX_get_current_cert(s->verify);
  VALUE current_der = current ? (VALUE)gr_cert_op(current, 0, NULL, 0) : Qnil;
  gr_ssl_reset();
  ERR_clear_error();
  return rb_ary_new_from_args(6, ok == 1 ? Qtrue : Qfalse,
      (VALUE)result[0], (VALUE)result[1], (VALUE)result[2], ders, current_der);
}

#define G_STORE_CONST(prefix, name) rb_ary_push(values, rb_ary_new_from_args(2, \
    rb_str_new_cstr(#name), LONG2NUM(prefix##name)))
static VALUE g_store_constants(VALUE self) {
  VALUE values = rb_ary_new();
  G_STORE_CONST(X509_, V_OK);
  G_STORE_CONST(X509_, V_ERR_CERT_HAS_EXPIRED);
  G_STORE_CONST(X509_, V_ERR_CERT_NOT_YET_VALID);
  G_STORE_CONST(X509_, V_ERR_SELF_SIGNED_CERT_IN_CHAIN);
  G_STORE_CONST(X509_, V_ERR_UNABLE_TO_GET_ISSUER_CERT_LOCALLY);
  G_STORE_CONST(X509_, V_ERR_UNABLE_TO_GET_ISSUER_CERT);
  G_STORE_CONST(X509_, V_ERR_UNABLE_TO_GET_CRL);
  G_STORE_CONST(X509_, V_ERR_APPLICATION_VERIFICATION);
  G_STORE_CONST(X509_, V_ERR_CERT_REVOKED);
  G_STORE_CONST(X509_, V_ERR_CRL_HAS_EXPIRED);
  G_STORE_CONST(X509_, V_ERR_DEPTH_ZERO_SELF_SIGNED_CERT);
  G_STORE_CONST(X509_, V_ERR_INVALID_PURPOSE);
  G_STORE_CONST(X509_, V_ERR_HOSTNAME_MISMATCH);
  G_STORE_CONST(X509_, PURPOSE_SSL_CLIENT);
  G_STORE_CONST(X509_, PURPOSE_SSL_SERVER);
  G_STORE_CONST(X509_, PURPOSE_CRL_SIGN);
  G_STORE_CONST(X509_, PURPOSE_ANY);
  G_STORE_CONST(X509_, TRUST_SSL_CLIENT);
  G_STORE_CONST(X509_, TRUST_SSL_SERVER);
  G_STORE_CONST(X509_, V_FLAG_CRL_CHECK);
  G_STORE_CONST(X509_, V_FLAG_CRL_CHECK_ALL);
  G_STORE_CONST(X509_, V_FLAG_X509_STRICT);
  G_STORE_CONST(X509_, V_FLAG_PARTIAL_CHAIN);
  G_STORE_CONST(X509_, V_FLAG_TRUSTED_FIRST);
  G_STORE_CONST(X509_, V_FLAG_NO_CHECK_TIME);
  return values;
}
static VALUE g_ssl_constants(VALUE self) {
  VALUE values = rb_ary_new();
#ifdef SSL_OP_ALLOW_CLIENT_RENEGOTIATION
  G_STORE_CONST(SSL_, OP_ALLOW_CLIENT_RENEGOTIATION);
#endif
#ifdef SSL_OP_CLEANSE_PLAINTEXT
  G_STORE_CONST(SSL_, OP_CLEANSE_PLAINTEXT);
#endif
#ifdef SSL_OP_DISABLE_TLSEXT_CA_NAMES
  G_STORE_CONST(SSL_, OP_DISABLE_TLSEXT_CA_NAMES);
#endif
#ifdef SSL_OP_ENABLE_KTLS
  G_STORE_CONST(SSL_, OP_ENABLE_KTLS);
#endif
#ifdef SSL_OP_ENABLE_MIDDLEBOX_COMPAT
  G_STORE_CONST(SSL_, OP_ENABLE_MIDDLEBOX_COMPAT);
#endif
#ifdef SSL_OP_IGNORE_UNEXPECTED_EOF
  G_STORE_CONST(SSL_, OP_IGNORE_UNEXPECTED_EOF);
#endif
#ifdef SSL_OP_NO_ANTI_REPLAY
  G_STORE_CONST(SSL_, OP_NO_ANTI_REPLAY);
#endif
#ifdef SSL_OP_PRIORITIZE_CHACHA
  G_STORE_CONST(SSL_, OP_PRIORITIZE_CHACHA);
#endif
#ifdef SSL_OP_NO_TICKET
  G_STORE_CONST(SSL_, OP_NO_TICKET);
#endif
#ifdef SSL_OP_NO_RENEGOTIATION
  G_STORE_CONST(SSL_, OP_NO_RENEGOTIATION);
#endif
#ifdef SSL_OP_CIPHER_SERVER_PREFERENCE
  G_STORE_CONST(SSL_, OP_CIPHER_SERVER_PREFERENCE);
#endif
#ifdef SSL_OP_NO_SSLv2
  G_STORE_CONST(SSL_, OP_NO_SSLv2);
#endif
#ifdef SSL_OP_NO_SSLv3
  G_STORE_CONST(SSL_, OP_NO_SSLv3);
#endif
#ifdef SSL_OP_NO_TLSv1
  G_STORE_CONST(SSL_, OP_NO_TLSv1);
#endif
#ifdef SSL_OP_NO_TLSv1_1
  G_STORE_CONST(SSL_, OP_NO_TLSv1_1);
#endif
#ifdef SSL_OP_NO_TLSv1_2
  G_STORE_CONST(SSL_, OP_NO_TLSv1_2);
#endif
#ifdef SSL_OP_NO_TLSv1_3
  G_STORE_CONST(SSL_, OP_NO_TLSv1_3);
#endif
  return values;
}
#undef G_STORE_CONST
