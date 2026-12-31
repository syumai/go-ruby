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
static char gr_base_marker;
EVP_PKEY *gr_param_key(void);
#define GetPKey(obj, ptr) ((ptr) = (obj) == (VALUE)&gr_base_marker ? gr_param_key() : ((struct gr_key_view *)(obj))->key)
#undef OSSL_PKEY_IS_PRIVATE
#define OSSL_PKEY_IS_PRIVATE(obj) (((struct gr_key_view *)(obj))->private_key)
#undef rb_respond_to
#define rb_respond_to(...) 1
#undef rb_funcallv
#define rb_funcallv(...) Qfalse
VALUE gr_asn1_bytes(const char *, long, int *);
#define ossl_str_new gr_asn1_bytes
// Dispatch the protected operations used by pkey_generate. The wrapper
// passes a host key to the snapshotter, without allocating a host Ruby
// object. Options are validated before creating the EVP_PKEY_CTX.
struct gr_rsa_options {
  int bits;
  unsigned long exponent;
  const char **controls;
};
static VALUE gr_key_options(VALUE arg, int *state) {
  VALUE *args = (VALUE *)arg;
  EVP_PKEY_CTX *ctx = (EVP_PKEY_CTX *)args[0];
  struct gr_rsa_options *rsa = (struct gr_rsa_options *)args[1];
  if (rsa->controls) {
    *state = 0;
    for (const char **p = rsa->controls; *p; p += 2) {
      if (EVP_PKEY_CTX_ctrl_str(ctx, p[0], p[1]) <= 0) {
        *state = 1;
        break;
      }
    }
    return Qnil;
  }
  BIGNUM *e = BN_new();
  *state = !(e && BN_set_word(e, rsa->exponent) &&
             EVP_PKEY_CTX_set_rsa_keygen_bits(ctx, rsa->bits) > 0 &&
             EVP_PKEY_CTX_set1_rsa_keygen_pubexp(ctx, e) > 0);
  BN_free(e);
  return Qnil;
}
#define rb_protect(fn, arg, state) gr_protect_##fn(arg, state)
#define gr_protect_pkey_wrap0(arg, state) (*(state) = 0, (arg))
#define gr_protect_pkey_ctx_apply_options0 gr_key_options
#define gr_protect_call_check_ints0(arg, state) (*(state) = 0)
int gr_key_block_given(void);
VALUE gr_key_info(int);
VALUE gr_key_yield(int, const VALUE *);
VALUE gr_key_protect(VALUE (*)(VALUE), VALUE, int *);
// Only the protected progress callback uses ALLOCA_N in ossl_pkey.c.
#undef ALLOCA_N
#define ALLOCA_N(type, n) ((unsigned)(n) <= 16 ? (type[16]){0} : (gr_ssl_fail(0), (type *)0))
#undef INT2NUM
#define INT2NUM gr_key_info
#define rb_yield_values2 gr_key_yield
#define gr_protect_pkey_gen_cb_yield(arg, state) gr_key_protect(pkey_gen_cb_yield, arg, state)
#undef rb_block_given_p
#define rb_block_given_p() gr_key_block_given()
#define rb_thread_call_with_gvl(fn, arg) fn(arg)
// A parameter object enters pkey_generate through its PKey branch.
// Compare identity only: algorithm strings are ordinary SDK values.

#undef rb_obj_is_kind_of
#define rb_obj_is_kind_of(o, klass) ((o) == (VALUE)&gr_base_marker)
static VALUE ossl_pkey_s_generate_key(int, VALUE *, VALUE);
static VALUE ossl_pkey_s_generate_parameters(int, VALUE *, VALUE);
EVP_PKEY *gr_generate_parameters(VALUE name, const char **controls) {
  struct gr_rsa_options options = {0, 0, controls};
  VALUE args[] = {name, (VALUE)&options};
  return (EVP_PKEY *)ossl_pkey_s_generate_parameters(2, args, Qnil);
}
EVP_PKEY *gr_generate_from(void) {
  VALUE arg = (VALUE)&gr_base_marker;
  return (EVP_PKEY *)ossl_pkey_s_generate_key(1, &arg, Qnil);
}
EVP_PKEY *gr_generate_rsa(VALUE name, int bits, unsigned long exponent) {
  struct gr_rsa_options options = {bits, exponent, NULL};
  VALUE args[] = {name, (VALUE)&options};
  return (EVP_PKEY *)ossl_pkey_s_generate_key(2, args, Qnil);
}

static VALUE ossl_pkey_compare(VALUE, VALUE);
VALUE gr_key_compare(EVP_PKEY *left, EVP_PKEY *right) {
  struct gr_key_view a = {left, 0}, b = {right, 0};
  return ossl_pkey_compare((VALUE)&a, (VALUE)&b);
}

static VALUE ossl_pkey_derive(int, VALUE *, VALUE);
VALUE gr_derive(EVP_PKEY *key, EVP_PKEY *peer) {
  struct gr_key_view local = {key, 1}, remote = {peer, 0};
  VALUE arg = (VALUE)&remote;
  return ossl_pkey_derive(1, &arg, (VALUE)&local);
}

