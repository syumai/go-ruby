// The guest owns DER snapshots. Each call reconstructs a temporary PKCS7
// in VM-local scratch and releases it on success, exception or VM teardown.
void gr_p7_read(word, int);
void gr_p7_sign(X509 *, EVP_PKEY *, word, word);
void gr_p7_encrypt(word, const EVP_CIPHER *, word);
word gr_p7_decrypt(PKCS7 *, EVP_PKEY *, X509 *, word);
word gr_p7_verify(PKCS7 *, X509_STORE *, word, word);
word gr_p7_smime(PKCS7 *, word, word);
word gr_p7_encode(PKCS7 *, int);
word gr_p7_detached(PKCS7 *);
void gr_p7_data(PKCS7 *, word);
void gr_p7_add_signer(PKCS7 *, PKCS7_SIGNER_INFO *);
void gr_p7_add_cert(PKCS7 *, X509 *);
STACK_OF(X509) *gr_p7_certs(PKCS7 *);
STACK_OF(X509_CRL) *gr_p7_crls(PKCS7 *);

void **gr_p7_slot(void) { return &g_crypto_state()->p7; }
void gr_p7_attribute(const char *name, word value) {
  VALUE v = value ? (VALUE)value : Qnil;
  if (!strcmp(name, "@data")) g_crypto_state()->p7_data = v;
  else if (!strcmp(name, "@error_string")) g_crypto_state()->p7_error = v;
  else gr_ssl_fail(0);
}

static VALUE g_p7_constants(VALUE mod) {
  VALUE values = rb_ary_new();
#define G_P7_FLAG(n) rb_ary_push(values, rb_ary_new_from_args(2, rb_str_new_cstr(#n), INT2NUM(PKCS7_##n)))
  G_P7_FLAG(TEXT);
  G_P7_FLAG(NOCERTS);
  G_P7_FLAG(NOSIGS);
  G_P7_FLAG(NOCHAIN);
  G_P7_FLAG(NOINTERN);
  G_P7_FLAG(NOVERIFY);
  G_P7_FLAG(DETACHED);
  G_P7_FLAG(BINARY);
  G_P7_FLAG(NOATTR);
  G_P7_FLAG(NOSMIMECAP);
#undef G_P7_FLAG
  return values;
}

static word g_p7_flags(VALUE flags) {
  // The SDK accepts the source gem's public flags, never streaming or
  // partial construction flags that would require retaining native objects.
  long n = NUM2LONG(flags);
  if (n & ~(PKCS7_TEXT | PKCS7_NOCERTS | PKCS7_NOSIGS | PKCS7_NOCHAIN |
            PKCS7_NOINTERN | PKCS7_NOVERIFY | PKCS7_DETACHED | PKCS7_BINARY |
            PKCS7_NOATTR | PKCS7_NOSMIMECAP)) gr_ssl_fail(0);
  return (word)flags;
}

static const EVP_CIPHER *g_p7_cipher(VALUE name) {
  const char *cipher = g_cert_text(name);
  if (strcasecmp(cipher, "AES-128-CBC") && strcasecmp(cipher, "AES-192-CBC") &&
      strcasecmp(cipher, "AES-256-CBC")) gr_ssl_fail(0);
  const EVP_CIPHER *result = EVP_get_cipherbyname(cipher);
  if (!result) gr_ssl_fail(0);
  return result;
}

static EVP_PKEY *g_p7_key(g_crypto *s, VALUE key) {
  const unsigned char *p = g_cert_bytes(key), *start = p;
  s->key = d2i_AutoPrivateKey(NULL, &p, RSTRING_LEN(key));
  if (!s->key || p != start + RSTRING_LEN(key)) gr_ssl_fail(0);
  return s->key;
}

static X509 *g_p7_cert(VALUE der) {
  Check_Type(der, T_STRING);
  return g_cert_build(der, 0);
}

