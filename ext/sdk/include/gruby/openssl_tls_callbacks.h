// Pause libssl before running Ruby. Each SSL owns its callback state, so
// concurrent handshakes in one guest never share selections or decisions.
typedef struct {
  int hello, alert;
  int calling, failed, verify_enabled;
  EVP_PKEY *dh;
  unsigned char *sni, *alpn;
  size_t sni_len, alpn_len;
  unsigned char selected[255];
  unsigned char selected_len;
  g_store_callbacks verify;
  STACK_OF(X509) *chain;
  X509 *current;
} g_tls_callbacks;

static void g_tls_free(SSL *ssl) {
  if (!ssl) return;
  g_tls_callbacks *cb = SSL_get_app_data(ssl);
  SSL_free(ssl);
  if (!cb) return;
  EVP_PKEY_free(cb->dh);
  OPENSSL_free(cb->sni);
  OPENSSL_free(cb->alpn);
  sk_X509_pop_free(cb->chain, X509_free);
  X509_free(cb->current);
  OPENSSL_free(cb);
}

static g_tls_callbacks *g_tls_state(SSL *ssl) {
  g_tls_callbacks *cb = SSL_get_app_data(ssl);
  if (!cb) {
    cb = OPENSSL_zalloc(sizeof(*cb));
    if (!cb || !SSL_set_app_data(ssl, cb)) {
      OPENSSL_free(cb);
      gr_ssl_fail(0);
    }
  }
  return cb;
}

// These libssl callbacks have no WANT_* result. The resumable SDK
// worker owns the SSL stack while guest Ruby runs. Catch cancellation at
// the callback boundary so libssl can unwind before dispatch exits.
static void g_tls_callback(g_tls_callbacks *cb, int dh, int is_export, int bits) {
  if (!cb || cb->failed) return;
  gruby_state *frame = &gruby_sdk_state;
  jmp_buf guard, *previous = frame->guard;
  frame->guard = &guard;
  cb->calling = 1;
  if (setjmp(guard)) {
    cb->failed = 1;
  } else if (dh) {
    VALUE der = rb_yield_values(3, Qtrue, INT2NUM(is_export), INT2NUM(bits));
    EVP_PKEY *params = g_load_params(rb_str_new_cstr("DH"), der);
    EVP_PKEY_free(cb->dh);
    cb->dh = params;
  } else {
    rb_yield(Qfalse);
  }
  frame->guard = previous;
  cb->calling = 0;
}

// libssl asks for an external session synchronously on an internal miss.
// Pass the requested ID to Ruby, then transfer one fresh reference to
// libssl. It still checks the session ID context, protocol and expiry.
static SSL_SESSION *g_cache_lookup(SSL *ssl, const unsigned char *id, int len, int *copy) {
  g_tls_callbacks *cb = SSL_get_app_data(ssl);
  if (!cb || cb->failed || cb->calling || len <= 0 || len > SSL_MAX_SSL_SESSION_ID_LENGTH)
    return NULL;
  gruby_state *frame = &gruby_sdk_state;
  jmp_buf guard, *previous = frame->guard;
  frame->guard = &guard;
  cb->calling = 1;
  SSL_SESSION *session = NULL;
  if (setjmp(guard)) {
    cb->failed = 1;
    session = NULL;
  } else {
    VALUE der = rb_yield(rb_str_new((const char *)id, len));
    if (!NIL_P(der)) {
      Check_Type(der, T_STRING);
      session = gr_session_read(NULL, (word)der);
      unsigned int size;
      const unsigned char *stored = SSL_SESSION_get_id(session, &size);
      if (size != (unsigned int)len || CRYPTO_memcmp(stored, id, size)) {
        SSL_SESSION_free(session);
        session = NULL;
      }
    }
  }
  cb->calling = 0;
  frame->guard = previous;
  *copy = 0;
  return session;
}

static void g_tls_handshake_start(const SSL *ssl, int where, int ret) {
  if ((where & SSL_CB_HANDSHAKE_START) && SSL_is_server(ssl))
    g_tls_callback(SSL_get_app_data(ssl), 0, 0, 0);
}

#if !defined(OPENSSL_NO_DH) && !defined(OPENSSL_NO_DEPRECATED_3_0)
static DH *g_tls_choose_dh(SSL *ssl, int is_export, int bits) {
  g_tls_callbacks *cb = SSL_get_app_data(ssl);
  g_tls_callback(cb, 1, is_export, bits);
  return cb && !cb->failed && cb->dh ? (DH *)EVP_PKEY_get0_DH(cb->dh) : NULL;
}
#endif

