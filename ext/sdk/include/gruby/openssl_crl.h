extern word gr_revoked_der(const X509_REVOKED *);
extern void gr_revoked_add(X509_REVOKED *, X509_EXTENSION *);
extern void gr_crl_set(X509_CRL *, word, X509_NAME *);
extern void gr_crl_add(X509_CRL *, X509_EXTENSION *);
extern word gr_crl_lookup(X509_CRL *, ASN1_INTEGER *);
extern word gr_crl_op(X509_CRL *, int, EVP_PKEY *, word);

static X509_CRL *g_crl_read(VALUE der) {
  const unsigned char *start = g_cert_bytes(der), *p = start;
  X509_CRL *crl = d2i_X509_CRL(NULL, &p, RSTRING_LEN(der));
  g_crypto_state()->crl = crl;
  if (!crl || p != start + RSTRING_LEN(der)) gr_ssl_fail(0);
  return crl;
}

static X509_REVOKED *g_revoked_read(VALUE der) {
  const unsigned char *start = g_cert_bytes(der), *p = start;
  X509_REVOKED *rev = d2i_X509_REVOKED(NULL, &p, RSTRING_LEN(der));
  g_crypto_state()->revoked = rev;
  if (!rev || p != start + RSTRING_LEN(der)) gr_ssl_fail(0);
  return rev;
}

static ASN1_INTEGER *g_crl_serial(VALUE der) {
  const unsigned char *start = g_cert_bytes(der), *p = start;
  ASN1_INTEGER *serial = d2i_ASN1_INTEGER(NULL, &p, RSTRING_LEN(der));
  if (!serial || p != start + RSTRING_LEN(der)) {
    ASN1_INTEGER_free(serial);
    gr_ssl_fail(0);
  }
  return serial;
}

static void g_crl_extensions(X509_CRL *crl, X509_REVOKED *rev, VALUE list) {
  Check_Type(list, T_ARRAY);
  g_crypto *s = g_crypto_state();
  for (long i = 0; i < RARRAY_LEN(list); i++) {
    X509_EXTENSION *ext = g_cert_ext_read(rb_ary_entry(list, i));
    if (rev) gr_revoked_add(rev, ext);
    else gr_crl_add(crl, ext);
    X509_EXTENSION_free(ext);
    s->extension = NULL;
  }
}

static VALUE g_revoked_call(VALUE mod, VALUE input) {
  gr_ssl_reset();
  ERR_clear_error();
  g_crypto *s = g_crypto_state();
  VALUE result;
  if (TYPE(input) == T_STRING) {
    X509_REVOKED *rev = g_revoked_read(input);
    VALUE list = rb_ary_new();
    for (int i = 0; i < X509_REVOKED_get_ext_count(rev); i++)
      rb_ary_push(list, (VALUE)gr_cert_ext_der(X509_REVOKED_get_ext(rev, i)));
    result = rb_ary_new_from_args(3,
        (VALUE)g_asn1_convert("asn1integer_to_num_i", (word)X509_REVOKED_get0_serialNumber(rev)),
        (VALUE)g_asn1_convert("asn1time_to_time_i", (word)X509_REVOKED_get0_revocationDate(rev)), list);
  } else {
    Check_Type(input, T_ARRAY);
    X509_REVOKED *rev = s->revoked = X509_REVOKED_new();
    if (!rev) gr_ssl_fail(0);
    ASN1_INTEGER *serial = g_crl_serial(rb_ary_entry(input, 0));
    int ok = X509_REVOKED_set_serialNumber(rev, serial);
    ASN1_INTEGER_free(serial);
    if (!ok) gr_ssl_fail(0);
    ASN1_TIME *date = ASN1_TIME_set(NULL, NUM2LONG(rb_ary_entry(input, 1)));
    ok = date && X509_REVOKED_set_revocationDate(rev, date);
    ASN1_TIME_free(date);
    if (!ok) gr_ssl_fail(0);
    g_crl_extensions(NULL, rev, rb_ary_entry(input, 2));
    result = (VALUE)gr_revoked_der(rev);
  }
  gr_ssl_reset();
  return result;
}

