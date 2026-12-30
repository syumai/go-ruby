extern word gr_p12_op(int, word *);
PKCS12 **gr_p12_slot(void) { return &g_crypto_state()->p12; }
void gr_p12_key(EVP_PKEY *key) { g_crypto_state()->key = key; }
int gr_p12_cert(X509 *cert) {
  if (!X509_up_ref(cert)) return 0;
  g_crypto_state()->certs[0] = cert;
  return 1;
}
int gr_p12_chain(STACK_OF(X509) *chain) {
  return (g_crypto_state()->untrusted = X509_chain_up_ref(chain)) != NULL;
}
STACK_OF(X509) *gr_p12_take_chain(void) {
  g_crypto *s = g_crypto_state();
  STACK_OF(X509) *chain = s->untrusted;
  s->untrusted = NULL;
  return chain;
}

// Upstream StringValueCStr accesses the string as a C string. Guest
// strings may be borrowed slices, so copy and reject embedded NUL bytes.
static word g_p12_string(VALUE v) {
  if (NIL_P(v)) return 0;
  Check_Type(v, T_STRING);
  VALUE copy = rb_str_new(RSTRING_PTR(v), RSTRING_LEN(v));
  StringValueCStr(copy);
  return (word)copy;
}

static VALUE g_p12_call(VALUE mod, VALUE operation, VALUE source, VALUE input) {
  gr_ssl_reset();
  ERR_clear_error();
  g_crypto *s = g_crypto_state();
  Check_Type(input, T_ARRAY);
  int op = NUM2INT(operation);
  word args[10] = {0};
  VALUE result;
  if (op == 0) {
    Check_Type(source, T_STRING);
    args[0] = (word)source;
    args[1] = g_p12_string(rb_ary_entry(input, 0));
    gr_p12_op(op, args);
    VALUE chain = rb_ary_new();
    for (int i = 0; i < sk_X509_num(s->untrusted); i++)
      rb_ary_push(chain, (VALUE)gr_cert_op(sk_X509_value(s->untrusted, i), 0, NULL, 0));
    result = rb_ary_new_from_args(3,
        s->key ? (VALUE)gr_pkey_export(s->key, 1, NULL, NULL) : Qnil,
        s->certs[0] ? (VALUE)gr_cert_op(s->certs[0], 0, NULL, 0) : Qnil, chain);
  } else if (op == 1) {
    VALUE key = rb_ary_entry(input, 2);
    const unsigned char *p = g_cert_bytes(key);
    s->key = d2i_AutoPrivateKey(NULL, &p, RSTRING_LEN(key));
    if (!s->key) gr_ssl_fail(0);
    VALUE leaf = rb_ary_entry(input, 3);
    Check_Type(leaf, T_STRING);
    args[2] = (word)s->key;
    args[3] = (word)g_cert_build(leaf, 0);
    VALUE list = rb_ary_entry(input, 4);
    if (!NIL_P(list)) {
      Check_Type(list, T_ARRAY);
      if (RARRAY_LEN(list) > 64 || !(s->untrusted = sk_X509_new_null())) gr_ssl_fail(0);
      for (long i = 0; i < RARRAY_LEN(list); ++i) {
        VALUE der = rb_ary_entry(list, i);
        Check_Type(der, T_STRING);
        if (!sk_X509_push(s->untrusted, g_cert_build(der, 1))) gr_ssl_fail(0);
        s->certs[1] = NULL;
      }
      args[4] = (word)list;
    }
    for (int i = 0; i < 2; i++) {
      args[i] = g_p12_string(rb_ary_entry(input, i));
      args[5 + i] = g_p12_string(rb_ary_entry(input, 5 + i));
    }
    for (int i = 7; i < 10; i++) args[i] = (word)rb_ary_entry(input, i);
    result = (VALUE)gr_p12_op(op, args);
  } else if (op == 2) {
    const unsigned char *p = g_cert_bytes(source);
    s->p12 = d2i_PKCS12(NULL, &p, RSTRING_LEN(source));
    if (!s->p12) gr_ssl_fail(0);
    VALUE pass = rb_ary_entry(input, 0), salt = rb_ary_entry(input, 1);
    Check_Type(pass, T_STRING);
    if (!NIL_P(salt)) Check_Type(salt, T_STRING);
    args[0] = (word)pass;
    args[1] = (word)salt;
    args[2] = (word)rb_ary_entry(input, 2);
    args[3] = g_p12_string(rb_ary_entry(input, 3));
    result = (VALUE)gr_p12_op(op, args);
  } else {
    gr_ssl_fail(0);
  }
  gr_ssl_reset();
  return result;
}