static VALUE g_p7_identity(PKCS7_ISSUER_AND_SERIAL *id) {
  if (!id || !id->issuer || !id->serial) gr_ssl_fail(0);
  return rb_ary_new_from_args(2, (VALUE)gr_name_get(id->issuer, 0, 0, NULL),
    (VALUE)g_asn1_convert("asn1integer_to_num_i", (word)id->serial));
}

static VALUE g_p7_signers(PKCS7 *p7) {
  STACK_OF(PKCS7_SIGNER_INFO) *list = PKCS7_get_signer_info(p7);
  VALUE rows = rb_ary_new();
  if (sk_PKCS7_SIGNER_INFO_num(list) > 64) gr_ssl_fail(0);
  for (int i = 0; i < sk_PKCS7_SIGNER_INFO_num(list); ++i) {
    PKCS7_SIGNER_INFO *si = sk_PKCS7_SIGNER_INFO_value(list, i);
    int n = i2d_PKCS7_SIGNER_INFO(si, NULL);
    if (n <= 0) gr_ssl_fail(0);
    VALUE der = (VALUE)gr_ssl_new(NULL, n);
    unsigned char *p = (unsigned char *)RSTRING_PTR(der);
    if (i2d_PKCS7_SIGNER_INFO(si, &p) != n) gr_ssl_fail(0);
    VALUE row = g_p7_identity(si->issuer_and_serial);
    ASN1_TYPE *attr = PKCS7_get_signed_attribute(si, NID_pkcs9_signingTime);
    VALUE time = Qnil;
    if (attr && attr->type == V_ASN1_UTCTIME)
      time = (VALUE)g_asn1_convert("asn1time_to_time_i", (word)attr->value.utctime);
    rb_ary_push(row, time);
    rb_ary_push(row, der);
    rb_ary_push(rows, row);
  }
  return rows;
}

static VALUE g_p7_recipients(PKCS7 *p7) {
  STACK_OF(PKCS7_RECIP_INFO) *list = NULL;
  if (PKCS7_type_is_enveloped(p7)) list = p7->d.enveloped->recipientinfo;
  if (PKCS7_type_is_signedAndEnveloped(p7)) list = p7->d.signed_and_enveloped->recipientinfo;
  VALUE rows = rb_ary_new();
  if (sk_PKCS7_RECIP_INFO_num(list) > 64) gr_ssl_fail(0);
  for (int i = 0; i < sk_PKCS7_RECIP_INFO_num(list); ++i) {
    PKCS7_RECIP_INFO *ri = sk_PKCS7_RECIP_INFO_value(list, i);
    VALUE row = g_p7_identity(ri->issuer_and_serial);
    if (!ri->enc_key) gr_ssl_fail(0);
    rb_ary_push(row, (VALUE)gr_ssl_asn1_string(ri->enc_key));
    rb_ary_push(rows, row);
  }
  return rows;
}

static const struct { const char *name; int nid; } g_p7_types[] = {
  {"signed", NID_pkcs7_signed}, {"data", NID_pkcs7_data},
  {"enveloped", NID_pkcs7_enveloped}, {"encrypted", NID_pkcs7_encrypted},
  {"signedAndEnveloped", NID_pkcs7_signedAndEnveloped}, {"digest", NID_pkcs7_digest},
  {NULL, 0}
};

static PKCS7 *g_p7_new(g_crypto *s, VALUE name) {
  const char *type = g_cert_text(name);
  int i = 0;
  while (g_p7_types[i].name && strcmp(type, g_p7_types[i].name)) ++i;
  if (!g_p7_types[i].name) gr_ssl_fail(0);
  PKCS7 *p7 = s->p7 = PKCS7_new();
  if (!p7 || !PKCS7_set_type(p7, g_p7_types[i].nid)) gr_ssl_fail(0);
  return p7;
}

