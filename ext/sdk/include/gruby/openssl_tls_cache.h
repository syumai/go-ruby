// The VM owns a bounded set of TLS contexts. libssl retains its own
// reference while an SSL is live. Cache events are drained outside libssl,
// after SSL_get_error, never from inside a cache lock or during VM teardown.
#define G_CACHE_EVENTS 128
struct g_tls_cache {
  long id;
  bool server;
  SSL_CTX *ctx;
  int count, overflow;
  SSL_SESSION *events[G_CACHE_EVENTS];
  bool added[G_CACHE_EVENTS];
};
void gr_cache_mode(SSL_CTX *, word);
word gr_cache_stats(SSL_CTX *);
word gr_cache_remove(SSL_CTX *, SSL_SESSION *);
word gr_cache_add(SSL_CTX *, SSL_SESSION *);
void gr_tls_set_session(SSL *, SSL_SESSION *);
void gr_cache_flush(SSL_CTX *, long);
static SSL_SESSION *g_cache_lookup(SSL *, const unsigned char *, int, int *);
word gr_session_call(SSL_SESSION *, int, word, SSL_SESSION *);
SSL_SESSION *gr_session_read(SSL *, word);

static void g_cache_clear(g_tls_cache *cache) {
  for (int i = 0; i < cache->count; ++i) SSL_SESSION_free(cache->events[i]);
  cache->count = cache->overflow = 0;
}
static void g_cache_free(g_tls_cache *cache) {
  if (!cache) return;
  SSL_CTX_sess_set_get_cb(cache->ctx, NULL);
  SSL_CTX_sess_set_remove_cb(cache->ctx, NULL);
  SSL_CTX_sess_set_new_cb(cache->ctx, NULL);
  SSL_CTX_set_app_data(cache->ctx, NULL);
  SSL_CTX_free(cache->ctx);
  g_cache_clear(cache);
  OPENSSL_free(cache);
}
static void g_cache_enqueue(SSL_CTX *ctx, SSL_SESSION *session, bool added) {
  g_tls_cache *cache = SSL_CTX_get_app_data(ctx);
  if (!cache || cache->overflow) return;
  if (cache->count == G_CACHE_EVENTS || !SSL_SESSION_up_ref(session)) {
    cache->overflow = 1;
    return;
  }
  cache->added[cache->count] = added;
  cache->events[cache->count++] = session;
}
static int g_cache_new_session(SSL *ssl, SSL_SESSION *session) {
  g_cache_enqueue(SSL_get_SSL_CTX(ssl), session, true);
  return 0;
}
static void g_cache_removed(SSL_CTX *ctx, SSL_SESSION *session) {
  g_cache_enqueue(ctx, session, false);
}
static g_tls_cache **g_cache_find(long id) {
  g_crypto_vm *vm = g_crypto_sessions();
  for (int i = 0; i < G_TLS_LIMIT; ++i)
    if (vm->caches[i] && vm->caches[i]->id == id) return &vm->caches[i];
  rb_raise(rb_eArgError, "closed TLS cache");
}
static VALUE g_cache(VALUE self, VALUE handle, VALUE operation, VALUE arg) {
  int op = NUM2INT(operation);
  if (op == 0) {
    VALUE values = rb_ary_new();
#define G_CACHE_CONST(name) rb_ary_push(values, rb_ary_new_from_args(2, \
    rb_str_new_cstr("SESSION_CACHE_" #name), LONG2NUM(SSL_SESS_CACHE_##name)))
    G_CACHE_CONST(OFF);
    G_CACHE_CONST(CLIENT);
    G_CACHE_CONST(SERVER);
    G_CACHE_CONST(BOTH);
    G_CACHE_CONST(NO_AUTO_CLEAR);
    G_CACHE_CONST(NO_INTERNAL_LOOKUP);
    G_CACHE_CONST(NO_INTERNAL_STORE);
    G_CACHE_CONST(NO_INTERNAL);
#undef G_CACHE_CONST
    return values;
  }
  if (op == 1) {
    int flags = NUM2INT(arg);
    (void)NUM2INT(handle);
    g_crypto_vm *vm = g_crypto_sessions();
    int i = 0;
    while (i < G_TLS_LIMIT && vm->caches[i]) ++i;
    if (i == G_TLS_LIMIT || vm->sequence >= INT_MAX)
      rb_raise(rb_eArgError, "TLS cache limit reached");
    g_tls_cache *cache = OPENSSL_zalloc(sizeof(*cache));
    if (!cache) gr_ssl_fail(0);
    cache->ctx = SSL_CTX_new(TLS_method());
    if (!cache->ctx || !SSL_CTX_set_app_data(cache->ctx, cache)) {
      SSL_CTX_free(cache->ctx);
      OPENSSL_free(cache);
      gr_ssl_fail(0);
    }
    cache->server = (flags & 4) != 0;
    if (cache->server) {
      // External session stores may span several contexts. Give each
      // server its own default namespace unless the caller sets one.
      unsigned char sid[SSL_MAX_SID_CTX_LENGTH];
      if (RAND_bytes(sid, sizeof(sid)) != 1 ||
          !SSL_CTX_set_session_id_context(cache->ctx, sid, sizeof(sid))) {
        g_cache_free(cache);
        gr_ssl_fail(0);
      }
      if (flags & 8) SSL_CTX_sess_set_get_cb(cache->ctx, g_cache_lookup);
    }
    gr_cache_mode(cache->ctx, (word)handle);
    SSL_CTX_sess_set_cache_size(cache->ctx, 128);
    if (flags & 1) SSL_CTX_sess_set_new_cb(cache->ctx, g_cache_new_session);
    if (flags & 2) SSL_CTX_sess_set_remove_cb(cache->ctx, g_cache_removed);
    cache->id = ++vm->sequence;
    vm->caches[i] = cache;
    return LONG2NUM(cache->id);
  }
  g_tls_cache **slot = g_cache_find(NUM2LONG(handle));
  g_tls_cache *cache = *slot;
  switch (op) {
  case 2:
    *slot = NULL;
    g_cache_free(cache);
    return Qnil;
  case 3: return (VALUE)gr_cache_stats(cache->ctx);
  case 6: {
    long seconds = NUM2LONG(arg);
    gr_cache_flush(cache->ctx, seconds);
    return Qnil;
  }
  case 7:
  case 4: {
    Check_Type(arg, T_STRING);
    gr_ssl_reset();
    g_crypto *state = g_crypto_state();
    state->session = gr_session_read(NULL, (word)arg);
    if (op == 7) {
      VALUE added = (VALUE)gr_cache_add(cache->ctx, state->session);
      gr_ssl_reset();
      return added;
    }
    // Ruby carries a snapshot. Resolve the stored instance by protocol
    // and session ID before asking the upstream method to remove it.
    SSL_SESSION *stored = OPENSSL_LH_retrieve((OPENSSL_LHASH *)SSL_CTX_sessions(cache->ctx), state->session);
    VALUE removed = stored ? (VALUE)gr_cache_remove(cache->ctx, stored) : Qfalse;
    gr_ssl_reset();
    return removed;
  }
  case 5: {
    if (cache->overflow) {
      g_cache_clear(cache);
      rb_raise(rb_eArgError, "too many TLS cache events");
    }
    VALUE list = rb_ary_new();
    for (int i = 0; i < cache->count; ++i) {
      VALUE der = (VALUE)gr_session_call(cache->events[i], 0, 0, NULL);
      rb_ary_push(list, rb_ary_new_from_args(2, cache->added[i] ? Qtrue : Qfalse, der));
    }
    g_cache_clear(cache);
    return list;
  }
  default: rb_raise(rb_eArgError, "unknown TLS cache operation");
  }
}
