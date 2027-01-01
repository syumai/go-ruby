// libssl sees only memory BIOs. Guest IO, scheduling and retries stay in Ruby.
#if defined(G_HAS_DTLS) && !defined(OPENSSL_NO_DTLS)
#define GR_DTLS 1
word gr_dtls_timeout(SSL *);
void gr_dtls_mtu(SSL *, word);
#ifndef OPENSSL_NO_SRTP
word gr_dtls_profile(SSL *);
#endif
#endif
word gr_tls_version(SSL *);
word gr_tls_pending(SSL *);
word gr_tls_number(int n) { return (word)INT2NUM(n); }

word gr_tls_info(SSL *, int);
word gr_tls_ciphers(SSL *);
word gr_tls_export(SSL *, word, word, word);
// Validate a context setting before storing it in Ruby. No native context
// survives a setter call. Apply the same settings to each new connection.
static int g_tls_set(SSL *ssl, int op, const char *value) {
  switch (op) {
  case 24: return SSL_set_cipher_list(ssl, value);
  case 25: return SSL_set_ciphersuites(ssl, value);
  case 26: return SSL_set1_groups_list(ssl, value);
  case 27: return SSL_set1_sigalgs_list(ssl, value);
  case 28: return SSL_set1_client_sigalgs_list(ssl, value);
  default: return 0;
  }
}
static VALUE g_tls_check(VALUE self, VALUE operation, VALUE value) {
  int op = NUM2INT(operation);
  const char *text = g_cert_text(value);
  ERR_clear_error();
  SSL_CTX *ctx = SSL_CTX_new(TLS_method());
  SSL *ssl = ctx ? SSL_new(ctx) : NULL;
  SSL_CTX_free(ctx);
  if (!ssl) gr_ssl_fail(0);
  int ok = g_tls_set(ssl, op, text);
  unsigned long error = ERR_peek_last_error();
  SSL_free(ssl);
  ERR_clear_error();
  if (ok) return Qnil;
  const char *reason = ERR_reason_error_string(error);
  return rb_str_new_cstr(reason ? reason : "invalid setting");
}

// Pause the handshake on CertificateRequest. Ruby runs after the C call
// has returned. The per-connection context is never shared between VMs.
static int g_tls_ask_client(SSL *ssl, X509 **cert, EVP_PKEY **key) {
  X509 *selected = SSL_get_certificate(ssl);
  EVP_PKEY *identity = SSL_get_privatekey(ssl);
  if (!selected || !identity) return -1;
  if (!X509_up_ref(selected)) return 0;
  if (!EVP_PKEY_up_ref(identity)) {
    X509_free(selected);
    return 0;
  }
  *cert = selected;
  *key = identity;
  return 1;
}
static int g_tls_identity(SSL *ssl, VALUE cert, VALUE key) {
  const unsigned char *p = g_cert_bytes(cert), *q = g_cert_bytes(key);
  X509 *x = d2i_X509(NULL, &p, RSTRING_LEN(cert));
  EVP_PKEY *k = d2i_AutoPrivateKey(NULL, &q, RSTRING_LEN(key));
  int ok = x && k && SSL_use_certificate(ssl, x) == 1 &&
           SSL_use_PrivateKey(ssl, k) == 1 && SSL_check_private_key(ssl) == 1;
  EVP_PKEY_free(k);
  X509_free(x);
  return ok;
}

#include <gruby/openssl_tls_cache.h>

static X509_STORE *g_tls_store(SSL *ssl) {
  X509_STORE *store = NULL;
  SSL_get0_verify_cert_store(ssl, &store);
  return store ? store : SSL_CTX_get_cert_store(SSL_get_SSL_CTX(ssl));
}

