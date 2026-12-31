#include <openssl/pem.h>
#include <openssl/x509.h>

extern EVP_PKEY *ossl_pkey_read_generic(BIO *, word);
struct gr_ssl_pass {
  const char *data;
  long len;
  int requested;
};
int gr_ssl_password(char *dst, int cap, int writing, void *data) {
  struct gr_ssl_pass *pass = data;
  if (pass) pass->requested = 1;
  if (!pass || !pass->data || pass->len > cap)
    return -1;
  memcpy(dst, pass->data, pass->len);
  return (int)pass->len;
}

static VALUE g_key_snapshot(g_crypto *, EVP_PKEY *);
static VALUE g_key_read(VALUE mod, VALUE source, VALUE password) {
  (void)mod;
  Check_Type(source, T_STRING);
  struct gr_ssl_pass pass = {0};
  if (!NIL_P(password)) {
    Check_Type(password, T_STRING);
    pass.data = RSTRING_PTR(password);
    pass.len = RSTRING_LEN(password);
  }
  g_crypto *state = g_crypto_state();
  g_crypto_free(state);
  ERR_clear_error();
  BIO *bio = BIO_new_mem_buf(RSTRING_PTR(source), (int)RSTRING_LEN(source));
  if (!bio)
    gr_ssl_fail(0);
  EVP_PKEY *key = ossl_pkey_read_generic(bio, (word)&pass);
  BIO_free(bio);
  if (!key && pass.requested && !pass.data) {
    ERR_clear_error();
    return Qnil;
  }
  if (!key)
    gr_ssl_fail(0);
  return g_key_snapshot(state, key);
}
static VALUE g_key_snapshot(g_crypto *state, EVP_PKEY *key) {
  state->key = key;

  int type = EVP_PKEY_base_id(key);
  const char *oid = OBJ_nid2sn(type);
#if OPENSSL_VERSION_NUMBER >= 0x30000000L
  const char *name = EVP_PKEY_get0_type_name(key);
#else
  const char *name = type == EVP_PKEY_RSA ? "RSA" : type == EVP_PKEY_EC ? "EC" :
                     type == EVP_PKEY_DSA ? "DSA" : type == EVP_PKEY_DH ? "DH" : oid;
#endif
  if (type == NID_undef || type < 0)
    oid = name;
  if (!oid || !name)
    gr_ssl_fail(0);
  VALUE pub = Qnil, priv = Qnil, traditional = Qnil;
  int len = i2d_PUBKEY(key, NULL);
  if (len > 0) {
    pub = (VALUE)gr_ssl_new(NULL, len);
    unsigned char *ptr = (unsigned char *)RSTRING_PTR(pub);
    if (i2d_PUBKEY(key, &ptr) != len)
      gr_ssl_fail(0);
  }
  state->pkcs8 = EVP_PKEY2PKCS8(key);
  if (state->pkcs8) {
    len = i2d_PKCS8_PRIV_KEY_INFO(state->pkcs8, NULL);
    priv = (VALUE)gr_ssl_new(NULL, len);
    unsigned char *ptr = (unsigned char *)RSTRING_PTR(priv);
    if (i2d_PKCS8_PRIV_KEY_INFO(state->pkcs8, &ptr) != len)
      gr_ssl_fail(0);
    len = i2d_PrivateKey(key, NULL);
    if (len > 0) {
      traditional = (VALUE)gr_ssl_new(NULL, len);
      ptr = (unsigned char *)RSTRING_PTR(traditional);
      if (i2d_PrivateKey(key, &ptr) != len)
        gr_ssl_fail(0);
    }
  }
  ERR_clear_error();
  VALUE row = rb_ary_new_from_args(5, rb_utf8_str_new_cstr(name),
                                   rb_utf8_str_new_cstr(oid), pub, priv, traditional);
  if (type == EVP_PKEY_DH || type == EVP_PKEY_DSA)
    rb_ary_push(row, g_param_der(key));
  g_crypto_free(state);
  return row;
}

