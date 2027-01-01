// SDK bindings used by the upstream OpenSSL KDF module. libcrypto runs
// synchronously and never retains a pointer to a borrowed guest string.
#include <ruby.h>
#include <openssl/evp.h>
#include <openssl/ssl.h>
#include <openssl/x509.h>
#include <openssl/pkcs12.h>
#include <openssl/ocsp.h>
#include <openssl/err.h>
#include <openssl/conf.h>
#include <openssl/rand.h>

static VALUE mOSSL, eOSSLError, eRandomError, eHMACError, eCipherError, eAuthTagError;
static inline void rb_str_set_len(VALUE str, long len) {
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
        (NUM2LONG(values[i]) < 0 || NUM2LONG(values[i]) > 10000000))
      rb_raise(rb_eArgError, "iterations out of range");
    if (!strcmp(keys[i], "length") &&
        (NUM2LONG(values[i]) < 1 || NUM2LONG(values[i]) > 65535))
      rb_raise(rb_eArgError, "length out of range");
  }
  // Bound memory and CPU before passing work factors to libcrypto, even
  // when callers enter through the generated native method directly.
  if (required == 5 && !strcmp(keys[1], "N")) {
    long n = NUM2LONG(values[1]), r = NUM2LONG(values[2]), p = NUM2LONG(values[3]);
    if (n < 2 || r < 1 || p < 1 || n > 262144 / r || n * r > 1048576 / p)
      rb_raise(rb_eArgError, "scrypt work factors outside SDK limits");
  }
  return required;
}

