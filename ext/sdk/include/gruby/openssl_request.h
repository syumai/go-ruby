extern word gr_attribute_der(X509_ATTRIBUTE *);
extern void gr_req_fields(X509_REQ *, word, X509_NAME *, EVP_PKEY *);
extern void gr_req_add(X509_REQ *, X509_ATTRIBUTE *);
extern word gr_req_op(X509_REQ *, int, EVP_PKEY *, word);

static X509_ATTRIBUTE *g_attribute_read(VALUE input) {
  const unsigned char *p = g_cert_bytes(input);
  X509_ATTRIBUTE *attr = d2i_X509_ATTRIBUTE(NULL, &p, RSTRING_LEN(input));
  if (!attr)
    gr_ssl_fail(0);
  return g_crypto_state()->attribute = attr;
}
static VALUE g_attribute_der(VALUE owner, VALUE bytes) {
  gr_ssl_reset();
  ERR_clear_error();
  VALUE der = (VALUE)gr_attribute_der(g_attribute_read(bytes));
  gr_ssl_reset();
  return der;
}
static VALUE g_request(VALUE owner, VALUE input, VALUE operation, VALUE der, VALUE digest) {
  gr_ssl_reset();
  ERR_clear_error();
  int op = NUM2INT(operation);
  if (op < 0 || op > 3)
    gr_ssl_fail(0);
  if (!NIL_P(digest)) {
    Check_Type(digest, T_STRING);
  }
  g_crypto *state = g_crypto_state();
  X509_REQ *req;
  if (op == 1 || op == 3) {
    Check_Type(input, T_ARRAY);
    if (RARRAY_LEN(input) != 5)
      gr_ssl_fail(0);
    if (op == 3) {
      VALUE original = rb_ary_entry(input, 4);
      const unsigned char *p = g_cert_bytes(original);
      req = d2i_X509_REQ(NULL, &p, RSTRING_LEN(original));
      if (!req)
        gr_ssl_fail(0);
      state->request = req;
      for (int i = X509_REQ_get_attr_count(req); i > 0; i--)
        X509_ATTRIBUTE_free(X509_REQ_delete_attr(req, i - 1));
    } else {
      req = state->request = X509_REQ_new();
      if (!req)
        gr_ssl_fail(0);
      VALUE public_der = rb_ary_entry(input, 2);
      const unsigned char *p = g_cert_bytes(public_der);
      EVP_PKEY *pub = state->key = d2i_PUBKEY(NULL, &p, RSTRING_LEN(public_der));
      if (!pub)
        gr_ssl_fail(0);
      gr_req_fields(req, (word)rb_ary_entry(input, 0), g_name_decode(rb_ary_entry(input, 1), 0), pub);
      EVP_PKEY_free(pub);
      state->key = NULL;
    }
    VALUE attrs = rb_ary_entry(input, 3);
    Check_Type(attrs, T_ARRAY);
    for (long i = 0; i < RARRAY_LEN(attrs); i++) {
      gr_req_add(req, g_attribute_read(rb_ary_entry(attrs, i)));
      X509_ATTRIBUTE_free(state->attribute);
      state->attribute = NULL;
    }
    if (op == 3 && i2d_re_X509_REQ_tbs(req, NULL) <= 0)
      gr_ssl_fail(0);
  } else {
    const unsigned char *p = g_cert_bytes(input);
    req = state->request = d2i_X509_REQ(NULL, &p, RSTRING_LEN(input));
    if (!req)
      gr_ssl_fail(0);
  }
  if (op == 1 || op == 2) {
    const unsigned char *p = g_cert_bytes(der);
    state->key = op == 2 ? d2i_PUBKEY(NULL, &p, RSTRING_LEN(der))
                         : d2i_AutoPrivateKey(NULL, &p, RSTRING_LEN(der));
    if (!state->key)
      gr_ssl_fail(0);
  }
  VALUE result = (VALUE)gr_req_op(req, op, state->key, (word)digest);
  if (op == 0) {
    VALUE attrs = rb_ary_new();
    for (int i = 0; i < X509_REQ_get_attr_count(req); i++)
      rb_ary_push(attrs, (VALUE)gr_attribute_der(X509_REQ_get_attr(req, i)));
    const char *algorithm = OBJ_nid2ln(X509_REQ_get_signature_nid(req));
    result = rb_ary_new_from_args(6, result, LONG2NUM(X509_REQ_get_version(req)),
        (VALUE)gr_name_get(X509_REQ_get_subject_name(req), 0, 0, NULL),
        g_public_der(X509_REQ_get_X509_PUBKEY(req)), attrs,
        algorithm ? rb_str_new_cstr(algorithm) : Qnil);
  }
  gr_ssl_reset();
  ERR_clear_error();
  return result;
}
