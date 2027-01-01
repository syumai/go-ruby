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
#if defined(HAVE_SSL_GET_EVENT_TIMEOUT) && !defined(OPENSSL_NO_DTLS)
static VALUE ossl_ssl_set_mtu(VALUE, VALUE);
static VALUE ossl_ssl_get_event_timeout(VALUE);
// Return microseconds through the integer SDK wire.
#undef DBL2NUM
#define DBL2NUM(sec) gr_tls_number((int)((sec) * 1000000.0))
VALUE gr_dtls_timeout(SSL *ssl) { return ossl_ssl_get_event_timeout((VALUE)ssl); }
void gr_dtls_mtu(SSL *ssl, VALUE mtu) { ossl_ssl_set_mtu((VALUE)ssl, mtu); }
#ifndef OPENSSL_NO_SRTP
static VALUE ossl_ssl_get_srtp_profile(VALUE);
VALUE gr_dtls_profile(SSL *ssl) { return ossl_ssl_get_srtp_profile((VALUE)ssl); }
#endif
#endif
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

// Cache methods in ossl_ssl.c receive dispatcher-owned pointers only.
// Return the stats as pairs, converting their names to symbols in the VM.
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(obj, type, desc, ptr) ((ptr) = (type *)(obj))
#undef LONG2NUM
VALUE gr_session_number(long);
#define LONG2NUM gr_session_number
#undef rb_hash_new
#undef rb_hash_aset
#undef rb_intern
#undef ID2SYM
#define rb_hash_new() gr_ssl_array()
#define rb_intern(text) ((ID)(text))
#define ID2SYM(id) ((VALUE)(id))
#define rb_hash_aset(h, k, v) gr_ssl_push(h, gr_ssl_push(gr_ssl_push(gr_ssl_array(), gr_tls_string((const char *)(k))), (v)))
static VALUE ossl_sslctx_set_session_cache_mode(VALUE, VALUE);
static VALUE ossl_sslctx_get_session_cache_stats(VALUE);
static VALUE ossl_sslctx_session_remove(VALUE, VALUE);
void gr_cache_mode(SSL_CTX *ctx, VALUE mode) {
  ossl_sslctx_set_session_cache_mode((VALUE)ctx, mode);
}
VALUE gr_cache_stats(SSL_CTX *ctx) {
  return ossl_sslctx_get_session_cache_stats((VALUE)ctx);
}
VALUE gr_cache_remove(SSL_CTX *ctx, SSL_SESSION *session) {
  return ossl_sslctx_session_remove((VALUE)ctx, (VALUE)session);
}
static VALUE ossl_sslctx_session_add(VALUE, VALUE);
static VALUE ossl_ssl_set_session(VALUE, VALUE);
VALUE gr_cache_add(SSL_CTX *ctx, SSL_SESSION *session) {
  return ossl_sslctx_session_add((VALUE)ctx, (VALUE)session);
}
void gr_tls_set_session(SSL *ssl, SSL_SESSION *session) {
  ossl_ssl_set_session((VALUE)ssl, (VALUE)session);
}
void gr_cache_flush(SSL_CTX *ctx, long seconds) {
#ifdef HAVE_SSL_CTX_FLUSH_SESSIONS_EX
  SSL_CTX_flush_sessions_ex(ctx, (time_t)seconds);
#else
  SSL_CTX_flush_sessions(ctx, seconds);
#endif
}
