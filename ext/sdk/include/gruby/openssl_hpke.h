#ifdef G_HAS_HPKE
#include <openssl/hpke.h>
void gr_hpke_suite(OSSL_HPKE_SUITE *, word, word, word);
EVP_PKEY *gr_hpke_keygen(void *);
void gr_hpke_init(void **, void *, int);
word gr_hpke_call(void **, int, word, word, EVP_PKEY *);

int gr_hpke_integer(word v) { return RB_INTEGER_TYPE_P((VALUE)v); }
word gr_hpke_names(word a, word b, word c) {
  VALUE names[] = {(VALUE)a, (VALUE)b, (VALUE)c};
  char text[3 * 64 + 3];
  size_t n = 0;
  for (int i = 0; i < 3; ++i) {
    VALUE part = names[i];
    Check_Type(part, T_STRING);
    size_t len = RSTRING_LEN(part);
    if (!len || len > 64 || memchr(RSTRING_PTR(part), ',', len) ||
        memchr(RSTRING_PTR(part), 0, len))
      gr_ssl_fail(0);
    if (i) text[n++] = ',';
    memcpy(text + n, RSTRING_PTR(part), len);
    n += len;
  }
  return gr_ssl_new(text, n);
}

// Always validate the suite again at the native boundary. Even an
// allocated or forged Ruby object cannot supply a provider pointer.
static VALUE g_hpke_setup(VALUE self, VALUE operation, VALUE fields) {
  int64_t op = g_integer(operation);
  Check_Type(fields, T_ARRAY);
  if (RARRAY_LEN(fields) != 3) gr_ssl_fail(0);
  gr_ssl_reset();
  ERR_clear_error();
  OSSL_HPKE_SUITE suite;
  for (int i = 0; i < 3; ++i) {
    VALUE field = rb_ary_entry(fields, i);
    if (RB_INTEGER_TYPE_P(field) && (g_integer(field) < 0 || g_integer(field) > UINT16_MAX))
      gr_ssl_fail(0);
  }
  gr_hpke_suite(&suite, (word)rb_ary_entry(fields, 0), (word)rb_ary_entry(fields, 1),
                (word)rb_ary_entry(fields, 2));
  if (op == 0)
    return rb_ary_new_from_args(3, INT2NUM(suite.kem_id), INT2NUM(suite.kdf_id),
                                INT2NUM(suite.aead_id));
  if (op == 1)
    return g_key_snapshot(g_crypto_state(), gr_hpke_keygen(&suite));
  if (op != 2 && op != 3) gr_ssl_fail(0);
  g_crypto_vm *vm = g_crypto_sessions();
  int i = 0;
  while (i < G_HPKE_LIMIT && vm->hpke[i]) ++i;
  if (i == G_HPKE_LIMIT || vm->hpke_sequence == INT_MAX)
    rb_raise(rb_eArgError, "HPKE context limit reached");
  gr_hpke_init(&vm->hpke[i], &suite, op == 2);
  vm->hpke_sender[i] = op == 2;
  vm->hpke_ids[i] = ++vm->hpke_sequence;
  return INT2NUM(vm->hpke_ids[i]);
}

static VALUE g_hpke(VALUE self, VALUE token, VALUE operation, VALUE args) {
  int64_t id = g_integer(token), op = g_integer(operation);
  g_crypto_vm *vm = g_crypto_sessions();
  int i = 0;
  while (i < G_HPKE_LIMIT && vm->hpke_ids[i] != id) ++i;
  if (id <= 0 || i == G_HPKE_LIMIT || !vm->hpke[i])
    rb_raise(rb_eArgError, "invalid HPKE context");
  if (op == 5) {
    gr_hpke_free(vm->hpke[i]);
    vm->hpke[i] = NULL;
    vm->hpke_ids[i] = 0;
    return Qnil;
  }
  Check_Type(args, T_ARRAY);
  if (op < 0 || op > 4 || RARRAY_LEN(args) != (op == 1 ? 3 : 2) ||
      (op != 4 && vm->hpke_sender[i] != (op == 0 || op == 2)))
    gr_ssl_fail(0);
  VALUE a = rb_ary_entry(args, 0), b = rb_ary_entry(args, 1);
  Check_Type(b, T_STRING);
  if (op == 4) {
    int64_t n = g_integer(a);
    if (n < 0 || n > 65535) gr_ssl_fail(0);
  } else {
    Check_Type(a, T_STRING);
  }
  // Reserve room for the output before advancing a context's sequence.
  size_t length = op == 4 ? (size_t)NUM2INT(a) : op >= 2 ? RSTRING_LEN(b) : 0;
  if (length + 256 + gruby_sdk_state.offset >= sizeof(gruby_sdk_state.strings))
    rb_raise(rb_eArgError, "HPKE output exceeds SDK limits");
  gr_ssl_reset();
  ERR_clear_error();
  g_crypto *state = &vm->scratch;
  if (op == 1) {
    VALUE der = rb_ary_entry(args, 2);
    Check_Type(der, T_STRING);
    const unsigned char *p = (const unsigned char *)RSTRING_PTR(der);
    state->key = d2i_AutoPrivateKey(NULL, &p, RSTRING_LEN(der));
    if (!state->key || p != (const unsigned char *)RSTRING_PTR(der) + RSTRING_LEN(der)) gr_ssl_fail(0);
  }
  VALUE result = (VALUE)gr_hpke_call(&vm->hpke[i], op, (word)a, (word)b, state->key);
  gr_ssl_reset();
  ERR_clear_error();
  return result;
}
#endif
