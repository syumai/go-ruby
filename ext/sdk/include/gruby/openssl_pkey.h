#include <openssl/pem.h>
#include <openssl/x509.h>

extern EVP_PKEY *ossl_pkey_read_generic(BIO *, word);
struct gr_ssl_pass {
  const char *data;
  long len;
};
int gr_ssl_password(char *dst, int cap, int writing, void *data) {
  const struct gr_ssl_pass *pass = data;
  if (writing || !pass || pass->len > cap)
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
  EVP_PKEY *key = ossl_pkey_read_generic(bio, pass.data ? (word)&pass : 0);
  BIO_free(bio);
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
  g_crypto_free(state);
  return row;
}

extern word gr_pkey_signature(EVP_PKEY *, word, word, word);
static VALUE g_key_signature(VALUE mod, VALUE der, VALUE digest, VALUE data, VALUE signature) {
  Check_Type(der, T_STRING);
  Check_Type(data, T_STRING);
  if (!NIL_P(digest)) {
    Check_Type(digest, T_STRING);
  }
  if (!NIL_P(signature)) {
    Check_Type(signature, T_STRING);
  }
  gr_ssl_reset();
  ERR_clear_error();
  const unsigned char *p = (const unsigned char *)RSTRING_PTR(der);
  EVP_PKEY *key = NIL_P(signature) ? d2i_AutoPrivateKey(NULL, &p, RSTRING_LEN(der))
                                 : d2i_PUBKEY(NULL, &p, RSTRING_LEN(der));
  if (!key)
    gr_ssl_fail(0);
  g_crypto_state()->key = key;
  VALUE result = (VALUE)gr_pkey_signature(key, (word)digest, (word)data, (word)signature);
  gr_ssl_reset();
  ERR_clear_error();
  return result;
}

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
             !strcmp(name, "ML-DSA-87")) {
    EVP_PKEY_CTX *ctx = EVP_PKEY_CTX_new_from_name(NULL, name, NULL);
    if (ctx && EVP_PKEY_keygen_init(ctx) > 0 && EVP_PKEY_keygen(ctx, &key) <= 0) {
      EVP_PKEY_free(key);
      key = NULL;
    }
    EVP_PKEY_CTX_free(ctx);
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
  } else if (op == 4) {
    size_t n;
    if (!EVP_PKEY_get_octet_string_param(key, "seed", NULL, 0, &n) || n > 65535)
      gr_ssl_fail(0);
    value = (VALUE)gr_ssl_new(NULL, n);
    if (!EVP_PKEY_get_octet_string_param(key, "seed", (unsigned char *)RSTRING_PTR(value), n, &n))
      gr_ssl_fail(0);
  } else {
    gr_ssl_fail(0);
  }
  gr_ssl_reset();
  return value;
}