static X509_CRL *g_crl_build(VALUE fields) {
  Check_Type(fields, T_ARRAY);
  g_crypto *s = g_crypto_state();
  VALUE base = rb_ary_entry(fields, 6);
  // When editing a signed CRL, retain its signature but rebuild the signed bytes.
  X509_CRL *crl = s->crl = NIL_P(base) ? X509_CRL_new() : g_crl_read(base);
  if (!crl) gr_ssl_fail(0);
  STACK_OF(X509_REVOKED) *stack = X509_CRL_get_REVOKED(crl);
  while (sk_X509_REVOKED_num(stack) > 0) X509_REVOKED_free(sk_X509_REVOKED_pop(stack));
  while (X509_CRL_get_ext_count(crl) > 0) X509_EXTENSION_free(X509_CRL_delete_ext(crl, 0));
  gr_crl_set(crl, (word)rb_ary_entry(fields, 0), g_name_decode(rb_ary_entry(fields, 1), 0));
  X509_NAME_free(s->names[0]);
  s->names[0] = NULL;
  for (int i = 0; i < 2; i++) {
    VALUE time = rb_ary_entry(fields, 2 + i);
    if (NIL_P(time)) continue;
    ASN1_TIME *date = ASN1_TIME_set(NULL, NUM2LONG(time));
    int ok = date && (i ? X509_CRL_set1_nextUpdate(crl, date) : X509_CRL_set1_lastUpdate(crl, date));
    ASN1_TIME_free(date);
    if (!ok) gr_ssl_fail(0);
  }
  VALUE list = rb_ary_entry(fields, 4);
  Check_Type(list, T_ARRAY);
  for (long i = 0; i < RARRAY_LEN(list); i++) {
    if (!X509_CRL_add0_revoked(crl, g_revoked_read(rb_ary_entry(list, i)))) gr_ssl_fail(0);
    s->revoked = NULL; // add0 transferred ownership to crl
  }
  if (RARRAY_LEN(list) && !X509_CRL_sort(crl)) gr_ssl_fail(0);
  g_crl_extensions(crl, NULL, rb_ary_entry(fields, 5));
  if (!NIL_P(base) && i2d_re_X509_CRL_tbs(crl, NULL) <= 0) gr_ssl_fail(0);
  return crl;
}

static VALUE g_crl_call(VALUE mod, VALUE input, VALUE operation, VALUE der, VALUE digest) {
  gr_ssl_reset();
  ERR_clear_error();
  int op = NUM2INT(operation);
  if (!NIL_P(digest)) Check_Type(digest, T_STRING);
  X509_CRL *crl = (op == 1 || op == 3) ? g_crl_build(input) : g_crl_read(input);
  VALUE result;
  if (op == 0) {
    STACK_OF(X509_REVOKED) *stack = X509_CRL_get_REVOKED(crl);
    int count = stack ? sk_X509_REVOKED_num(stack) : 0;
    VALUE revoked = rb_ary_new2(count), extensions = rb_ary_new();
    for (int i = 0; i < count; i++)
      rb_ary_push(revoked, (VALUE)gr_revoked_der(sk_X509_REVOKED_value(stack, i)));
    for (int i = 0; i < X509_CRL_get_ext_count(crl); i++)
      rb_ary_push(extensions, (VALUE)gr_cert_ext_der(X509_CRL_get_ext(crl, i)));
    const ASN1_TIME *next = X509_CRL_get0_nextUpdate(crl);
    const char *algorithm = OBJ_nid2ln(X509_CRL_get_signature_nid(crl));
    result = rb_ary_new_from_args(7, LONG2NUM(X509_CRL_get_version(crl)),
        (VALUE)gr_name_get(X509_CRL_get_issuer(crl), 0, 0, NULL),
        (VALUE)g_asn1_convert("asn1time_to_time_i", (word)X509_CRL_get0_lastUpdate(crl)),
        next ? (VALUE)g_asn1_convert("asn1time_to_time_i", (word)next) : Qnil,
        revoked, extensions, algorithm ? rb_str_new_cstr(algorithm) : Qnil);
  } else if (op == 5) {
    result = (VALUE)gr_crl_lookup(crl, g_crl_serial(der));
  } else {
    EVP_PKEY *key = NULL;
    if (op == 1 || op == 2) {
      const unsigned char *p = g_cert_bytes(der);
      key = op == 2 ? d2i_PUBKEY(NULL, &p, RSTRING_LEN(der))
                    : d2i_AutoPrivateKey(NULL, &p, RSTRING_LEN(der));
      if (!key) gr_ssl_fail(0);
      g_crypto_state()->key = key;
    }
    result = (VALUE)gr_crl_op(crl, op, key, (word)digest);
  }
  gr_ssl_reset();
  return result;
}
