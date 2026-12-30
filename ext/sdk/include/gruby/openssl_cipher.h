static VALUE eCipherError;
#define eAuthTagError eCipherError
#define rb_eRangeError rb_define_class("RangeError", rb_cObject)
#define PRIdLEN "ld"
#define GetCipher(obj, ctx) ((ctx) = g_crypto_state()->cipher)
#define AllocCipher(obj, ctx)                                                  \
  do {                                                                         \
    (ctx) = g_crypto_state()->cipher = EVP_CIPHER_CTX_new();                     \
    if (!(ctx)) rb_raise(eCipherError, "cipher allocation failed");             \
  } while (0)
#undef ossl_want_uninitialized
#define ossl_want_uninitialized(obj, type) g_crypto_free(g_crypto_state())
#undef rb_ivar_set
#define id_key_set 1
#define id_auth_tag_len 2
#define id_cipher_holder 3
#define rb_ivar_set(obj, id, value)                                            \
  do { if ((id) == id_key_set) g_crypto_state()->key_set = RTEST(value); } while (0)
#define rb_attr_get(obj, id) ((id) == id_key_set && g_crypto_state()->key_set ? Qtrue : Qnil)
#define rb_str_capacity(str) ((str)->capacity)
// The adapter never requests in-place updates.
#define rb_str_modify_expand(str, extra) g_fail()
#undef ossl_raise
#define ossl_raise(klass, msg, ...)                                            \
  do {                                                                         \
    g_crypto_free(g_crypto_state());                                           \
    rb_raise(klass, (msg) ? (msg) : "libcrypto error", ##__VA_ARGS__);          \
  } while (0)

static const EVP_CIPHER *ossl_evp_cipher_fetch(VALUE name, VALUE *holder) {
  *holder = Qnil;
  VALUE mode = rb_str_new(RSTRING_PTR(name), RSTRING_LEN(name));
  const char *s = StringValueCStr(mode);
  if (strcmp(s, "aes-128-gcm") && strcmp(s, "aes-256-gcm") &&
      strcmp(s, "aes-192-gcm") && strcmp(s, "aes-192-cbc") && strcmp(s, "aes-192-ctr") &&
      strcmp(s, "aes-128-cbc") && strcmp(s, "aes-128-ctr") &&
      strcmp(s, "aes-256-cbc") && strcmp(s, "aes-256-ctr"))
    rb_raise(eCipherError, "unsupported cipher");
  const EVP_CIPHER *cipher = EVP_get_cipherbyname(s);
  if (!cipher)
    rb_raise(eCipherError, "unavailable cipher");
  return cipher;
}
