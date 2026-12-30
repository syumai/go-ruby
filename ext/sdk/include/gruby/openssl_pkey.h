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
  state->key = key;

  int type = EVP_PKEY_base_id(key);
  const char *oid = OBJ_nid2sn(type);
#if OPENSSL_VERSION_NUMBER >= 0x30000000L
  const char *name = EVP_PKEY_get0_type_name(key);
#else
  const char *name = type == EVP_PKEY_RSA ? "RSA" : type == EVP_PKEY_EC ? "EC" :
                     type == EVP_PKEY_DSA ? "DSA" : type == EVP_PKEY_DH ? "DH" : oid;
#endif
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