static VALUE g_tls_create(VALUE server, VALUE cert, VALUE key, VALUE verify, SSL_CTX *shared, int datagram) {
  int mode = NUM2INT(verify);
  if (mode != SSL_VERIFY_NONE && mode != SSL_VERIFY_PEER &&
      mode != (SSL_VERIFY_PEER | SSL_VERIFY_FAIL_IF_NO_PEER_CERT))
    rb_raise(rb_eArgError, "unsupported TLS verification mode");
  if (!NIL_P(cert) || !NIL_P(key)) {
    Check_Type(cert, T_STRING);
    Check_Type(key, T_STRING);
  }
  g_crypto_vm *vm = g_crypto_sessions();
  int i = 0;
  while (i < G_TLS_LIMIT && vm->sessions[i]) ++i;
  if (i == G_TLS_LIMIT || vm->sequence >= INT_MAX)
    rb_raise(rb_eArgError, "TLS session limit reached");

  ERR_clear_error();
  const SSL_METHOD *method = TLS_method();
  const BIO_METHOD *bio = BIO_s_mem();
#ifdef GR_DTLS
  if (datagram) {
    method = DTLS_method();
    bio = BIO_s_dgram_mem();
  }
#endif
  SSL_CTX *ctx = shared ? shared : SSL_CTX_new(method);
  SSL *ssl = ctx ? SSL_new(ctx) : NULL;
  if (!shared) SSL_CTX_free(ctx);
  if (!ssl) goto fail;
  if (shared) {
    X509_STORE *store = X509_STORE_new();
    if (!store || !SSL_set0_verify_cert_store(ssl, store)) {
      X509_STORE_free(store);
      goto fail;
    }
    // The same connection-local store also builds the outgoing chain.
    if (!SSL_set1_chain_cert_store(ssl, store)) goto fail;
  }
  BIO *in = BIO_new(bio), *out = BIO_new(bio);
  if (!in || !out) {
    BIO_free(in);
    BIO_free(out);
    goto fail;
  }
  SSL_set_bio(ssl, in, out);
  SSL_set_verify(ssl, mode, NULL);
  SSL_set_mode(ssl, SSL_MODE_ENABLE_PARTIAL_WRITE | SSL_MODE_ACCEPT_MOVING_WRITE_BUFFER);
  if (!NIL_P(cert) && !g_tls_identity(ssl, cert, key)) goto fail;
  if (server == Qtrue) SSL_set_accept_state(ssl);
  else SSL_set_connect_state(ssl);
  vm->sessions[i] = ssl;
  vm->ids[i] = ++vm->sequence;
  return LONG2NUM(vm->ids[i]);
fail:
  SSL_free(ssl);
  gr_ssl_fail(0);
}

static VALUE g_tls_open(VALUE self, VALUE server, VALUE cert, VALUE key, VALUE verify) {
  return g_tls_create(server, cert, key, verify, NULL, 0);
}
#ifdef GR_DTLS
static VALUE g_dtls_open(VALUE self, VALUE server, VALUE verify) {
  return g_tls_create(server, Qnil, Qnil, verify, NULL, 1);
}
#endif
static VALUE g_tls_cached_open(VALUE self, VALUE id, VALUE verify) {
  g_tls_cache *cache = *g_cache_find(NUM2LONG(id));
  if (cache->server && NUM2INT(verify) != SSL_VERIFY_NONE)
    rb_raise(rb_eArgError, "client authentication requires a fresh handshake");
  return g_tls_create(cache->server ? Qtrue : Qfalse, Qnil, Qnil, verify, cache->ctx, 0);
}

#include <gruby/openssl_tls_callbacks.h>
word gr_tls_alpn(SSL *);

