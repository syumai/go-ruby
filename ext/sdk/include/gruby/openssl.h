// SDK bindings used by the upstream OpenSSL KDF module. libcrypto runs
// synchronously and never retains a pointer to a borrowed guest string.
#include <ruby.h>
#include <openssl/evp.h>
#include <openssl/err.h>
#include <openssl/rand.h>

typedef long rb_len_t;
#define RB_LEN_MAX LONG_MAX
#define NUM2LEN NUM2LONG
#define RSTRING_LENINT(v) ((int)RSTRING_LEN(v))
#define rb_intern_const rb_intern
#define ALLOCV(tmp, n) ((tmp) = rb_str_new(NULL, n), (void *)RSTRING_PTR(tmp))
#define ALLOCV_END(tmp) ((void)(tmp))
#define ossl_raise(klass, msg) rb_raise(klass, "%s", msg)
#define rb_jump_tag(state) g_fail()
#define ossl_clear_error ERR_clear_error
static VALUE mOSSL, eOSSLError, eRandomError;
struct ossl_err_state { int unused; };
// The SDK doesn't release a host GVL or migrate libcrypto error queues.
#define ossl_err_state_save(es) ((void)(es))
#define ossl_err_state_restore(es) ((void)(es))
#define ossl_nogvl(fn, args, unblock, ctx, state) (*(state) = 0, fn(args))

static inline void rb_str_set_len(VALUE str, rb_len_t len) {
  if (len < 0 || (size_t)len > str->capacity || str->borrowed)
    g_fail();
  str->len = len;
  str->ptr[len] = 0;
}

static const EVP_MD *ossl_evp_md_fetch(VALUE name, VALUE *holder) {
  *holder = Qnil;
  VALUE digest = rb_str_new(RSTRING_PTR(name), RSTRING_LEN(name));
  const EVP_MD *md = EVP_get_digestbyname(StringValueCStr(digest));
  if (!md)
    rb_raise(eOSSLError, "unsupported digest");
  return md;
}

static int rb_get_kwargs(VALUE hash, const ID *keys, int required, int optional,
                         VALUE *values) {
  if (TYPE(hash) != T_HASH || hash->len != 2 * (size_t)required || optional)
    rb_raise(rb_eArgError, "invalid keyword arguments");
  for (int i = 0; i < required; i++) {
    values[i] = rb_hash_aref(hash, g_symbol(keys[i]));
    if (NIL_P(values[i]))
      rb_raise(rb_eArgError, "missing keyword: %s", keys[i]);
    if (!strcmp(keys[i], "iterations") &&
        (NUM2LONG(values[i]) < 1 || NUM2LONG(values[i]) > 10000000))
      rb_raise(rb_eArgError, "iterations out of range");
    if (!strcmp(keys[i], "length") &&
        (NUM2LONG(values[i]) < 1 || NUM2LONG(values[i]) > 65535))
      rb_raise(rb_eArgError, "length out of range");
  }
  return required;
}

// A one-shot call owns one EVP context. On an exception the next invocation
// or VM close releases it. No EVP pointer enters the guest.
typedef struct {
  EVP_MD_CTX *md;
  EVP_CIPHER_CTX *cipher;
  bool key_set;
} g_crypto;
static void g_crypto_free(void *storage) {
  g_crypto *state = storage;
  EVP_MD_CTX_free(state->md);
  EVP_CIPHER_CTX_free(state->cipher);
  memset(state, 0, sizeof(*state));
}
static g_crypto *g_crypto_state(void) {
  return gruby_vm_data(sizeof(g_crypto), g_crypto_free);
}
static void g_hmac_free(void *storage) {
  EVP_MD_CTX **slot = storage;
  EVP_MD_CTX_free(*slot);
  *slot = NULL;
}
static EVP_MD_CTX **g_hmac_slot(void) {
  return &g_crypto_state()->md;
}
static VALUE eHMACError;
#undef RTYPEDDATA_DATA
#define RTYPEDDATA_DATA(obj) (*g_hmac_slot())
#define GetHMAC(obj, ctx) ((ctx) = *g_hmac_slot())
#define ossl_want_uninitialized(obj, type) g_hmac_free(g_hmac_slot())
// EVP_get_digestbyname returns a static digest descriptor.
#define rb_ivar_set(obj, id, holder) ((void)(holder))