word gr_key_pair(word ciphertext, word secret) {
  return (word)rb_ary_new_from_args(2, (VALUE)ciphertext, (VALUE)secret);
}

extern word gr_pkey_operation(EVP_PKEY *, int, word, word, word, const char **);
static VALUE g_key_operation(VALUE mod, VALUE der, VALUE operation, VALUE input, VALUE opts) {
  int op = NUM2INT(operation);
  if (op < 0 || op > 9 || RARRAY_LEN(input) != 3) gr_ssl_fail(0);
  VALUE digest = rb_ary_entry(input, 0), data = rb_ary_entry(input, 1);
  VALUE signature = rb_ary_entry(input, 2);
  Check_Type(der, T_STRING);
  Check_Type(data, T_STRING);
  if (!NIL_P(digest)) Check_Type(digest, T_STRING);
  if (op == 1 || op == 3) Check_Type(signature, T_STRING);
  // Only expose provider controls for RSA padding, hashes and salt.
  // Validate before entering any upstream method that holds an EVP context.
  const char *controls[9] = {0};
  long n = RARRAY_LEN(opts);
  if (n > 8 || n % 2 || (op > 6 && n)) gr_ssl_fail(0);
  for (int i = 0; i < n; i += 2) {
    const char *key = StringValueCStr(rb_ary_entry(opts, i));
    const char *val = StringValueCStr(rb_ary_entry(opts, i + 1));
    if ((strcmp(key, "rsa_padding_mode") && strcmp(key, "rsa_pss_saltlen") &&
         strcmp(key, "rsa_mgf1_md") && strcmp(key, "rsa_oaep_md")) ||
        strlen(val) > 64) gr_ssl_fail(0);
    controls[i] = key;
    controls[i + 1] = val;
  }
  gr_ssl_reset();
  ERR_clear_error();
  const unsigned char *p = (const unsigned char *)RSTRING_PTR(der);
  EVP_PKEY *key;
  if (op == 9) {
    // HMAC keys have no PKCS#8 representation. Reconstruct the provider
    // key from the original bytes and use the upstream sign operation.
    key = EVP_PKEY_new_raw_private_key_ex(NULL, "HMAC", NULL, p, RSTRING_LEN(der));
    op = 0;
  } else if (op == 0 || op == 2 || op == 6 || op == 8) {
    key = d2i_AutoPrivateKey(NULL, &p, RSTRING_LEN(der));
  } else {
    key = d2i_PUBKEY(NULL, &p, RSTRING_LEN(der));
  }
  if (!key) gr_ssl_fail(0);
  g_crypto_state()->key = key;
  VALUE result = (VALUE)gr_pkey_operation(key, op, (word)digest, (word)data, (word)signature, controls);
  gr_ssl_reset();
  ERR_clear_error();
  return result;
}
static VALUE g_key_signature(VALUE mod, VALUE der, VALUE digest, VALUE data, VALUE signature) {
  return g_key_operation(mod, der, INT2NUM(!NIL_P(signature)),
                         rb_ary_new_from_args(3, digest, data, signature), rb_ary_new());
}

extern word gr_derive(EVP_PKEY *, EVP_PKEY *);
extern word gr_key_compare(EVP_PKEY *, EVP_PKEY *);
static VALUE g_key_compare(VALUE mod, VALUE lhs, VALUE rhs) {
  Check_Type(lhs, T_STRING);
  Check_Type(rhs, T_STRING);
  const unsigned char *a = (const unsigned char *)RSTRING_PTR(lhs);
  const unsigned char *b = (const unsigned char *)RSTRING_PTR(rhs);
  gr_ssl_reset();
  ERR_clear_error();
  g_crypto *state = g_crypto_state();
  state->key = d2i_PUBKEY(NULL, &a, RSTRING_LEN(lhs));
  state->peer = d2i_PUBKEY(NULL, &b, RSTRING_LEN(rhs));
  if (!state->key || !state->peer) gr_ssl_fail(0);
  if (EVP_PKEY_id(state->key) != EVP_PKEY_id(state->peer)) {
    gr_ssl_reset();
    rb_raise(rb_eTypeError, "cannot match different PKey types");
  }
  VALUE result = (VALUE)gr_key_compare(state->key, state->peer);
  gr_ssl_reset();
  return result;
}