// A signer created from a certificate still needs its private key until
// add_data finalizes the message. A decoded signer already has a signature.
static void g_p7_build(g_crypto *s, VALUE args) {
  g_message_list(args, 4);
  PKCS7 *p7 = g_p7_new(s, rb_ary_entry(args, 0));
  VALUE data = rb_ary_entry(args, 1), signers = rb_ary_entry(args, 2), certs = rb_ary_entry(args, 3);
  Check_Type(data, T_STRING);
  Check_Type(signers, T_ARRAY);
  Check_Type(certs, T_ARRAY);
  if (RARRAY_LEN(signers) > 64 || RARRAY_LEN(certs) > 64 ||
      (!PKCS7_type_is_signed(p7) && !PKCS7_type_is_data(p7))) gr_ssl_fail(0);
  for (int i = 0; i < RARRAY_LEN(signers); ++i) {
    VALUE row = rb_ary_entry(signers, i);
    g_message_list(row, 3);
    const EVP_MD *md = EVP_get_digestbyname(g_cert_text(rb_ary_entry(row, 2)));
    if (!md || !PKCS7_type_is_signed(p7)) gr_ssl_fail(0);
    X509 *cert = g_p7_cert(rb_ary_entry(row, 0));
    EVP_PKEY *key = g_p7_key(s, rb_ary_entry(row, 1));
    if (!PKCS7_add_signature(p7, cert, key, md)) gr_ssl_fail(0);
    X509_free(cert);
    EVP_PKEY_free(key);
    s->certs[0] = NULL;
    s->key = NULL;
  }
  for (int i = 0; i < RARRAY_LEN(certs); ++i) {
    X509 *cert = g_p7_cert(rb_ary_entry(certs, i));
    gr_p7_add_cert(p7, cert);
    X509_free(cert);
    s->certs[0] = NULL;
  }
  gr_p7_data(p7, (word)data);
}