// A one-shot call owns one EVP context. On an exception the next invocation
// or VM close releases it. No EVP pointer enters the guest.
typedef struct {
  void *md;
  EVP_MD *fetched;
  void *cipher, *fetched_cipher;
  EVP_PKEY *key;
  EVP_PKEY *peer;
  BIGNUM *param;
  EC_GROUP *group;
  EC_POINT *point, *other_point;
  void *point_result;
  BIGNUM *ec_params[7];
  BN_CTX *bn_ctx;
  X509_NAME *names[2];
  X509 *certs[2];
  X509_CRL *crl;
  OCSP_CERTID *cid;
  OCSP_REQUEST *oc_req;
  OCSP_RESPONSE *oc_res;
  OCSP_BASICRESP *oc_basic;
  OCSP_SINGLERESP *oc_single;
  PKCS12 *p12;
  NETSCAPE_SPKI *spki;
  void *p7;
  PKCS7_SIGNER_INFO *signer;
  VALUE p7_data, p7_error;
  X509_REVOKED *revoked;
  X509_STORE *store;
  X509_STORE_CTX *verify;
  STACK_OF(X509) *untrusted;
  X509_EXTENSION *extension;
  X509_ATTRIBUTE *attribute;
  X509_REQ *request;
  CONF *config;
  STACK_OF(OPENSSL_CSTRING) *sections;
  VALUE events;
  ASN1_OBJECT *oid;
  BIO *output;
  char *line;
  PKCS8_PRIV_KEY_INFO *pkcs8;
  SSL_SESSION *session, *other_session;
  bool key_set;
} g_crypto;
static void g_crypto_free(void *storage) {
  g_crypto *state = storage;
  SSL_SESSION_free(state->session);
  SSL_SESSION_free(state->other_session);
  OCSP_CERTID_free(state->cid);
  OCSP_REQUEST_free(state->oc_req);
  OCSP_RESPONSE_free(state->oc_res);
  OCSP_BASICRESP_free(state->oc_basic);
  OCSP_SINGLERESP_free(state->oc_single);
  EVP_PKEY_free(state->key);
  EVP_PKEY_free(state->peer);
  BN_clear_free(state->param);
  EC_POINT_free(state->point);
  EC_POINT_free(state->other_point);
  EC_POINT_free(state->point_result);
  for (int i = 0; i < 7; ++i) BN_clear_free(state->ec_params[i]);
  EC_GROUP_free(state->group);
  BN_CTX_free(state->bn_ctx);
  X509_CRL_free(state->crl);
  PKCS12_free(state->p12);
  NETSCAPE_SPKI_free(state->spki);
  PKCS7_free(state->p7);
  PKCS7_SIGNER_INFO_free(state->signer);
  X509_REVOKED_free(state->revoked);
  X509_STORE_CTX_free(state->verify);
  sk_X509_pop_free(state->untrusted, X509_free);
  X509_STORE_free(state->store);
  X509_free(state->certs[0]);
  X509_free(state->certs[1]);
  X509_EXTENSION_free(state->extension);
  X509_ATTRIBUTE_free(state->attribute);
  X509_REQ_free(state->request);
  sk_OPENSSL_CSTRING_free(state->sections);
  NCONF_free(state->config);
  X509_NAME_free(state->names[0]);
  X509_NAME_free(state->names[1]);
  ASN1_OBJECT_free(state->oid);
  BIO_free(state->output);
  OPENSSL_free(state->line);
  PKCS8_PRIV_KEY_INFO_free(state->pkcs8);
  EVP_MD_CTX_free(state->md);
  EVP_MD_free(state->fetched);
  EVP_CIPHER_CTX_free(state->cipher);
  EVP_CIPHER_free(state->fetched_cipher);
  memset(state, 0, sizeof(*state));
}
// Short-lived crypto scratch is reset between calls. TLS sessions live until
// explicit shutdown or VM teardown, independently of scratch resets.
#define G_TLS_LIMIT 128
#ifdef G_HAS_HPKE
#define G_HPKE_LIMIT 128
void gr_hpke_free(void *);
#endif
typedef struct g_tls_cache g_tls_cache;
static void g_cache_free(g_tls_cache *);
typedef struct {
  g_tls_cache *caches[G_TLS_LIMIT];
  g_crypto scratch;
#ifdef G_HAS_HPKE
  void *hpke[G_HPKE_LIMIT];
  int hpke_ids[G_HPKE_LIMIT], hpke_sequence;
  bool hpke_sender[G_HPKE_LIMIT];
#endif
  SSL *sessions[G_TLS_LIMIT];
  long ids[G_TLS_LIMIT], sequence;
} g_crypto_vm;
static void g_tls_free(SSL *);
static void g_crypto_close(void *storage) {
  g_crypto_vm *vm = storage;
  for (int i = 0; i < G_TLS_LIMIT; ++i)
    g_tls_free(vm->sessions[i]);
  for (int i = 0; i < G_TLS_LIMIT; ++i)
    g_cache_free(vm->caches[i]);
#ifdef G_HAS_HPKE
  for (int i = 0; i < G_HPKE_LIMIT; ++i)
    gr_hpke_free(vm->hpke[i]);
#endif
  g_crypto_free(&vm->scratch);
}
static g_crypto_vm *g_crypto_sessions(void) {
  return gruby_vm_data(sizeof(g_crypto_vm), g_crypto_close);
}
static g_crypto *g_crypto_state(void) {
  return &g_crypto_sessions()->scratch;
}
typedef uintptr_t word;
#undef rb_intern
word rb_intern(const char *s) { return (word)s; }
word gr_ssl_bool(int b) { return (word)(b ? Qtrue : Qfalse); }
void gr_ssl_reset(void) { g_crypto_free(g_crypto_state()); }
_Noreturn void gr_ssl_fail(int cipher) {
  gr_ssl_reset();
  ERR_clear_error();
  if (cipher == 2) rb_raise(eAuthTagError, "authentication tag verification failed");
  rb_raise(cipher ? eCipherError : rb_eArgError, "OpenSSL operation failed");
}
word gr_ssl_new(const char *p, long n) {
  if (n < 0 || n > 65535)
    gr_ssl_fail(0);
  return (word)rb_str_new(p, n);
}
char *gr_ssl_ptr(word v) { return RSTRING_PTR((VALUE)v); }
long gr_ssl_len(word v) { return RSTRING_LEN((VALUE)v); }
long gr_ssl_num(word v) { return NUM2INT((VALUE)v); }
void gr_ssl_size(word v, long n) { rb_str_set_len((VALUE)v, n); }
int gr_ssl_scan(int n, word *args, const char *fmt, word **out) {
  int required = fmt[0] - '0',
      total = required + (!fmt[1] ? 0 : fmt[1] == ':' ? 1 : fmt[1] - '0');
  if (n < required || n > total || (fmt[1] == ':' && n != total))
    gr_ssl_fail(0);
  for (int i = 0; i < total; i++)
    *out[i] = i < n ? args[i] : 0;
  return fmt[1] == ':' ? required : n;
}
int gr_ssl_kwargs(word hash, const word *keys, int n, int optional, word *out) {
  ID names[5];
  VALUE values[5];
  if (n < 0 || n > 5)
    gr_ssl_fail(0);
  for (int i = 0; i < n; i++)
    names[i] = (ID)keys[i];
  int count = rb_get_kwargs((VALUE)hash, names, n, optional, values);
  for (int i = 0; i < count; i++)
    out[i] = (word)values[i];
  return count;
}
const EVP_MD *gr_ssl_md(word name, volatile word *holder) {
  VALUE unused;
  *holder = 0;
  return ossl_evp_md_fetch((VALUE)name, &unused);
}
void **gr_ssl_slot(int cipher) {
  g_crypto *s = g_crypto_state();
  if (cipher == 2) return &s->fetched_cipher;
  return cipher ? &s->cipher : &s->md;
}
void gr_ssl_set(word id, word v) {
  if (!strcmp((const char *)id, "key_set"))
    g_crypto_state()->key_set = (VALUE)v == Qtrue;
}
word gr_ssl_get(word id) {
  return !strcmp((const char *)id, "key_set") && g_crypto_state()->key_set
             ? (word)Qtrue
             : 0;
}
static VALUE checked_cipher(VALUE name) {
  VALUE mode = rb_str_new(RSTRING_PTR(name), RSTRING_LEN(name));
  const char *s = StringValueCStr(mode);
  if ((strncmp(s, "aes-128-", 8) && strncmp(s, "aes-192-", 8) &&
       strncmp(s, "aes-256-", 8)) ||
      (strcmp(s + 8, "gcm") && strcmp(s + 8, "cbc") && strcmp(s + 8, "ctr") &&
       strcmp(s + 8, "ecb") && strcmp(s + 8, "cfb") && strcmp(s + 8, "ofb") &&
       strcmp(s + 8, "ccm") && strcmp(s + 8, "ocb") &&
       strcmp(s + 8, "gcm-siv") && strcmp(s + 8, "wrap-pad")))
    rb_raise(eCipherError, "unsupported cipher");
  return mode;
}
typedef word (*ssl_fn1)(word);
static VALUE g_cipher_available(VALUE owner, VALUE name) {
  VALUE mode = checked_cipher(name);
  EVP_CIPHER *cipher = EVP_CIPHER_fetch(NULL, StringValueCStr(mode), NULL);
  if (!cipher) {
    ERR_clear_error();
    return Qfalse;
  }
  EVP_CIPHER_free(cipher);
  return Qtrue;
}
word gr_ssl_array(void) { return (word)rb_ary_new(); }
word gr_ssl_push(word ary, word value) {
  rb_ary_push((VALUE)ary, (VALUE)value);
  return ary;
}
static ssl_fn1 call_ossl_debug_get;
static VALUE g_ssl_debug(VALUE self) {
  return (VALUE)call_ossl_debug_get((word)self);
}
static ssl_fn1 call_ossl_get_errors;
static VALUE g_ssl_errors(VALUE self) {
  return (VALUE)call_ossl_get_errors((word)self);
}
static ssl_fn1 call_ossl_cipher_encrypt;
static VALUE ossl_cipher_encrypt(VALUE a) {
  return (VALUE)call_ossl_cipher_encrypt((word)a);
}
static ssl_fn1 call_ossl_cipher_decrypt;
static VALUE ossl_cipher_decrypt(VALUE a) {
  return (VALUE)call_ossl_cipher_decrypt((word)a);
}
static ssl_fn1 call_ossl_cipher_final;
static VALUE ossl_cipher_final(VALUE a) {
  return (VALUE)call_ossl_cipher_final((word)a);
}
static ssl_fn1 call_ossl_hmac_digest;
static VALUE ossl_hmac_digest(VALUE a) {
  return (VALUE)call_ossl_hmac_digest((word)a);
}
typedef word (*ssl_fn2)(word, word);
static ssl_fn2 call_ossl_cipher_set_padding, call_ossl_cipher_set_iv_length;
static ssl_fn2 call_ossl_cipher_initialize;
static VALUE ossl_cipher_initialize(VALUE a, VALUE b) {
  return (VALUE)call_ossl_cipher_initialize((word)a, (word)b);
}
static ssl_fn2 call_ossl_cipher_set_key;
static VALUE ossl_cipher_set_key(VALUE a, VALUE b) {
  return (VALUE)call_ossl_cipher_set_key((word)a, (word)b);
}
static ssl_fn2 call_ossl_cipher_set_iv;
static VALUE ossl_cipher_set_iv(VALUE a, VALUE b) {
  return (VALUE)call_ossl_cipher_set_iv((word)a, (word)b);
}
static ssl_fn2 call_ossl_cipher_set_auth_tag;
static ssl_fn2 call_ossl_cipher_set_auth_tag_len, call_ossl_cipher_set_ccm_data_len;
static VALUE ossl_cipher_set_auth_tag(VALUE a, VALUE b) {
  return (VALUE)call_ossl_cipher_set_auth_tag((word)a, (word)b);
}
static ssl_fn2 call_ossl_cipher_set_auth_data;
static VALUE ossl_cipher_set_auth_data(VALUE a, VALUE b) {
  return (VALUE)call_ossl_cipher_set_auth_data((word)a, (word)b);
}
static ssl_fn2 call_ossl_hmac_update;
static VALUE ossl_hmac_update(VALUE a, VALUE b) {
  return (VALUE)call_ossl_hmac_update((word)a, (word)b);
}
static ssl_fn2 call_ossl_rand_bytes;
static VALUE ossl_rand_bytes(VALUE a, VALUE b) {
  return (VALUE)call_ossl_rand_bytes((word)a, (word)b);
}
typedef word (*ssl_fn3)(word, word, word);
static ssl_fn3 call_ossl_hmac_initialize;
static VALUE ossl_hmac_initialize(VALUE a, VALUE b, VALUE c) {
  return (VALUE)call_ossl_hmac_initialize((word)a, (word)b, (word)c);
}
static ssl_fn3 call_ossl_crypto_fixed_length_secure_compare;
static VALUE ossl_crypto_fixed_length_secure_compare(VALUE a, VALUE b,
                                                     VALUE c) {
  return (VALUE)call_ossl_crypto_fixed_length_secure_compare((word)a, (word)b,
                                                             (word)c);
}
typedef word (*ssl_fn0)(int, word *, word);
static ssl_fn0 call_ossl_cipher_update;
static VALUE ossl_cipher_update(int n, VALUE *args, VALUE owner) {
  word words[2];
  if (n < 0 || n > 2)
    gr_ssl_fail(0);
  for (int i = 0; i < n; i++)
    words[i] = (word)args[i];
  return (VALUE)call_ossl_cipher_update(n, words, (word)owner);
}
static ssl_fn0 call_ossl_cipher_get_auth_tag;
static VALUE ossl_cipher_get_auth_tag(int n, VALUE *args, VALUE owner) {
  word words[2];
  if (n < 0 || n > 2)
    gr_ssl_fail(0);
  for (int i = 0; i < n; i++)
    words[i] = (word)args[i];
  return (VALUE)call_ossl_cipher_get_auth_tag(n, words, (word)owner);
}
static ssl_fn0 call_ossl_cipher_pkcs5_keyivgen;
static ssl_fn0 call_kdf_pbkdf2_hmac, call_kdf_hkdf, call_kdf_scrypt;
_Noreturn void gr_kdf_error(const char *operation) {
  const char *reason = ERR_reason_error_string(ERR_peek_last_error());
  char message[256];
  snprintf(message, sizeof(message), "%s: %s", operation, reason ? reason : "operation failed");
  ERR_clear_error();
  rb_raise(rb_eArgError, "%s", message);
}
static VALUE g_kdf(ssl_fn0 fn, int n, VALUE *args, VALUE owner) {
  if (!fn || n != 2)
    gr_ssl_fail(0);
  word words[2] = {(word)args[0], (word)args[1]};
  ERR_clear_error();
  return (VALUE)fn(n, words, (word)owner);
}
static VALUE kdf_pbkdf2_hmac(int n, VALUE *args, VALUE owner) {
  return g_kdf(call_kdf_pbkdf2_hmac, n, args, owner);
}
static VALUE kdf_hkdf(int n, VALUE *args, VALUE owner) {
  return g_kdf(call_kdf_hkdf, n, args, owner);
}
static VALUE kdf_scrypt(int n, VALUE *args, VALUE owner) {
  return g_kdf(call_kdf_scrypt, n, args, owner);
}
void gr_ssl_register(const char *name, void (*fn)(void)) {
  if (!strcmp(name, "ossl_debug_get"))
    call_ossl_debug_get = (ssl_fn1)fn;
  if (!strcmp(name, "ossl_get_errors"))
    call_ossl_get_errors = (ssl_fn1)fn;
  if (!strcmp(name, "ossl_cipher_encrypt"))
    call_ossl_cipher_encrypt = (ssl_fn1)fn;
  if (!strcmp(name, "ossl_cipher_decrypt"))
    call_ossl_cipher_decrypt = (ssl_fn1)fn;
  if (!strcmp(name, "ossl_cipher_final"))
    call_ossl_cipher_final = (ssl_fn1)fn;
  if (!strcmp(name, "ossl_hmac_digest"))
    call_ossl_hmac_digest = (ssl_fn1)fn;
  if (!strcmp(name, "ossl_cipher_initialize"))
    call_ossl_cipher_initialize = (ssl_fn2)fn;
  if (!strcmp(name, "ossl_cipher_set_iv_length"))
    call_ossl_cipher_set_iv_length = (ssl_fn2)fn;
  if (!strcmp(name, "ossl_cipher_set_padding"))
    call_ossl_cipher_set_padding = (ssl_fn2)fn;
  if (!strcmp(name, "ossl_cipher_pkcs5_keyivgen"))
    call_ossl_cipher_pkcs5_keyivgen = (ssl_fn0)fn;
  if (!strcmp(name, "ossl_cipher_set_key"))
    call_ossl_cipher_set_key = (ssl_fn2)fn;
  if (!strcmp(name, "ossl_cipher_set_iv"))
    call_ossl_cipher_set_iv = (ssl_fn2)fn;
  if (!strcmp(name, "ossl_cipher_set_auth_tag_len"))
    call_ossl_cipher_set_auth_tag_len = (ssl_fn2)fn;
  if (!strcmp(name, "ossl_cipher_set_ccm_data_len"))
    call_ossl_cipher_set_ccm_data_len = (ssl_fn2)fn;
  if (!strcmp(name, "ossl_cipher_set_auth_tag"))
    call_ossl_cipher_set_auth_tag = (ssl_fn2)fn;
  if (!strcmp(name, "ossl_cipher_set_auth_data"))
    call_ossl_cipher_set_auth_data = (ssl_fn2)fn;
  if (!strcmp(name, "ossl_hmac_update"))
    call_ossl_hmac_update = (ssl_fn2)fn;
  if (!strcmp(name, "ossl_rand_bytes"))
    call_ossl_rand_bytes = (ssl_fn2)fn;
  if (!strcmp(name, "ossl_hmac_initialize"))
    call_ossl_hmac_initialize = (ssl_fn3)fn;
  if (!strcmp(name, "ossl_crypto_fixed_length_secure_compare"))
    call_ossl_crypto_fixed_length_secure_compare = (ssl_fn3)fn;
  if (!strcmp(name, "ossl_cipher_update"))
    call_ossl_cipher_update = (ssl_fn0)fn;
  if (!strcmp(name, "ossl_cipher_get_auth_tag"))
    call_ossl_cipher_get_auth_tag = (ssl_fn0)fn;
  if (!strcmp(name, "kdf_pbkdf2_hmac"))
    call_kdf_pbkdf2_hmac = (ssl_fn0)fn;
  if (!strcmp(name, "kdf_scrypt"))
    call_kdf_scrypt = (ssl_fn0)fn;
  if (!strcmp(name, "kdf_hkdf"))
    call_kdf_hkdf = (ssl_fn0)fn;
}
// Use the upstream cipher lifecycle within one invocation. Authentication
// must finish before any decrypted output is returned to the guest.
static VALUE g_crypt(int argc, VALUE *args, VALUE owner) {
  if (argc != 8 && argc != 10)
    rb_raise(rb_eArgError, "invalid cipher arguments");
  int decrypt = RTEST(args[1]);
  ossl_cipher_initialize(owner, checked_cipher(args[0]));
  if (decrypt)
    ossl_cipher_decrypt(owner);
  else
    ossl_cipher_encrypt(owner);
  EVP_CIPHER_CTX *ctx = g_crypto_state()->cipher;
  int aead = EVP_CIPHER_flags(EVP_CIPHER_CTX_cipher(ctx)) & EVP_CIPH_FLAG_AEAD_CIPHER;
  int ccm = EVP_CIPHER_CTX_mode(ctx) == EVP_CIPH_CCM_MODE;
  int ocb = EVP_CIPHER_CTX_mode(ctx) == EVP_CIPH_OCB_MODE;
  int tag_len = 16;
  if (ccm || ocb) {
    if (!aead || argc != 10 || !call_ossl_cipher_set_auth_tag_len ||
        (ccm && !call_ossl_cipher_set_ccm_data_len)) gr_ssl_fail(1);
    long length = NUM2LONG(args[8]);
    if (length < 1 || length > 16 ||
        (ccm && (length < 4 || length % 2))) gr_ssl_fail(1);
    tag_len = (int)length;
    if (ccm && NUM2LONG(args[9]) != RSTRING_LEN(args[6])) gr_ssl_fail(1);
    call_ossl_cipher_set_auth_tag_len((word)owner, (word)args[8]);
  } else if (argc != 8) {
    gr_ssl_fail(1);
  }
  if (!NIL_P(args[7]))
    call_ossl_cipher_set_padding((word)owner, (word)args[7]);
  if (TYPE(args[2]) == T_ARRAY) {
    // Pass the original parameters straight to ossl_cipher_pkcs5_keyivgen.
    // Its stack buffers are cleansed by the extension after initialization.
    if (aead || RARRAY_LEN(args[2]) != 4)
      gr_ssl_fail(1);
    word params[4];
    for (int i = 0; i < 4; ++i)
      params[i] = (word)rb_ary_entry(args[2], i);
    long iterations = NUM2LONG((VALUE)params[2]);
    if (iterations < 1 || iterations > 10000000)
      gr_ssl_fail(1);
    Check_Type((VALUE)params[0], T_STRING);
    if (!NIL_P((VALUE)params[1])) Check_Type((VALUE)params[1], T_STRING);
    if (!NIL_P((VALUE)params[3])) Check_Type((VALUE)params[3], T_STRING);
    call_ossl_cipher_pkcs5_keyivgen(4, params, (word)owner);
  } else {
    if (aead) {
      long len = RSTRING_LEN(args[3]);
      if (len < 1 || len > 128)
        gr_ssl_fail(1);
      if (len != EVP_CIPHER_CTX_iv_length(ctx))
        call_ossl_cipher_set_iv_length((word)owner, (word)INT2NUM(len));
    }
    ossl_cipher_set_key(owner, args[2]);
    if (!NIL_P(args[3])) {
      ossl_cipher_set_iv(owner, args[3]);
    } else if (EVP_CIPHER_CTX_iv_length(ctx) && EVP_CIPHER_CTX_mode(ctx) != EVP_CIPH_WRAP_MODE) {
      gr_ssl_fail(1);
    }
  }
  if (aead) {
    if (decrypt) {
      if (NIL_P(args[5]) || RSTRING_LEN(args[5]) != tag_len)
        gr_ssl_fail(1);
      ossl_cipher_set_auth_tag(owner, args[5]);
    }
    if (ccm)
      call_ossl_cipher_set_ccm_data_len((word)owner, (word)args[9]);
    ossl_cipher_set_auth_data(owner, args[4]);
  }
  VALUE data = ossl_cipher_update(1, &args[6], owner);
  VALUE final = ossl_cipher_final(owner);
  // The guest holds the configured length across calls. Supply it
  // explicitly instead of relying on MRI instance variables.
  VALUE tag = Qnil;
  if (aead && !decrypt) {
    VALUE length = INT2NUM(tag_len);
    tag = ossl_cipher_get_auth_tag(1, &length, owner);
  }
  g_crypto_free(g_crypto_state());
  return rb_ary_new_from_args(3, data, final, tag);
}
// Recreate an upstream EVP context from guest bytes on each operation.
extern const EVP_MD *ossl_evp_md_fetch_native(word, word *);
extern word gr_digest_finish(EVP_MD_CTX *, word, word);
EVP_MD **gr_digest_slot(void) { return &g_crypto_state()->fetched; }
extern word gr_digests(void);
static VALUE g_digests(VALUE owner) {
  return (VALUE)gr_digests();
}
static VALUE g_hash(VALUE owner, VALUE hash, VALUE data, VALUE length) {
  gr_ssl_reset();
  ERR_clear_error();
  Check_Type(hash, T_STRING);
  VALUE copy = rb_str_new(RSTRING_PTR(hash), RSTRING_LEN(hash));
  StringValueCStr(copy);
  word holder;
  const EVP_MD *md = ossl_evp_md_fetch_native((word)copy, &holder);
  VALUE result;
  if (NIL_P(data)) {
    int nid = EVP_MD_get_type(md);
    const char *name = nid ? OBJ_nid2sn(nid) : EVP_MD_get0_name(md);
    result = rb_ary_new_from_args(3, rb_str_new_cstr(name), INT2NUM(EVP_MD_get_size(md)),
                                  INT2NUM(EVP_MD_get_block_size(md)));
  } else {
    Check_Type(data, T_STRING);
    if (!NIL_P(length) && (NUM2LONG(length) < 0 || NUM2LONG(length) > 65535))
      gr_ssl_fail(0);
    EVP_MD_CTX *ctx = g_crypto_state()->md = EVP_MD_CTX_new();
    if (!ctx || !EVP_DigestInit_ex(ctx, md, NULL))
      gr_ssl_fail(0);
    result = (VALUE)gr_digest_finish(ctx, (word)data, (word)length);
  }
  gr_ssl_reset();
  ERR_clear_error();
  return result;
}
static VALUE g_digest(VALUE owner, VALUE hash, VALUE key, VALUE data) {
  ossl_hmac_initialize(owner, key, hash);
  ossl_hmac_update(owner, data);
  VALUE result = ossl_hmac_digest(owner);
  gr_ssl_reset();
  return result;
}
static VALUE g_ssl_versions(VALUE self) {
  return rb_ary_new_from_args(3, rb_str_new_cstr(OPENSSL_VERSION_TEXT),
      rb_str_new_cstr(OpenSSL_version(OPENSSL_VERSION)), LONG2NUM(OPENSSL_VERSION_NUMBER));
}
static VALUE g_fips_mode(VALUE self) {
  return EVP_default_properties_is_fips_enabled(NULL) ? Qtrue : Qfalse;
}
// The default OpenSSL properties belong to the entire host process.
// Allow idempotent assignments without writing to the shared context.
static VALUE g_fips_mode_set(VALUE self, VALUE enabled) {
  if (!!RTEST(enabled) != !!RTEST(g_fips_mode(self)))
    rb_raise(eOSSLError, "cannot change the host OpenSSL FIPS mode");
  return enabled;
}
#include <gruby/openssl_bn.h>
#include <gruby/openssl_params.h>
#include <gruby/openssl_pkey.h>
#include <gruby/openssl_hpke.h>
#include <gruby/openssl_ec.h>
#include <gruby/openssl_name.h>
#include <gruby/openssl_asn1.h>
#include <gruby/openssl_cert.h>
#include <gruby/openssl_pkcs12.h>
#include <gruby/openssl_store.h>
#include <gruby/openssl_ocsp.h>
#include <gruby/openssl_pkcs7.h>
#include <gruby/openssl_spki.h>
#include <gruby/openssl_tls.h>
extern void Init_openssl(void);
#undef GRUBY_INIT
#define GRUBY_INIT Init_gruby_openssl
void Init_gruby_openssl(void) {
  Init_openssl();
  mOSSL = rb_define_module("OpenSSL");
  eOSSLError = rb_define_class_under(mOSSL, "OpenSSLError", rb_cObject);
  rb_define_singleton_method(mOSSL, "__versions", g_ssl_versions, 0);
  rb_define_singleton_method(mOSSL, "debug", g_ssl_debug, 0);
  rb_define_singleton_method(mOSSL, "errors", g_ssl_errors, 0);
  rb_define_singleton_method(mOSSL, "fips_mode", g_fips_mode, 0);
  rb_define_singleton_method(mOSSL, "fips_mode=", g_fips_mode_set, 1);
  rb_define_singleton_method(rb_define_module_under(mOSSL, "PKey"),
                             "__native_read", g_key_read, 2);
#ifdef G_HAS_HPKE
  rb_define_singleton_method(mOSSL, "__hpke_setup", g_hpke_setup, 2);
  rb_define_singleton_method(mOSSL, "__hpke", g_hpke, 3);
#endif
  rb_define_singleton_method(mOSSL, "__tls_cached_open", g_tls_cached_open, 2);
  rb_define_singleton_method(mOSSL, "__tls_cache", g_cache, 3);
  rb_define_singleton_method(mOSSL, "__session", g_session, 3);
  rb_define_singleton_method(mOSSL, "__tls", g_tls, 3);
  gruby_define_callback_method(mOSSL, "__tls_events", g_tls, 3);
#ifdef GR_DTLS
  rb_define_singleton_method(mOSSL, "__dtls_open", g_dtls_open, 2);
#endif
  rb_define_singleton_method(mOSSL, "__tls_open", g_tls_open, 4);
  rb_define_singleton_method(mOSSL, "__store_verify", g_store_verify, 4);
  rb_define_singleton_method(mOSSL, "__store_constants", g_store_constants, 0);
  rb_define_singleton_method(mOSSL, "__ssl_constants", g_ssl_constants, 0);
  rb_define_singleton_method(mOSSL, "__tls_defaults", g_tls_defaults, 3);
  rb_define_singleton_method(mOSSL, "__tls_options", g_tls_options, 0);
  rb_define_singleton_method(mOSSL, "__tls_check", g_tls_check, 2);
  rb_define_singleton_method(mOSSL, "__bn", g_bn_call, 4);
  g_init_x509_name();
  g_init_asn1();
  g_init_cert();
  rb_define_singleton_method(mOSSL, "__ocsp_constants", g_ocsp_constants, 0);
  rb_define_singleton_method(mOSSL, "__ocsp", g_ocsp, 4);
  rb_define_singleton_method(mOSSL, "__spki", g_spki_call, 3);
  rb_define_singleton_method(mOSSL, "__pkcs7", g_p7_call, 3);
  rb_define_singleton_method(mOSSL, "__pkcs7_constants", g_p7_constants, 0);
  rb_define_singleton_method(mOSSL, "__pkcs12", g_p12_call, 3);
  VALUE pkey = rb_define_module_under(mOSSL, "PKey");
  rb_define_singleton_method(pkey, "__export", g_key_export, 4);
  rb_define_singleton_method(pkey, "__rsa_public", g_rsa_public, 1);
  rb_define_singleton_method(pkey, "__ec_check", g_ec_check, 2);
  rb_define_singleton_method(pkey, "__ec_curves", g_ec_curves, 0);
  rb_define_singleton_method(pkey, "__ec_field", g_ec_field, 3);
  rb_define_singleton_method(pkey, "__ec_point", g_ec_point, 4);
  rb_define_singleton_method(pkey, "__ec_operation", g_ec_operation, 4);
  rb_define_singleton_method(pkey, "__parameters", g_parameters, 3);
  gruby_define_callback_method(pkey, "__parameters_progress", g_parameters, 3);
  rb_define_singleton_method(pkey, "__from_params", g_key_from_params, 2);
  rb_define_singleton_method(pkey, "__dh_params", g_dh_params, 2);
  rb_define_singleton_method(pkey, "__compare", g_key_compare, 2);
  rb_define_singleton_method(pkey, "__derive", g_key_derive, 2);
  rb_define_singleton_method(pkey, "__param", g_key_param, 3);
  rb_define_singleton_method(pkey, "__operate", g_key_operation, 4);
  rb_define_singleton_method(pkey, "__signature", g_key_signature, 4);
  rb_define_singleton_method(pkey, "__raw_key", g_raw_key, 3);
  rb_define_singleton_method(pkey, "__generate", g_key_generate, 2);
  gruby_define_callback_method(pkey, "__generate_progress", g_rsa_progress, 2);
  VALUE random = rb_define_module_under(mOSSL, "Random");
  eRandomError = rb_define_class_under(random, "RandomError", eOSSLError);
  rb_define_module_function(random, "random_bytes", ossl_rand_bytes, 1);
  rb_define_singleton_method(mOSSL, "fixed_length_secure_compare",
                             ossl_crypto_fixed_length_secure_compare, 2);
  eHMACError = rb_define_class_under(mOSSL, "HMACError", eOSSLError);
  rb_define_singleton_method(mOSSL, "__digests", g_digests, 0);
  rb_define_singleton_method(mOSSL, "__digest", g_hash, 3);
  VALUE hmac = rb_define_class_under(mOSSL, "HMAC", rb_cObject);
  rb_define_singleton_method(hmac, "__native_digest", g_digest, 3);
  VALUE cipher = rb_define_class_under(mOSSL, "Cipher", rb_cObject);
  eCipherError = rb_define_class_under(cipher, "CipherError", rb_cObject);
  eAuthTagError = rb_define_class_under(cipher, "AuthTagError", eCipherError);
  rb_define_singleton_method(cipher, "__available", g_cipher_available, 1);
  rb_define_singleton_method(cipher, "__native_crypt", g_crypt, -1);
  VALUE kdf = rb_define_module_under(mOSSL, "KDF");
  rb_define_module_function(kdf, "pbkdf2_hmac", kdf_pbkdf2_hmac, -1);
  if (call_kdf_scrypt)
    rb_define_module_function(kdf, "__native_scrypt", kdf_scrypt, -1);
  rb_define_module_function(kdf, "hkdf", kdf_hkdf, -1);
}