static VALUE g_key_derive(VALUE mod, VALUE priv, VALUE pub) {
  Check_Type(priv, T_STRING);
  Check_Type(pub, T_STRING);
  gr_ssl_reset();
  ERR_clear_error();
  g_crypto *state = g_crypto_state();
  const unsigned char *p = (const unsigned char *)RSTRING_PTR(priv);
  state->key = d2i_AutoPrivateKey(NULL, &p, RSTRING_LEN(priv));
  p = (const unsigned char *)RSTRING_PTR(pub);
  state->peer = d2i_PUBKEY(NULL, &p, RSTRING_LEN(pub));
  if (!state->key || !state->peer) gr_ssl_fail(0);
  VALUE secret = (VALUE)gr_derive(state->key, state->peer);
  gr_ssl_reset();
  ERR_clear_error();
  return secret;
}

// A guest exception must abort through the OpenSSL generation callback.
// Only unwind the SDK once the upstream caller has freed its EVP context.
int gr_key_block_given(void) { return rb_block_given_p(); }
word gr_key_info(int info) { return (word)INT2NUM(info); }
word gr_key_yield(int count, const word *args) {
  VALUE values[16];
  if (count < 0 || count > 16) g_fail();
  for (int i = 0; i < count; i++) values[i] = (VALUE)args[i];
  return (word)rb_yield_values2(count, values);
}
word gr_key_protect(word (*body)(word), word arg, int *state) {
  gruby_state *frame = &gruby_sdk_state;
  jmp_buf guard, *previous = frame->guard;
  frame->guard = &guard;
  if (setjmp(guard)) {
    frame->guard = previous;
    *state = 1;
    return 0;
  }
  size_t count = frame->count, offset = frame->offset;
  int used = frame->used, refs = frame->nrefs;
  body(arg);
  if (frame->nrefs == refs) {
    frame->count = count;
    frame->offset = offset;
    frame->used = used;
  }
  frame->guard = previous;
  *state = 0;
  return 0;
}

extern EVP_PKEY *gr_generate_rsa(word, int, unsigned long);
static VALUE g_key_generate(VALUE mod, VALUE kind, VALUE option) {
  gr_ssl_reset();
  ERR_clear_error();
  Check_Type(kind, T_STRING);
  VALUE algorithm = rb_str_new(RSTRING_PTR(kind), RSTRING_LEN(kind));
  const char *name = StringValueCStr(algorithm);
  EVP_PKEY *key = NULL;
  if (!strcmp(name, "ED25519") || !strcmp(name, "ED448") ||
      !strcmp(name, "X25519") || !strcmp(name, "X448")) {
    if (!NIL_P(option))
      gr_ssl_fail(0);
    key = EVP_PKEY_Q_keygen(NULL, NULL, name);
  } else if (!strcmp(name, "ML-DSA-44") || !strcmp(name, "ML-DSA-65") ||
             !strcmp(name, "ML-DSA-87") || !strcmp(name, "ML-KEM-512") ||
             !strcmp(name, "ML-KEM-768") || !strcmp(name, "ML-KEM-1024")) {
    EVP_PKEY_CTX *ctx = EVP_PKEY_CTX_new_from_name(NULL, name, NULL);
    if (ctx && EVP_PKEY_keygen_init(ctx) > 0 && EVP_PKEY_keygen(ctx, &key) <= 0) {
      EVP_PKEY_free(key);
      key = NULL;
    }
    EVP_PKEY_CTX_free(ctx);
  } else if (!strcmp(name, "RSA")) {
    if (RARRAY_LEN(option) != 2) gr_ssl_fail(0);
    int64_t bits = NUM2LL(rb_ary_entry(option, 0));
    int64_t exponent = NUM2LL(rb_ary_entry(option, 1));
    if (bits < 512 || bits > 8192 || exponent < 3 || exponent > INT_MAX || !(exponent & 1))
      gr_ssl_fail(0);
    key = gr_generate_rsa((word)algorithm, (int)bits, (unsigned long)exponent);
  } else if (!strcmp(name, "EC")) {
    Check_Type(option, T_STRING);
    VALUE named = rb_str_new(RSTRING_PTR(option), RSTRING_LEN(option));
    const char *curve = StringValueCStr(named);
    key = EVP_PKEY_Q_keygen(NULL, NULL, "EC", curve);
  }
  if (!key)
    gr_ssl_fail(0);
  return g_key_snapshot(g_crypto_state(), key);
}