static VALUE g_p7_dispatch(g_crypto *s, const char *op, VALUE input, VALUE args) {
  if (!strcmp(op, "sign")) {
    g_message_list(args, 4);
    Check_Type(input, T_STRING);
    X509 *cert = g_p7_cert(rb_ary_entry(args, 0));
    EVP_PKEY *key = g_p7_key(s, rb_ary_entry(args, 1));
    g_message_chain(s, rb_ary_entry(args, 2), 0);
    gr_p7_sign(cert, key, (word)input, g_p7_flags(rb_ary_entry(args, 3)));
    return (VALUE)gr_p7_encode(s->p7, 0);
  }
  if (!strcmp(op, "encrypt")) {
    g_message_list(args, 3);
    Check_Type(input, T_STRING);
    g_message_chain(s, rb_ary_entry(args, 0), 0);
    const EVP_CIPHER *cipher = g_p7_cipher(rb_ary_entry(args, 1));
    gr_p7_encrypt((word)input, cipher, g_p7_flags(rb_ary_entry(args, 2)));
    return (VALUE)gr_p7_encode(s->p7, 0);
  }
  if (!strcmp(op, "build")) {
    g_p7_build(s, args);
    return (VALUE)gr_p7_encode(s->p7, 0);
  }
  if (!strcmp(op, "new_type") || !strcmp(op, "empty_text")) {
    PKCS7 *p7 = g_p7_new(s, input);
    return !strcmp(op, "empty_text") ? (VALUE)gr_p7_encode(p7, 2) : Qtrue;
  }
  Check_Type(input, T_STRING);
  int smime = !strcmp(op, "read_smime");
  gr_p7_read((word)input, smime);
  PKCS7 *p7 = s->p7;
  if (!p7 || !p7->d.ptr) gr_ssl_fail(0);
  if (smime) return rb_ary_new_from_args(2, (VALUE)gr_p7_encode(p7, 0), s->p7_data);
  if (!strcmp(op, "der")) return (VALUE)gr_p7_encode(p7, 0);
  if (!strcmp(op, "pem")) return (VALUE)gr_p7_encode(p7, 1);
  if (!strcmp(op, "text")) return (VALUE)gr_p7_encode(p7, 2);
  if (!strcmp(op, "type")) {
    int nid = OBJ_obj2nid(p7->type);
    for (int i = 0; g_p7_types[i].name; ++i)
      if (g_p7_types[i].nid == nid) return rb_str_new_cstr(g_p7_types[i].name);
    return Qnil;
  }
  if (!strcmp(op, "detached")) return (VALUE)gr_p7_detached(p7);
  if (!strcmp(op, "signers")) return g_p7_signers(p7);
  if (!strcmp(op, "recipients")) return g_p7_recipients(p7);
  if (!strcmp(op, "certificates")) {
    STACK_OF(X509) *list = gr_p7_certs(p7);
    if (!list) return Qnil;
    if (sk_X509_num(list) > 64) gr_ssl_fail(0);
    VALUE certs = rb_ary_new();
    for (int i = 0; i < sk_X509_num(list); ++i)
      rb_ary_push(certs, (VALUE)gr_cert_op(sk_X509_value(list, i), 0, NULL, 0));
    return certs;
  }
  if (!strcmp(op, "crls")) {
    STACK_OF(X509_CRL) *list = gr_p7_crls(p7);
    if (!list) return Qnil;
    if (sk_X509_CRL_num(list) > 64) gr_ssl_fail(0);
    VALUE crls = rb_ary_new();
    for (int i = 0; i < sk_X509_CRL_num(list); ++i)
      rb_ary_push(crls, (VALUE)gr_crl_op(sk_X509_CRL_value(list, i), 3, NULL, 0));
    return crls;
  }
  if (!strcmp(op, "add_certificate")) {
    gr_p7_add_cert(p7, g_p7_cert(args));
    return (VALUE)gr_p7_encode(p7, 0);
  }
  if (!strcmp(op, "add_signer")) {
    const unsigned char *p = g_cert_bytes(args);
    s->signer = d2i_PKCS7_SIGNER_INFO(NULL, &p, RSTRING_LEN(args));
    if (!s->signer || !PKCS7_type_is_signed(p7)) gr_ssl_fail(0);
    gr_p7_add_signer(p7, s->signer);
    return (VALUE)gr_p7_encode(p7, 0);
  }
  if (!strcmp(op, "decrypt")) {
    g_message_list(args, 3);
    VALUE der = rb_ary_entry(args, 1);
    X509 *cert = NIL_P(der) ? NULL : g_p7_cert(der);
    EVP_PKEY *key = g_p7_key(s, rb_ary_entry(args, 0));
    return (VALUE)gr_p7_decrypt(p7, key, cert, g_p7_flags(rb_ary_entry(args, 2)));
  }
  if (!strcmp(op, "write_smime") || !strcmp(op, "verify")) {
    g_message_list(args, 2);
    VALUE data = rb_ary_entry(args, 0), options = rb_ary_entry(args, 1);
    if (!NIL_P(data)) Check_Type(data, T_STRING);
    word bytes = NIL_P(data) ? 0 : (word)data;
    if (!strcmp(op, "write_smime")) return (VALUE)gr_p7_smime(p7, bytes, g_p7_flags(options));
    g_store_callbacks cb = {0};
    g_message_prepare(s, options, &cb);
    VALUE ok = (VALUE)gr_p7_verify(p7, s->store, bytes, g_p7_flags(rb_ary_entry(options, 4)));
    return g_message_result(&cb, rb_ary_new_from_args(3, ok, s->p7_data, s->p7_error));
  }
  gr_ssl_fail(0);
}

static VALUE g_p7_call(VALUE mod, VALUE action, VALUE input, VALUE args) {
  gr_ssl_reset();
  ERR_clear_error();
  g_crypto *s = g_crypto_state();
  s->p7_data = s->p7_error = Qnil;
  VALUE result = g_p7_dispatch(s, g_cert_text(action), input, args);
  gr_ssl_reset();
  ERR_clear_error();
  return result;
}