static int g_tls_extension(SSL *ssl, unsigned int type, unsigned char **dst, size_t *len) {
  const unsigned char *src;
  size_t n;
  if (!SSL_client_hello_get0_ext(ssl, type, &src, &n)) return 1;
  if (!n || n > 16384) return 0;
  *dst = OPENSSL_memdup(src, n);
  *len = n;
  return *dst != NULL;
}

static int g_tls_hello(SSL *ssl, int *alert, void *arg) {
  g_tls_callbacks *cb = SSL_get_app_data(ssl);
  if (!cb) return SSL_CLIENT_HELLO_ERROR;
  if (cb->alert) {
    *alert = cb->alert;
    return SSL_CLIENT_HELLO_ERROR;
  }
  if (!cb->hello) {
    if (!g_tls_extension(ssl, TLSEXT_TYPE_server_name, &cb->sni, &cb->sni_len) ||
        !g_tls_extension(ssl, TLSEXT_TYPE_application_layer_protocol_negotiation, &cb->alpn, &cb->alpn_len)) {
      *alert = SSL_AD_DECODE_ERROR;
      return SSL_CLIENT_HELLO_ERROR;
    }
    cb->hello = 1;
  }
  return cb->hello == 1 ? SSL_CLIENT_HELLO_RETRY : SSL_CLIENT_HELLO_SUCCESS;
}

static int g_tls_select_protocol(SSL *ssl, const unsigned char **out, unsigned char *len,
                                 const unsigned char *in, unsigned int n, void *arg) {
  g_tls_callbacks *cb = SSL_get_app_data(ssl);
  if (!cb || !cb->selected_len) return SSL_TLSEXT_ERR_NOACK;
  while (n) {
    unsigned int size = *in++;
    --n;
    if (!size || size > n) break;
    if (size == cb->selected_len && !memcmp(in, cb->selected, size)) {
      *out = cb->selected;
      *len = cb->selected_len;
      return SSL_TLSEXT_ERR_OK;
    }
    in += size;
    n -= size;
  }
  return SSL_TLSEXT_ERR_ALERT_FATAL;
}

// OpenSSL supplies a fresh verification context after SSL_set_retry_verify.
// Replay validated decisions against the same certificate chain and time.
static int g_tls_verify_chain(X509_STORE_CTX *ctx, void *arg) {
  SSL *ssl = X509_STORE_CTX_get_ex_data(ctx, SSL_get_ex_data_X509_STORE_CTX_idx());
  if (!ssl || SSL_is_server(ssl)) return 0;
  g_tls_callbacks *cb = SSL_get_app_data(ssl);
  if (!cb || !cb->verify_enabled) return X509_verify_cert(ctx);
  g_store_callbacks *v = &cb->verify;
  if (!X509_STORE_CTX_set_app_data(ctx, v)) return 0;
  v->cursor = 0;
  X509_STORE_CTX_set_verify_cb(ctx, g_store_callback);
  int ok = X509_verify_cert(ctx);
  if (ok < 0 || v->mismatch || v->cursor != v->count) return 0;
  if (!v->pending) return ok;
  if (v->count >= 128 || (v->current && !X509_up_ref(v->current))) return 0;
  cb->current = v->current;
  cb->chain = X509_STORE_CTX_get1_chain(ctx);
  if (!SSL_set_retry_verify(ssl)) return 0;
  return 1;
}

static VALUE g_tls_event(g_tls_callbacks *cb) {
  g_store_callbacks *v = &cb->verify;
  if (!v->pending) gr_ssl_fail(0);
  VALUE cert = cb->current ? (VALUE)gr_cert_op(cb->current, 0, NULL, 0) : Qnil;
  VALUE chain = rb_ary_new();
  if (sk_X509_num(cb->chain) > 64) gr_ssl_fail(0);
  for (int j = 0; j < sk_X509_num(cb->chain); ++j)
    rb_ary_push(chain, (VALUE)gr_cert_op(sk_X509_value(cb->chain, j), 0, NULL, 0));
  return rb_ary_new_from_args(6, v->pending > 0 ? Qtrue : Qfalse, INT2NUM(v->error),
      INT2NUM(v->depth), cert, chain, rb_str_new_cstr(X509_verify_cert_error_string(v->error)));
}

static void g_tls_decide(g_tls_callbacks *cb, int decision) {
  g_store_callbacks *v = &cb->verify;
  if (!v->pending || v->count >= 128) gr_ssl_fail(0);
  v->events[v->count++] = (g_store_event){v->pending > 0, v->error, v->depth, decision};
  v->pending = 0;
  v->current = NULL;
  X509_free(cb->current);
  cb->current = NULL;
  sk_X509_pop_free(cb->chain, X509_free);
  cb->chain = NULL;
}