// Guest sessions hold DER snapshots. Release the native references on
// every dispatch, including errors handled by gr_ssl_fail.
word gr_session_number(long n) { return (word)LONG2NUM(n); }
long gr_session_long(word n) { return NUM2LONG((VALUE)n); }
SSL_SESSION *gr_session_copy(SSL_SESSION *);
static VALUE g_session(VALUE self, VALUE data, VALUE operation, VALUE arg) {
  int op = NUM2INT(operation);
  Check_Type(data, T_STRING);
  if (op == 8) Check_Type(arg, T_STRING);
  if (op == 6 || op == 7) (void)NUM2LONG(arg);
  ERR_clear_error();
  gr_ssl_reset();
  g_crypto *state = g_crypto_state();
  state->session = gr_session_read(NULL, (word)data);
  if (op == 8) state->other_session = gr_session_read(NULL, (word)arg);
  if (op == 9) state->other_session = gr_session_copy(state->session);
  word result = op == 9 ? gr_session_call(state->other_session, 0, 0, NULL)
                        : gr_session_call(state->session, op, (word)arg, state->other_session);
  gr_ssl_reset();
  ERR_clear_error();
  return result ? (VALUE)result : Qnil;
}

#ifdef GR_DTLS
// Read a complete packet without consuming the SDK's per-call string arena.
// Keep this buffer off the stack of ordinary stream and control operations.
static __attribute__((noinline)) VALUE g_dtls_drain(BIO *out) {
  char packet[65535];
  int n = BIO_read(out, packet, sizeof(packet));
  if (n <= 0) gr_ssl_fail(0);
  return rb_str_new(packet, n);
}
#endif
static VALUE g_tls(VALUE self, VALUE handle, VALUE operation, VALUE arg) {
  long id = NUM2LONG(handle);
  int op = NUM2INT(operation);
  g_crypto_vm *vm = g_crypto_sessions();
  int i = 0;
  while (i < G_TLS_LIMIT && vm->ids[i] != id) ++i;
  if (i == G_TLS_LIMIT || !vm->sessions[i])
    rb_raise(rb_eArgError, "closed TLS session");
  SSL *ssl = vm->sessions[i];
  g_tls_callbacks *callbacks = SSL_get_app_data(ssl);
  if (callbacks && callbacks->calling)
    rb_raise(rb_eArgError, "SSL call reentered");
  if (callbacks && callbacks->failed && op != 0) gr_ssl_fail(0);
  BIO *in = SSL_get_rbio(ssl), *out = SSL_get_wbio(ssl);
  char buf[16384];
  int datagram = 0;
#ifdef GR_DTLS
  datagram = SSL_is_dtls(ssl);
#endif
  int n;
  ERR_clear_error();
  if (op >= 3 && op <= 6 && SSL_get_app_data(ssl) && g_tls_state(ssl)->verify.pending)
    gr_ssl_fail(0);
  if (op != 0 && op != 2 && BIO_ctrl_pending(out) > 262144)
    rb_raise(rb_eArgError, "drain TLS output first");
  switch (op) {
  case 0:
    g_tls_free(ssl);
    vm->sessions[i] = NULL;
    return Qnil;
  case 1:
    Check_Type(arg, T_STRING);
    if (RSTRING_LEN(arg) > (datagram ? 65535 : 16384) || BIO_ctrl_pending(in) > 65536 ||
        BIO_write(in, RSTRING_PTR(arg), RSTRING_LEN(arg)) != RSTRING_LEN(arg))
      gr_ssl_fail(0);
    return Qnil;
  case 2: {
    if (!BIO_ctrl_pending(out)) return Qnil;
#ifdef GR_DTLS
    if (datagram) return g_dtls_drain(out);
#endif
    n = BIO_read(out, buf, sizeof(buf));
    if (n <= 0) gr_ssl_fail(0);
    return rb_str_new(buf, n);
  }
  case 3:
    n = SSL_do_handshake(ssl);
    if (callbacks && callbacks->failed) gr_ssl_fail(0);
    break;
  case 4:
    n = NUM2INT(arg);
    if (n <= 0 || n > 16384) rb_raise(rb_eArgError, "invalid TLS read length");
    n = SSL_read(ssl, buf, n);
    if (callbacks && callbacks->failed) gr_ssl_fail(0);
    if (n > 0) return rb_str_new(buf, n);
    break;
  case 5:
    Check_Type(arg, T_STRING);
    if (RSTRING_LEN(arg) > 16384) rb_raise(rb_eArgError, "oversized TLS write");
    n = SSL_write(ssl, RSTRING_PTR(arg), RSTRING_LEN(arg));
    if (callbacks && callbacks->failed) gr_ssl_fail(0);
    break;
  case 6:
    n = SSL_shutdown(ssl);
    if (callbacks && callbacks->failed) gr_ssl_fail(0);
    if (n >= 0) return INT2NUM(n);
    break;
  case 7: return (VALUE)gr_tls_pending(ssl);
  case 8: return (VALUE)gr_tls_version(ssl);
  case 9: {
    X509 *cert = SSL_get0_peer_certificate(ssl);
    return cert ? (VALUE)gr_cert_op(cert, 0, NULL, 0) : Qnil;
  }
  case 10: {
    STACK_OF(X509) *chain = SSL_get_peer_cert_chain(ssl);
    if (!chain) return Qnil;
    VALUE result = rb_ary_new();
    for (int j = 0; j < sk_X509_num(chain); j++)
      rb_ary_push(result, (VALUE)gr_cert_op(sk_X509_value(chain, j), 0, NULL, 0));
    return result;
  }
  case 45: {
    if (!SSL_is_server(ssl) || SSL_is_init_finished(ssl)) gr_ssl_fail(0);
    g_tls_state(ssl);
    SSL_CTX_set_client_hello_cb(SSL_get_SSL_CTX(ssl), g_tls_hello, NULL);
    SSL_CTX_set_alpn_select_cb(SSL_get_SSL_CTX(ssl), g_tls_select_protocol, NULL);
    return Qnil;
  }
  case 46: {
    g_tls_callbacks *cb = g_tls_state(ssl);
    if (cb->hello != 1) gr_ssl_fail(0);
    return rb_ary_new_from_args(2,
      cb->sni ? rb_str_new((const char *)cb->sni, cb->sni_len) : Qnil,
      cb->alpn ? rb_str_new((const char *)cb->alpn, cb->alpn_len) : Qnil);
  }
  case 47: {
    g_tls_callbacks *cb = g_tls_state(ssl);
    if (cb->hello != 1) gr_ssl_fail(0);
    if (RB_TYPE_P(arg, T_STRING)) {
      long n = RSTRING_LEN(arg);
      if (n < 1 || n > 255) gr_ssl_fail(0);
      memcpy(cb->selected, RSTRING_PTR(arg), n);
      cb->selected_len = n;
    } else if (!NIL_P(arg)) {
      int alert = NUM2INT(arg);
      if (alert != SSL_AD_UNRECOGNIZED_NAME && alert != SSL_AD_NO_APPLICATION_PROTOCOL &&
          alert != SSL_AD_DECODE_ERROR) gr_ssl_fail(0);
      cb->alert = alert;
    }
    cb->hello = 2;
    return Qnil;
  }
  case 48:
    Check_Type(arg, T_STRING);
    if (RSTRING_LEN(arg) > 16382 ||
        SSL_set_alpn_protos(ssl, (const unsigned char *)RSTRING_PTR(arg), RSTRING_LEN(arg)) != 0)
      gr_ssl_fail(0);
    return Qnil;
  case 49: {
    word protocol = gr_tls_alpn(ssl);
    return protocol ? (VALUE)protocol : Qnil;
  }
  case 50:
    if (SSL_is_server(ssl) || SSL_is_init_finished(ssl)) gr_ssl_fail(0);
    g_tls_state(ssl)->verify_enabled = 1;
    SSL_CTX_set_cert_verify_callback(SSL_get_SSL_CTX(ssl), g_tls_verify_chain, NULL);
    return Qnil;
  case 51: return g_tls_event(g_tls_state(ssl));
  case 52:
    g_tls_decide(g_tls_state(ssl), NUM2INT(arg));
    return Qnil;
  case 53: {
    int mode = NUM2INT(arg);
    if (!SSL_is_server(ssl) || g_tls_state(ssl)->hello != 1 ||
        (mode != SSL_VERIFY_NONE && mode != SSL_VERIFY_PEER &&
         mode != (SSL_VERIFY_PEER | SSL_VERIFY_FAIL_IF_NO_PEER_CERT))) gr_ssl_fail(0);
    SSL_set_verify(ssl, mode, NULL);
    return Qnil;
  }
  case 60:
    if (!SSL_is_server(ssl) || SSL_is_init_finished(ssl)) gr_ssl_fail(0);
    g_tls_state(ssl);
    return Qnil;
  case 61: {
    if (SSL_is_server(ssl) || !SSL_in_before(ssl) || SSL_get_verify_mode(ssl) != SSL_VERIFY_NONE)
      gr_ssl_fail(0);
    Check_Type(arg, T_STRING);
    gr_ssl_reset();
    g_crypto *state = g_crypto_state();
    state->session = gr_session_read(NULL, (word)arg);
    gr_tls_set_session(ssl, state->session);
    gr_ssl_reset();
    return Qnil;
  }
#ifdef GR_DTLS
  case 62:
    if (!SSL_is_dtls(ssl)) gr_ssl_fail(0);
    gr_dtls_mtu(ssl, (word)arg);
    return Qnil;
  case 63:
    if (!SSL_is_dtls(ssl)) gr_ssl_fail(0);
    { word result = gr_dtls_timeout(ssl); return result ? (VALUE)result : Qnil; }
  case 64:
    if (!SSL_is_dtls(ssl) || !SSL_handle_events(ssl)) gr_ssl_fail(0);
    return Qnil;
#ifndef OPENSSL_NO_SRTP
  case 65:
    Check_Type(arg, T_STRING);
    if (!SSL_is_dtls(ssl) || SSL_set_tlsext_use_srtp(ssl, StringValueCStr(arg)) != 0) gr_ssl_fail(0);
    return Qnil;
  case 66:
    if (!SSL_is_dtls(ssl)) gr_ssl_fail(0);
    { word result = gr_dtls_profile(ssl); return result ? (VALUE)result : Qnil; }
#endif
#endif
  case 59:
    if (!SSL_is_server(ssl) || SSL_is_init_finished(ssl)) gr_ssl_fail(0);
    gr_cache_mode(SSL_get_SSL_CTX(ssl), (word)arg);
    return Qnil;
  case 58: {
    gr_ssl_reset();
    SSL_SESSION *session = gr_session_read(ssl, 0);
    g_crypto_state()->session = session;
    word result = gr_session_call(session, 0, 0, NULL);
    gr_ssl_reset();
    return (VALUE)result;
  }
  case 55:
    if (SSL_is_server(ssl) || SSL_is_init_finished(ssl)) gr_ssl_fail(0);
    SSL_set_mode(ssl, SSL_MODE_SEND_FALLBACK_SCSV);
    return Qnil;
  case 56:
    if (!SSL_is_server(ssl) || SSL_is_init_finished(ssl)) gr_ssl_fail(0);
    g_tls_state(ssl);
    SSL_set_info_callback(ssl, g_tls_handshake_start);
    return Qnil;
  case 57:
#if !defined(OPENSSL_NO_DH) && !defined(OPENSSL_NO_DEPRECATED_3_0)
    if (!SSL_is_server(ssl) || SSL_is_init_finished(ssl)) gr_ssl_fail(0);
    g_tls_state(ssl);
    SSL_set_tmp_dh_callback(ssl, g_tls_choose_dh);
    return Qnil;
#else
    rb_raise(rb_eArgError, "temporary DH callback unavailable");
#endif
  case 54:
    BIO_set_mem_eof_return(in, 0);
    return Qnil;
  case 42: {
    int level = NUM2INT(arg);
    if (level < 0 || level > 5 || SSL_is_init_finished(ssl)) gr_ssl_fail(0);
    SSL_set_security_level(ssl, level);
    return INT2NUM(SSL_get_security_level(ssl));
  }
  case 43:
    Check_Type(arg, T_ARRAY);
    if (SSL_is_init_finished(ssl) || RARRAY_LEN(arg) != 2 ||
        !g_tls_identity(ssl, rb_ary_entry(arg, 0), rb_ary_entry(arg, 1)) ||
        !SSL_clear_chain_certs(ssl)) gr_ssl_fail(0);
    return Qnil;
  case 44: {
    X509 *local = SSL_get_certificate(ssl);
    return local ? (VALUE)gr_cert_op(local, 0, NULL, 0) : Qnil;
  }
  case 40: {
    EVP_PKEY *gr_tls_tmp_key(SSL *);
    gr_ssl_reset();
    EVP_PKEY *key = gr_tls_tmp_key(ssl);
    return key ? g_key_snapshot(g_crypto_state(), key) : Qnil;
  }
  case 41:
    if (NIL_P(arg)) {
      if (!SSL_set_dh_auto(ssl, 1)) gr_ssl_fail(0);
    } else {
      EVP_PKEY *key = g_load_params(rb_str_new_cstr("DH"), arg);
      if (!SSL_set0_tmp_dh_pkey(ssl, key)) {
        EVP_PKEY_free(key);
        gr_ssl_fail(0);
      }
    }
    return Qnil;
  case 39:
    g_store_add_crl(g_tls_store(ssl), arg);
    return Qnil;
  case 11:
  case 12: {
    const unsigned char *p = g_cert_bytes(arg);
    X509 *x = d2i_X509(NULL, &p, RSTRING_LEN(arg));
    if (!x) gr_ssl_fail(0);
    int ok = op == 11 ? X509_STORE_add_cert(g_tls_store(ssl), x)
                      : SSL_add1_chain_cert(ssl, x);
    X509_free(x);
    if (ok != 1) gr_ssl_fail(0);
    return Qnil;
  }
  case 13: {
    const char *host = g_cert_text(arg);
    if (!*host || SSL_set_tlsext_host_name(ssl, host) != 1) gr_ssl_fail(0);
    return Qnil;
  }
  case 14: {
    const char *host = g_cert_text(arg);
    if (!*host) gr_ssl_fail(0);
    ASN1_OCTET_STRING *ip = a2i_IPADDRESS(host);
    if (ip) {
      int ok = X509_VERIFY_PARAM_set1_ip(SSL_get0_param(ssl),
          ASN1_STRING_get0_data(ip), ASN1_STRING_length(ip));
      ASN1_OCTET_STRING_free(ip);
      if (!ok) gr_ssl_fail(0);
    } else {
      ERR_clear_error();
      if (SSL_set1_host(ssl, host) != 1) gr_ssl_fail(0);
    }
    return Qnil;
  }
  case 15:
    if (!SSL_set_min_proto_version(ssl, NUM2INT(arg))) gr_ssl_fail(0);
    return Qnil;
  case 16:
    if (!SSL_set_max_proto_version(ssl, NUM2INT(arg))) gr_ssl_fail(0);
    return Qnil;
  case 17:
    SSL_clear_options(ssl, SSL_get_options(ssl));
    SSL_set_options(ssl, NUM2LONG(arg));
    return Qnil;
  case 18: return LONG2NUM(SSL_get_verify_result(ssl));
  // A single transport read can contain both Finished and application data.
  // SSL_pending counts only already-decrypted bytes.
  case 19: return SSL_pending(ssl) || BIO_ctrl_pending(in) ? Qtrue : Qfalse;
  case 20: case 21: case 22: case 23:
    return (VALUE)gr_tls_info(ssl, op);
  case 24: case 25: case 26: case 27: case 28:
    if (!g_tls_set(ssl, op, g_cert_text(arg))) gr_ssl_fail(0);
    return Qnil;
  case 29: {
    Check_Type(arg, T_ARRAY);
    if (RARRAY_LEN(arg) != 3 || !SSL_is_init_finished(ssl)) gr_ssl_fail(0);
    VALUE label = rb_ary_entry(arg, 0), length = rb_ary_entry(arg, 1);
    VALUE context = rb_ary_entry(arg, 2);
    Check_Type(label, T_STRING);
    if (!NIL_P(context)) Check_Type(context, T_STRING);
    int bytes = NUM2INT(length);
    if (bytes < 0 || bytes > 16384) gr_ssl_fail(0);
    return (VALUE)gr_tls_export(ssl, (word)label, (word)length, (word)context);
  }
  case 35: {
    const unsigned char *p = g_cert_bytes(arg);
    if (RSTRING_LEN(arg) > SSL_MAX_SID_CTX_LENGTH ||
        !SSL_set_session_id_context(ssl, p, RSTRING_LEN(arg))) gr_ssl_fail(0);
    return Qnil;
  }
  case 36: case 37: case 38:
    return (VALUE)gr_tls_info(ssl, op);
  case 32:
    if (SSL_is_server(ssl) || SSL_is_init_finished(ssl)) gr_ssl_fail(0);
    if (arg == Qtrue) {
      SSL_CTX_set_client_cert_cb(SSL_get_SSL_CTX(ssl), g_tls_ask_client);
    } else if (NIL_P(arg)) {
      SSL_CTX_set_client_cert_cb(SSL_get_SSL_CTX(ssl), NULL);
    } else {
      Check_Type(arg, T_ARRAY);
      if (RARRAY_LEN(arg) != 2 ||
          !g_tls_identity(ssl, rb_ary_entry(arg, 0), rb_ary_entry(arg, 1))) gr_ssl_fail(0);
    }
    return Qnil;
  case 33: {
    const STACK_OF(X509_NAME) *names = SSL_get0_peer_CA_list(ssl);
    VALUE result = rb_ary_new();
    for (int j = 0; j < sk_X509_NAME_num(names); ++j)
      rb_ary_push(result, (VALUE)gr_name_get(sk_X509_NAME_value(names, j), 0, 0, NULL));
    return result;
  }
  case 34: {
    const unsigned char *p = g_cert_bytes(arg);
    X509 *x = d2i_X509(NULL, &p, RSTRING_LEN(arg));
    int ok = x && SSL_add_client_CA(ssl, x);
    X509_free(x);
    if (!ok) gr_ssl_fail(0);
    return Qnil;
  }
  case 31:
    g_store_settings(SSL_get0_param(ssl), arg);
    return Qnil;
  case 30: return (VALUE)gr_tls_ciphers(ssl);
  default: rb_raise(rb_eArgError, "unknown TLS operation");
  }
  if (n > 0) return INT2NUM(n);
  switch (SSL_get_error(ssl, n)) {
  case SSL_ERROR_WANT_CLIENT_HELLO_CB: return INT2NUM(-4);
  case SSL_ERROR_WANT_RETRY_VERIFY: return INT2NUM(-5);
  case SSL_ERROR_WANT_READ: return INT2NUM(-1);
  case SSL_ERROR_WANT_WRITE: return INT2NUM(-2);
  case SSL_ERROR_WANT_X509_LOOKUP: return INT2NUM(-3);
  case SSL_ERROR_SSL: {
    unsigned long error = ERR_peek_last_error();
    long verify = SSL_get_verify_result(ssl);
    const char *reason = ERR_reason_error_string(error);
    int alert = ERR_GET_REASON(error) - SSL_AD_REASON_OFFSET;
    // Drain the queue now, before invoking guest cache callbacks or
    // allowing another operation to clear this worker's libssl errors.
    char message[512];
    if (verify != X509_V_OK && ERR_GET_REASON(error) == SSL_R_CERTIFICATE_VERIFY_FAILED)
      snprintf(message, sizeof(message), "certificate verify failed: %s", X509_verify_cert_error_string(verify));
    else if (ERR_GET_LIB(error) == ERR_LIB_SSL && alert >= 0 && alert <= 255)
      snprintf(message, sizeof(message), "%s (SSL alert number %d)", reason ? reason : "TLS alert", alert);
    else
      snprintf(message, sizeof(message), "%s", reason ? reason : "TLS error");
    VALUE errors = rb_ary_new();
    while ((error = ERR_get_error()) != 0) {
      char line[256];
      ERR_error_string_n(error, line, sizeof(line));
      rb_ary_push(errors, rb_str_new_cstr(line));
    }
    return rb_ary_new_from_args(2, rb_str_new_cstr(message), errors);
  }
  case SSL_ERROR_ZERO_RETURN: return Qnil;
  default: gr_ssl_fail(0);
  }
}