// Resumable calls copy scalars but pass Ruby arrays as opaque handles.
static VALUE g_rsa_progress(VALUE mod, VALUE bits, VALUE exponent) {
  return g_key_generate(mod, rb_str_new_cstr("RSA"), rb_ary_new_from_args(2, bits, exponent));
}

extern word gr_raw_key(EVP_PKEY *, int);
static VALUE g_raw_key(VALUE mod, VALUE type, VALUE data, VALUE operation) {
  gr_ssl_reset();
  ERR_clear_error();
  Check_Type(data, T_STRING);
  const unsigned char *p = (const unsigned char *)RSTRING_PTR(data);
  long size = RSTRING_LEN(data);
  int op = NUM2INT(operation);
  if (op == 0 || op == 1) {
    Check_Type(type, T_STRING);
    VALUE copy = rb_str_new(RSTRING_PTR(type), RSTRING_LEN(type));
    const char *name = StringValueCStr(copy);
    EVP_PKEY *key = op ? EVP_PKEY_new_raw_private_key_ex(NULL, name, NULL, p, size)
                       : EVP_PKEY_new_raw_public_key_ex(NULL, name, NULL, p, size);
    if (!key)
      gr_ssl_fail(0);
    if (op && EVP_PKEY_is_a(key, "HMAC")) {
      g_crypto_state()->key = key;
      VALUE raw = (VALUE)gr_raw_key(key, 1);
      gr_ssl_reset();
      return rb_ary_new_from_args(7, rb_utf8_str_new_cstr("HMAC"), Qnil, Qnil, Qnil, Qnil, Qnil, raw);
    }
    return g_key_snapshot(g_crypto_state(), key);
  }
  EVP_PKEY *key = op == 2 ? d2i_PUBKEY(NULL, &p, size)
                          : d2i_AutoPrivateKey(NULL, &p, size);
  if (!key)
    gr_ssl_fail(0);
  g_crypto_state()->key = key;
  VALUE value;
  if (op == 2 || op == 3) {
    value = (VALUE)gr_raw_key(key, op == 3);
  } else {
    gr_ssl_fail(0);
  }
  gr_ssl_reset();
  return value;
}

BIGNUM *gr_key_param_bn(const BIGNUM *source) {
  BIGNUM *bn = g_crypto_state()->param = BN_dup(source);
  if (!bn) gr_ssl_fail(0);
  return bn;
}
void gr_key_param_utf8(word str) { ((VALUE)str)->encoding = 'u'; }

