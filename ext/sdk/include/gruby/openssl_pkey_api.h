// The password callback receives bounded guest bytes and never reads a tty.
#define GR_OSSL
#include "openssl_api.h"
int gr_ssl_password(char *, int, int, void *);
#define ossl_pem_passwd_cb gr_ssl_password

// The two callers decode PKCS#8 with d2i_AutoPrivateKey for signing and
// SubjectPublicKeyInfo with d2i_PUBKEY for verification. There is no Ruby
// EVP_PKEY instance in the host process.
#undef GetPKey
struct gr_key_view {
  EVP_PKEY *key;
  int private_key;
};
#define GetPKey(obj, ptr) ((ptr) = ((struct gr_key_view *)(obj))->key)
#undef OSSL_PKEY_IS_PRIVATE
#define OSSL_PKEY_IS_PRIVATE(obj) (((struct gr_key_view *)(obj))->private_key)
#undef rb_respond_to
#define rb_respond_to(...) 1
#undef rb_funcallv
#define rb_funcallv(...) Qfalse
VALUE gr_asn1_bytes(const char *, long, int *);
#define ossl_str_new gr_asn1_bytes
// Key options are never supplied to this adapter. Reject unsupported
// protected Ruby callbacks if a future caller requests them.
#define rb_protect(fn, arg, state) (*(state) = 1, Qnil)
static VALUE ossl_pkey_sign(int, VALUE *, VALUE);
static VALUE ossl_pkey_verify(int, VALUE *, VALUE);
VALUE gr_pkey_signature(EVP_PKEY *key, VALUE digest, VALUE data, VALUE signature) {
  struct gr_key_view view = {key, NIL_P(signature)};
  if (NIL_P(signature)) {
    VALUE args[] = {digest, data};
    return ossl_pkey_sign(2, args, (VALUE)&view);
  }
  VALUE args[] = {digest, signature, data};
  return ossl_pkey_verify(3, args, (VALUE)&view);
}
static VALUE ossl_pkey_raw_public_key(VALUE);
static VALUE ossl_pkey_raw_private_key(VALUE);
VALUE gr_raw_key(EVP_PKEY *key, int private_key) {
  struct gr_key_view view = {key, private_key};
  return private_key ? ossl_pkey_raw_private_key((VALUE)&view)
                     : ossl_pkey_raw_public_key((VALUE)&view);
}