static VALUE g_tls_options(VALUE self) {
  SSL_CTX *ctx = SSL_CTX_new(TLS_method());
  if (!ctx) gr_ssl_fail(0);
  long defaults = SSL_CTX_get_options(ctx);
  int level = SSL_CTX_get_security_level(ctx);
  SSL_CTX_free(ctx);
  return rb_ary_new_from_args(5, LONG2NUM(SSL_OP_ALL),
      LONG2NUM(SSL_OP_DONT_INSERT_EMPTY_FRAGMENTS), LONG2NUM(SSL_OP_NO_COMPRESSION), LONG2NUM(defaults), INT2NUM(level));
}

// Resolve guest system_default settings on a temporary libssl context.
// Neither guest command names nor paths reach the native config loader.
static VALUE g_tls_defaults(VALUE self, VALUE options, VALUE minimum, VALUE maximum) {
  const char *values[3] = {
    NIL_P(options) ? NULL : g_cert_text(options),
    NIL_P(minimum) ? NULL : g_cert_text(minimum),
    NIL_P(maximum) ? NULL : g_cert_text(maximum)
  };
  const char *names[] = {"Options", "MinProtocol", "MaxProtocol"};
  for (int i = 1; i < 3; ++i)
    if (values[i] && strcmp(values[i], "TLSv1.2") && strcmp(values[i], "TLSv1.3"))
      rb_raise(rb_eArgError, "unsupported TLS version in system_default");
  if (values[0]) {
    const char *p = values[0];
    while (*p) {
      size_t n = strcspn(p, ",");
      static const char *const allowed[] = {
        "-SessionTicket", "-Compression", "ServerPreference", "-Renegotiation"
      };
      bool known = false;
      for (size_t i = 0; i < sizeof(allowed) / sizeof(allowed[0]); ++i)
        if (strlen(allowed[i]) == n && !memcmp(p, allowed[i], n)) known = true;
      if (!known)
        rb_raise(rb_eArgError, "unsupported TLS option in system_default");
      p += n;
      if (*p) ++p;
    }
  }
  ERR_clear_error();
  SSL_CTX *ctx = SSL_CTX_new(TLS_method());
  SSL_CONF_CTX *conf = SSL_CONF_CTX_new();
  int ok = ctx && conf;
  if (ok) {
    SSL_CONF_CTX_set_flags(conf, SSL_CONF_FLAG_FILE | SSL_CONF_FLAG_CLIENT | SSL_CONF_FLAG_SERVER);
    SSL_CONF_CTX_set_ssl_ctx(conf, ctx);
    for (int i = 0; i < 3 && ok; ++i)
      if (values[i]) ok = SSL_CONF_cmd(conf, names[i], values[i]) == 2;
    if (ok) ok = SSL_CONF_CTX_finish(conf) == 1;
  }
  long flags = ok ? SSL_CTX_get_options(ctx) : 0;
  int min = ok ? SSL_CTX_get_min_proto_version(ctx) : 0;
  int max = ok ? SSL_CTX_get_max_proto_version(ctx) : 0;
  SSL_CONF_CTX_free(conf);
  SSL_CTX_free(ctx);
  if (!ok || (min && max && min > max)) gr_ssl_fail(0);
  return rb_ary_new_from_args(3, LONG2NUM(flags), min ? INT2NUM(min) : Qnil, max ? INT2NUM(max) : Qnil);
}