extern word gr_key_get_param(EVP_PKEY *, word);
static VALUE g_key_param(VALUE mod, VALUE der, VALUE private_key, VALUE name) {
  Check_Type(der, T_STRING);
  Check_Type(name, T_STRING);
  // The upstream lookup takes a nul-terminated OSSL_PARAM key.
  VALUE copy = rb_str_new(RSTRING_PTR(name), RSTRING_LEN(name));
  StringValueCStr(copy);
  gr_ssl_reset();
  ERR_clear_error();
  const unsigned char *p = (const unsigned char *)RSTRING_PTR(der);
  g_crypto *state = g_crypto_state();
  if (RB_TYPE_P(private_key, T_STRING))
    state->key = g_load_params(private_key, der);
  else
    state->key = RTEST(private_key) ? d2i_AutoPrivateKey(NULL, &p, RSTRING_LEN(der))
                                    : d2i_PUBKEY(NULL, &p, RSTRING_LEN(der));
  if (!state->key) gr_ssl_fail(0);
  const char *field = RSTRING_PTR(copy);
  word raw;
  if (EVP_PKEY_base_id(state->key) == EVP_PKEY_DH &&
      (!strcmp(field, "p") || !strcmp(field, "g") || !strcmp(field, "q") ||
       !strcmp(field, "pub") || !strcmp(field, "priv")))
    raw = gr_dh_component(state->key, field);
  else
    raw = gr_key_get_param(state->key, (word)copy);
  VALUE result;
  if (state->param) {
    int n = BN_num_bytes(state->param);
    VALUE bytes = (VALUE)gr_ssl_new(NULL, n);
    if (BN_bn2bin(state->param, (unsigned char *)RSTRING_PTR(bytes)) != n)
      gr_ssl_fail(0);
    result = rb_ary_new_from_args(1, bytes);
  } else {
    result = raw ? (VALUE)raw : Qnil;
  }
  gr_ssl_reset();
  return result;
}

// The generic decoder can mistake a PKCS#1 RSAPublicKey sequence for
// parameters of another algorithm. Mirror RSA.new's type-specific probe.
static VALUE g_rsa_public(VALUE mod, VALUE source) {
  Check_Type(source, T_STRING);
  gr_ssl_reset();
  const unsigned char *ptr = (const unsigned char *)RSTRING_PTR(source);
  EVP_PKEY *key = d2i_PublicKey(EVP_PKEY_RSA, NULL, &ptr, RSTRING_LEN(source));
  ERR_clear_error();
  if (!key) return Qnil;
  if (ptr != (const unsigned char *)RSTRING_END(source)) {
    EVP_PKEY_free(key);
    return Qnil;
  }
  return g_key_snapshot(g_crypto_state(), key);
}

extern word gr_pkey_export(EVP_PKEY *, int, const EVP_CIPHER *, void *);
static VALUE g_key_export(VALUE mod, VALUE der, VALUE kind, VALUE cipher, VALUE password) {
  Check_Type(der, T_STRING);
  int op = NUM2INT(kind);
  struct gr_ssl_pass pass = {0};
  const EVP_CIPHER *enc = NULL;
  if (op != 3) {
    Check_Type(password, T_STRING);
    pass.data = RSTRING_PTR(password);
    pass.len = RSTRING_LEN(password);
    const char *name = StringValueCStr(cipher);
    if (!strcasecmp(name, "aes-128-cbc")) enc = EVP_aes_128_cbc();
    else if (!strcasecmp(name, "aes-192-cbc")) enc = EVP_aes_192_cbc();
    else if (!strcasecmp(name, "aes-256-cbc")) enc = EVP_aes_256_cbc();
    else gr_ssl_fail(0);
  }
  gr_ssl_reset();
  ERR_clear_error();
  const unsigned char *p = (const unsigned char *)RSTRING_PTR(der);
  EVP_PKEY *key = d2i_AutoPrivateKey(NULL, &p, RSTRING_LEN(der));
  if (!key && op == 3) {
    ERR_clear_error();
    p = (const unsigned char *)RSTRING_PTR(der);
    key = d2i_PUBKEY(NULL, &p, RSTRING_LEN(der));
  }
  if (!key) gr_ssl_fail(0);
  g_crypto_state()->key = key;
  VALUE out = (VALUE)gr_pkey_export(key, op, enc, &pass);
  gr_ssl_reset();
  ERR_clear_error();
  return out;
}
