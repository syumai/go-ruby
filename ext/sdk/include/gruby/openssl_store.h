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

// Never enter the VM from a libcrypto stack frame. Stop at the first
// unanswered callback. On the next pass verify each earlier event against
// the guest's saved decision, using the same inputs and verification time.
typedef struct {
  int preverify, error, depth, decision;
} g_store_event;
typedef struct {
  g_store_event events[128];
  int count, cursor, mismatch, pending;
  int error, depth;
  X509 *current;
} g_store_callbacks;

static int g_store_callback(int ok, X509_STORE_CTX *ctx) {
  g_store_callbacks *cb = X509_STORE_CTX_get_app_data(ctx);
  if (!cb || cb->mismatch || cb->pending) return 0;
  if (cb->cursor == cb->count) {
    cb->pending = ok ? 1 : -1;
    cb->error = X509_STORE_CTX_get_error(ctx);
    cb->depth = X509_STORE_CTX_get_error_depth(ctx);
    cb->current = X509_STORE_CTX_get_current_cert(ctx);
    return 0;
  }
  g_store_event *event = &cb->events[cb->cursor++];
  if (event->preverify != !!ok || event->error != X509_STORE_CTX_get_error(ctx) ||
      event->depth != X509_STORE_CTX_get_error_depth(ctx)) {
    cb->mismatch = 1;
    return 0;
  }
  X509_STORE_CTX_set_error(ctx, event->decision);
  return event->decision == X509_V_OK;
}

static void g_store_answers(g_store_callbacks *cb, VALUE answers) {
  Check_Type(answers, T_ARRAY);
  if (RARRAY_LEN(answers) > 128) gr_ssl_fail(0);
  cb->count = RARRAY_LEN(answers);
  for (int i = 0; i < cb->count; i++) {
    VALUE row = rb_ary_entry(answers, i);
    Check_Type(row, T_ARRAY);
    cb->events[i] = (g_store_event){
        NUM2INT(rb_ary_entry(row, 0)), NUM2INT(rb_ary_entry(row, 1)),
        NUM2INT(rb_ary_entry(row, 2)), NUM2INT(rb_ary_entry(row, 3))};
  }
}

static void g_store_prepare(X509_STORE_CTX *ctx, g_store_callbacks *cb, VALUE answers) {
  g_store_answers(cb, answers);
  if (!X509_STORE_CTX_set_app_data(ctx, cb)) gr_ssl_fail(0);
  X509_STORE_CTX_set_verify_cb(ctx, g_store_callback);
}

// No host lookup methods or paths. Only the explicitly supplied anchors
// are trusted. Untrusted intermediates are kept alive until context cleanup.
static void g_store_add_crl(X509_STORE *store, VALUE der) {
  if (!store || !X509_STORE_add_crl(store, g_crl_read(der))) gr_ssl_fail(0);
  X509_CRL_free(g_crypto_state()->crl);
  g_crypto_state()->crl = NULL;
}

static VALUE g_store_verify(VALUE self, VALUE trusted_data, VALUE leaf, VALUE intermediates, VALUE settings) {
  gr_ssl_reset();
  ERR_clear_error();
  Check_Type(trusted_data, T_ARRAY);
  VALUE anchors = rb_ary_entry(trusted_data, 0), crls = rb_ary_entry(trusted_data, 1);
  Check_Type(crls, T_ARRAY);
  if (RARRAY_LEN(crls) > 256) gr_ssl_fail(0);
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
  for (long i = 0; i < RARRAY_LEN(crls); i++)
    g_store_add_crl(s->store, rb_ary_entry(crls, i));
  if (X509_STORE_CTX_init(s->verify, s->store, target, s->untrusted) != 1) gr_ssl_fail(0);
  g_store_settings(X509_STORE_CTX_get0_param(s->verify), settings);
  VALUE answers = rb_ary_entry(trusted_data, 2);
  g_store_callbacks cb = {0};
  if (!NIL_P(answers)) g_store_prepare(s->verify, &cb, answers);
  int ok = X509_verify_cert(s->verify);
  if (ok < 0 || cb.mismatch || cb.cursor != cb.count) gr_ssl_fail(0);
  // Returning zero from a successful precheck can change V_OK to
  // V_ERR_UNSPECIFIED. Expose the values observed at callback entry.
  if (cb.pending) {
    X509_STORE_CTX_set_error(s->verify, cb.error);
    X509_STORE_CTX_set_error_depth(s->verify, cb.depth);
  }
  word result[3];
  gr_store_result(s->verify, result);
  STACK_OF(X509) *chain = X509_STORE_CTX_get0_chain(s->verify);
  VALUE ders = rb_ary_new();
  for (int i = 0; i < sk_X509_num(chain); ++i)
    rb_ary_push(ders, (VALUE)gr_cert_op(sk_X509_value(chain, i), 0, NULL, 0));
  X509 *current = cb.pending ? cb.current : X509_STORE_CTX_get_current_cert(s->verify);
  VALUE current_der = current ? (VALUE)gr_cert_op(current, 0, NULL, 0) : Qnil;
  gr_ssl_reset();
  ERR_clear_error();
  return rb_ary_new_from_args(7, ok == 1 ? Qtrue : Qfalse,
      (VALUE)result[0], (VALUE)result[1], (VALUE)result[2], ders, current_der, LONG2NUM(cb.pending));
}

