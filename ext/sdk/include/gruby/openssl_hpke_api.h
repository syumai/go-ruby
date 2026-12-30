// Compiled into the upstream ossl_hpke.c translation unit. The only
// receivers supplied to its TypedData accessors are addresses of local
// slots or VM-owned context slots, never integers from a Ruby caller.
#include "openssl_api.h"
#ifdef HAVE_OSSL_HPKE_CTX_NEW
#include <openssl/hpke.h>

#undef RTYPEDDATA_DATA
#define RTYPEDDATA_DATA(o) (*(void **)(o))
#undef ossl_want_uninitialized
#define ossl_want_uninitialized(o, type) do { if (RTYPEDDATA_DATA(o)) gr_ssl_fail(0); } while (0)
#undef rb_obj_is_kind_of
#define rb_obj_is_kind_of(o, klass) (RTYPEDDATA_DATA(o) != NULL)
#undef GetPKey
#define GetPKey(v, key) ((key) = (EVP_PKEY *)(v))
#define ossl_pkey_wrap(key) ((VALUE)(key))
#undef rb_obj_freeze
#define rb_obj_freeze(o) (o)
#undef rb_str_resize
#define rb_str_resize gr_ssl_size
#undef ALLOC
#define ALLOC(t) ((t *)gr_hpke_alloc(sizeof(t)))
#undef ruby_xfree
#define ruby_xfree free
#undef INT2NUM
#define INT2NUM(n) ((VALUE)(n))
#undef RB_INTEGER_TYPE_P
int gr_hpke_integer(VALUE);
#define RB_INTEGER_TYPE_P gr_hpke_integer
#undef rb_sprintf
VALUE gr_hpke_names(VALUE, VALUE, VALUE);
#define rb_sprintf(fmt, a, b, c) gr_hpke_names(a, b, c)

static void *gr_hpke_alloc(size_t size) {
  void *ptr = calloc(1, size);
  if (!ptr) gr_ssl_fail(0);
  return ptr;
}

static VALUE ossl_hpke_suite_initialize(VALUE, VALUE, VALUE, VALUE);
static void ossl_hpke_suite_free(void *);
static void ossl_hpke_ctx_free(void *);
static VALUE ossl_hpke_ctx_new_sender(VALUE, VALUE);
static VALUE ossl_hpke_ctx_new_receiver(VALUE, VALUE);
static VALUE ossl_hpke_keygen(VALUE, VALUE);
static VALUE ossl_hpke_encap(VALUE, VALUE, VALUE);
static VALUE ossl_hpke_decap(VALUE, VALUE, VALUE, VALUE);
static VALUE ossl_hpke_seal(VALUE, VALUE, VALUE);
static VALUE ossl_hpke_open(VALUE, VALUE, VALUE);
static VALUE ossl_hpke_export(VALUE, VALUE, VALUE);

void gr_hpke_suite(OSSL_HPKE_SUITE *out, VALUE kem, VALUE kdf, VALUE aead) {
  void *slot = NULL;
  ossl_hpke_suite_initialize((VALUE)&slot, kem, kdf, aead);
  *out = *(OSSL_HPKE_SUITE *)slot;
  ossl_hpke_suite_free(slot);
}

EVP_PKEY *gr_hpke_keygen(void *suite) {
  return (EVP_PKEY *)ossl_hpke_keygen(Qnil, (VALUE)&suite);
}

void gr_hpke_init(void **ctx, void *suite, int sender) {
  (sender ? ossl_hpke_ctx_new_sender : ossl_hpke_ctx_new_receiver)((VALUE)ctx, (VALUE)&suite);
}

void gr_hpke_free(void *ctx) {
  if (ctx) ossl_hpke_ctx_free(ctx);
}

VALUE gr_hpke_call(void **ctx, int op, VALUE a, VALUE b, EVP_PKEY *key) {
  switch (op) {
  case 0: return ossl_hpke_encap((VALUE)ctx, a, b);
  case 1: return ossl_hpke_decap((VALUE)ctx, a, (VALUE)key, b);
  case 2: return ossl_hpke_seal((VALUE)ctx, a, b);
  case 3: return ossl_hpke_open((VALUE)ctx, a, b);
  case 4: return ossl_hpke_export((VALUE)ctx, a, b);
  default: gr_ssl_fail(0);
  }
}
#endif