#ifdef HAVE_EVP_PKEY_ENCAPSULATE_INIT
static VALUE ossl_pkey_encapsulate(VALUE);
static VALUE ossl_pkey_decapsulate(VALUE, VALUE);
VALUE gr_key_pair(VALUE, VALUE);
#undef rb_assoc_new
#define rb_assoc_new gr_key_pair
#endif
static VALUE ossl_pkey_sign(int, VALUE *, VALUE);
static VALUE ossl_pkey_verify(int, VALUE *, VALUE);
static VALUE ossl_pkey_sign_raw(int, VALUE *, VALUE);
static VALUE ossl_pkey_verify_raw(int, VALUE *, VALUE);
static VALUE ossl_pkey_verify_recover(int, VALUE *, VALUE);
static VALUE ossl_pkey_encrypt(int, VALUE *, VALUE);
static VALUE ossl_pkey_decrypt(int, VALUE *, VALUE);
VALUE gr_pkey_operation(EVP_PKEY *key, int op, VALUE digest, VALUE data,
                        VALUE signature, const char **controls) {
  struct gr_key_view view = {key, op == 0 || op == 2 || op == 6 || op == 8};
  struct gr_rsa_options options = {.controls = controls};
  VALUE self = (VALUE)&view;
  VALUE opt = controls && *controls ? (VALUE)&options : Qnil;
  VALUE args[] = {digest, data, opt};
  VALUE verify[] = {digest, signature, data, opt};
  switch (op) {
  case 0: return ossl_pkey_sign(3, args, self);
  case 1: return ossl_pkey_verify(4, verify, self);
  case 2: return ossl_pkey_sign_raw(3, args, self);
  case 3: return ossl_pkey_verify_raw(4, verify, self);
  case 4: return ossl_pkey_verify_recover(3, args, self);
  case 5: return ossl_pkey_encrypt(2, args + 1, self);
  case 6: return ossl_pkey_decrypt(2, args + 1, self);
#ifdef HAVE_EVP_PKEY_ENCAPSULATE_INIT
  case 7: return ossl_pkey_encapsulate(self);
  case 8: return ossl_pkey_decapsulate(self, data);
#endif
  default: gr_ssl_fail(0);
  }
}
static VALUE ossl_pkey_raw_public_key(VALUE);
static VALUE ossl_pkey_raw_private_key(VALUE);
VALUE gr_raw_key(EVP_PKEY *key, int private_key) {
  struct gr_key_view view = {key, private_key};
  return private_key ? ossl_pkey_raw_private_key((VALUE)&view)
                     : ossl_pkey_raw_public_key((VALUE)&view);
}

// ossl_pkey_get_param allocates either one BIGNUM or a string. The VM's
// crypto state owns the BIGNUM until serialization or exception cleanup.
#ifdef HAVE_EVP_PKEY_GET_PARAMS
BIGNUM *gr_key_param_bn(const BIGNUM *);
void gr_key_param_utf8(VALUE);
#define ossl_bn_new(bn) ((VALUE)gr_key_param_bn(bn))
#undef GetBNPtr
#define GetBNPtr(v) ((BIGNUM *)(v))
#undef rb_enc_associate_index
#define rb_enc_associate_index(v, enc) gr_key_param_utf8(v)
static VALUE ossl_pkey_get_param(VALUE, VALUE);
VALUE gr_key_get_param(EVP_PKEY *key, VALUE name) {
  struct gr_key_view view = {key, 0};
  return ossl_pkey_get_param((VALUE)&view, name);
}
#else
VALUE gr_key_get_param(EVP_PKEY *key, VALUE name) { gr_ssl_fail(0); }
#endif

// Only g_key_export can create these arguments. No console password
// prompt or provider lookup is performed by the upstream exporter.
VALUE gr_ssl_output(BIO *);
#define ossl_membio2str gr_ssl_output
#define ossl_evp_cipher_fetch(v, holder) ((const EVP_CIPHER *)(v))
#define ossl_pem_passwd_value(v) (v)
static VALUE ossl_pkey_private_to_pem(int, VALUE *, VALUE);
static VALUE ossl_pkey_private_to_der(int, VALUE *, VALUE);
static VALUE ossl_pkey_to_text(VALUE);
VALUE gr_pkey_export(EVP_PKEY *key, int op, const EVP_CIPHER *cipher, void *password) {
  struct gr_key_view view = {key, 1};
  VALUE args[] = {(VALUE)cipher, (VALUE)password};
  switch (op) {
  case 0: return ossl_pkey_private_to_pem(2, args, (VALUE)&view);
  case 1: return ossl_pkey_private_to_der(2, args, (VALUE)&view);
  case 2: return ossl_pkey_export_traditional(2, args, (VALUE)&view, 0);
  case 3: return ossl_pkey_to_text((VALUE)&view);
  default: gr_ssl_fail(0);
  }
}