#define G_STORE_CONST(prefix, name) rb_ary_push(values, rb_ary_new_from_args(2, \
    rb_str_new_cstr(#name), LONG2NUM(prefix##name)))
static VALUE g_store_constants(VALUE self) {
  VALUE values = rb_ary_new();
  G_STORE_CONST(X509_, V_OK);
  G_STORE_CONST(X509_, V_ERR_CERT_REJECTED);
  G_STORE_CONST(X509_, V_ERR_CERT_SIGNATURE_FAILURE);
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
#if defined(G_HAS_DTLS) && !defined(OPENSSL_NO_DTLS)
  G_STORE_CONST(, DTLS1_VERSION);
  G_STORE_CONST(, DTLS1_2_VERSION);
#ifdef DTLS1_3_VERSION
  G_STORE_CONST(, DTLS1_3_VERSION);
#endif
  G_STORE_CONST(SSL_, OP_NO_QUERY_MTU);
#ifndef OPENSSL_NO_SRTP
  rb_ary_push(values, rb_ary_new_from_args(2, rb_str_new_cstr("HAVE_SRTP"), Qtrue));
#endif
#endif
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

// The upstream sign and verify functions consume the stack.
STACK_OF(X509) *gr_message_take_chain(void) {
  g_crypto *s = g_crypto_state();
  STACK_OF(X509) *chain = s->untrusted;
  s->untrusted = NULL;
  return chain;
}

static void g_message_list(VALUE list, int size) {
  Check_Type(list, T_ARRAY);
  if (RARRAY_LEN(list) != size) gr_ssl_fail(0);
}

static EVP_PKEY *g_message_key(g_crypto *s, VALUE key) {
  const unsigned char *p = g_cert_bytes(key), *start = p;
  s->key = d2i_AutoPrivateKey(NULL, &p, RSTRING_LEN(key));
  if (!s->key || p != start + RSTRING_LEN(key)) gr_ssl_fail(0);
  return s->key;
}

static void g_message_chain(g_crypto *s, VALUE list, int trusted) {
  Check_Type(list, T_ARRAY);
  if (RARRAY_LEN(list) > 64) gr_ssl_fail(0);
  if (!trusted && !(s->untrusted = sk_X509_new_null())) gr_ssl_fail(0);
  for (int i = 0; i < RARRAY_LEN(list); ++i) {
    VALUE der = rb_ary_entry(list, i);
    Check_Type(der, T_STRING);
    X509 *cert = g_cert_build(der, 1);
    if (trusted) {
      if (!X509_STORE_add_cert(s->store, cert)) gr_ssl_fail(0);
      X509_free(cert);
    } else if (!sk_X509_push(s->untrusted, cert)) gr_ssl_fail(0);
    s->certs[1] = NULL;
  }
}

// Each message verifier creates a temporary store context internally. Retain its current
// certificate before returning from the callback and replay in Ruby.
static int g_message_callback(int ok, X509_STORE_CTX *ctx) {
  X509_STORE *store = X509_STORE_CTX_get0_store(ctx);
  g_store_callbacks *cb = X509_STORE_get_ex_data(store, 0);
  if (!cb || !X509_STORE_CTX_set_app_data(ctx, cb)) return 0;
  int result = g_store_callback(ok, ctx);
  if (cb->pending && cb->current && !g_crypto_state()->certs[1]) {
    if (X509_up_ref(cb->current)) g_crypto_state()->certs[1] = cb->current;
    else cb->mismatch = 1;
  }
  return result;
}

static void g_message_prepare(g_crypto *s, VALUE args, g_store_callbacks *cb) {
  g_message_list(args, 6);
  s->store = X509_STORE_new();
  if (!s->store) gr_ssl_fail(0);
  g_message_chain(s, rb_ary_entry(args, 0), 0);
  g_message_chain(s, rb_ary_entry(args, 1), 1);
  VALUE crls = rb_ary_entry(args, 2), answers = rb_ary_entry(args, 5);
  Check_Type(crls, T_ARRAY);
  if (RARRAY_LEN(crls) > 64) gr_ssl_fail(0);
  for (int i = 0; i < RARRAY_LEN(crls); ++i) g_store_add_crl(s->store, rb_ary_entry(crls, i));
  g_store_settings(X509_STORE_get0_param(s->store), rb_ary_entry(args, 3));
  if (!NIL_P(answers)) {
    g_store_answers(cb, answers);
    if (!X509_STORE_set_ex_data(s->store, 0, cb)) gr_ssl_fail(0);
    X509_STORE_set_verify_cb(s->store, g_message_callback);
  }
}

static VALUE g_message_result(g_store_callbacks *cb, VALUE result) {
  if (cb->mismatch || cb->cursor != cb->count) gr_ssl_fail(0);
  if (!cb->pending) return result;
  VALUE current = cb->current ? (VALUE)gr_cert_op(cb->current, 0, NULL, 0) : Qnil;
  return rb_ary_new_from_args(4, INT2NUM(cb->pending), INT2NUM(cb->error), INT2NUM(cb->depth), current);
}
