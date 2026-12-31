extern void gr_cert_identity(X509 *, word, X509_NAME *, X509_NAME *);
extern void gr_cert_add(X509 *, X509_EXTENSION *);
extern word gr_cert_op(X509 *, int, EVP_PKEY *, word);
extern word gr_cert_ext_der(X509_EXTENSION *);
extern void gr_ext_set(X509_EXTENSION *, int, word);
extern void gr_cert_ext_fields(X509_EXTENSION *, word *);

static const unsigned char *g_cert_bytes(VALUE v) {
  Check_Type(v, T_STRING);
  return (const unsigned char *)RSTRING_PTR(v);
}
static const char *g_cert_text(VALUE v) {
  Check_Type(v, T_STRING);
  VALUE copy = rb_str_new(RSTRING_PTR(v), RSTRING_LEN(v));
  return StringValueCStr(copy);
}
static X509_EXTENSION *g_cert_ext_read(VALUE der) {
  const unsigned char *p = g_cert_bytes(der);
  X509_EXTENSION *ext = d2i_X509_EXTENSION(NULL, &p, RSTRING_LEN(der));
  if (!ext)
    gr_ssl_fail(0);
  g_crypto_state()->extension = ext;
  return ext;
}

static X509 *g_cert_decode(VALUE input, int index) {
  const unsigned char *p = g_cert_bytes(input);
  return g_crypto_state()->certs[index] = d2i_X509(NULL, &p, RSTRING_LEN(input));
}

// A signed certificate travels as DER. Before signing there is no valid
// X.509 encoding, so build a fresh X509 from the guest's individual fields.
static X509 *g_cert_build(VALUE input, int index) {
  g_crypto *state = g_crypto_state();
  if (TYPE(input) == T_STRING) {
    X509 *cert = g_cert_decode(input, index);
    if (!cert)
      gr_ssl_fail(0);
    return cert;
  }
  Check_Type(input, T_ARRAY);
  if (RARRAY_LEN(input) != 8)
    gr_ssl_fail(0);
  X509 *cert = state->certs[index] = X509_new();
  if (!cert)
    gr_ssl_fail(0);
  VALUE serial = rb_ary_entry(input, 1);
  const unsigned char *p = g_cert_bytes(serial);
  ASN1_INTEGER *number = d2i_ASN1_INTEGER(NULL, &p, RSTRING_LEN(serial));
  int ok = number && X509_set_serialNumber(cert, number);
  ASN1_INTEGER_free(number);
  if (!ok)
    gr_ssl_fail(0);
  X509_NAME *subject = g_name_decode(rb_ary_entry(input, 2), 0);
  X509_NAME *issuer = g_name_decode(rb_ary_entry(input, 3), 1);
  gr_cert_identity(cert, (word)rb_ary_entry(input, 0), subject, issuer);
  X509_NAME_free(subject);
  X509_NAME_free(issuer);
  state->names[0] = state->names[1] = NULL;
  VALUE pub = rb_ary_entry(input, 4);
  if (!NIL_P(pub)) {
    p = g_cert_bytes(pub);
    EVP_PKEY *key = d2i_PUBKEY(NULL, &p, RSTRING_LEN(pub));
    ok = key && X509_set_pubkey(cert, key);
    EVP_PKEY_free(key);
    if (!ok)
      gr_ssl_fail(0);
  }
  for (int i = 5; i <= 6; i++) {
    VALUE value = rb_ary_entry(input, i);
    if (!NIL_P(value) && !ASN1_TIME_set(i == 5 ? X509_getm_notBefore(cert) :
        X509_getm_notAfter(cert), (time_t)NUM2LONG(value)))
      gr_ssl_fail(0);
  }
  VALUE extensions = rb_ary_entry(input, 7);
  Check_Type(extensions, T_ARRAY);
  for (long i = 0; i < RARRAY_LEN(extensions); i++) {
    gr_cert_add(cert, g_cert_ext_read(rb_ary_entry(extensions, i)));
    X509_EXTENSION_free(state->extension);
    state->extension = NULL;
  }
  return cert;
}

static VALUE g_public_der(X509_PUBKEY *pub) {
  if (!pub)
    gr_ssl_fail(0);
  int len = i2d_X509_PUBKEY(pub, NULL);
  if (len <= 0)
    gr_ssl_fail(0);
  VALUE key = (VALUE)gr_ssl_new(NULL, len);
  unsigned char *p = (unsigned char *)RSTRING_PTR(key);
  if (i2d_X509_PUBKEY(pub, &p) != len)
    gr_ssl_fail(0);
  return key;
}
#include <gruby/openssl_request.h>
#include <gruby/openssl_crl.h>

static VALUE g_cert_snapshot(X509 *cert) {
  VALUE extensions = rb_ary_new();
  for (int i = 0; i < X509_get_ext_count(cert); i++)
    rb_ary_push(extensions, (VALUE)gr_cert_ext_der(X509_get_ext(cert, i)));
  X509_PUBKEY *pub = X509_get_X509_PUBKEY(cert);
  VALUE key = g_public_der(pub);
  const char *algorithm = OBJ_nid2ln(X509_get_signature_nid(cert));
  return rb_ary_new_from_args(10, (VALUE)gr_cert_op(cert, 0, NULL, 0),
      LONG2NUM(X509_get_version(cert)),
      (VALUE)g_asn1_convert("asn1integer_to_num_i", (word)X509_get_serialNumber(cert)),
      (VALUE)gr_name_get(X509_get_subject_name(cert), 0, 0, NULL),
      (VALUE)gr_name_get(X509_get_issuer_name(cert), 0, 0, NULL), key,
      (VALUE)g_asn1_convert("asn1time_to_time_i", (word)X509_get0_notBefore(cert)),
      (VALUE)g_asn1_convert("asn1time_to_time_i", (word)X509_get0_notAfter(cert)),
      extensions, algorithm ? rb_str_new_cstr(algorithm) : Qnil);
}
static VALUE g_x509_errors(void) {
  VALUE errors = rb_ary_new();
  const char *data;
  int flags;
  unsigned long code;
  while ((code = ERR_get_error_all(NULL, NULL, NULL, &data, &flags)) != 0) {
    char message[1024];
    ERR_error_string_n(code, message, sizeof(message));
    size_t n = strlen(message);
    if ((flags & ERR_TXT_STRING) && data)
      snprintf(message + n, sizeof(message) - n, " (%s)", data);
    rb_ary_push(errors, rb_str_new_cstr(message));
  }
  gr_ssl_reset();
  return rb_ary_new_from_args(2, Qnil, errors);
}
static VALUE g_cert_call(VALUE mod, VALUE input, VALUE operation, VALUE der, VALUE digest) {
  gr_ssl_reset();
  ERR_clear_error();
  int op = NUM2INT(operation);
  if (op != 1)
    Check_Type(input, T_STRING);
  if (!NIL_P(digest)) {
    Check_Type(digest, T_STRING);
  }
  X509 *cert = op == 0 ? g_cert_decode(input, 0) : g_cert_build(input, 0);
  if (!cert)
    return g_x509_errors();
  VALUE result;
  if (op == 0) {
    result = g_cert_snapshot(cert);
  } else {
    EVP_PKEY *key = NULL;
    if (op >= 1 && op <= 3) {
      const unsigned char *p = g_cert_bytes(der);
      key = op == 2 ? d2i_PUBKEY(NULL, &p, RSTRING_LEN(der))
                    : d2i_AutoPrivateKey(NULL, &p, RSTRING_LEN(der));
      if (!key)
        gr_ssl_fail(0);
      g_crypto_state()->key = key;
    }
    result = (VALUE)gr_cert_op(cert, op, key, (word)digest);
  }
  gr_ssl_reset();
  ERR_clear_error();
  return result;
}
#include <gruby/openssl_config.h>

// Do not expose arbitrary X509V3 methods (some can read host files).
static int g_extension_allowed(int nid) {
  switch (nid) {
  case NID_basic_constraints:
  case NID_key_usage:
  case NID_ext_key_usage:
  case NID_subject_key_identifier:
  case NID_authority_key_identifier:
  case NID_subject_alt_name:
  case NID_issuer_alt_name:
  case NID_crl_distribution_points:
  case NID_info_access:
  case NID_certificate_policies:
  case NID_netscape_comment:
    return 1;
  default:
    return 0;
  }
}
static VALUE g_cert_extension(VALUE mod, VALUE input, VALUE subject, VALUE issuer) {
  gr_ssl_reset();
  ERR_clear_error();
  X509_EXTENSION *ext;
  if (TYPE(input) == T_STRING) {
    ext = g_cert_ext_read(input);
    // For DER input the two optional arguments select a field and
    // its new value. The factory path below takes subject and issuer.
    if (!NIL_P(subject)) {
      int field = NUM2INT(subject);
      if (field == 0) g_cert_text(issuer);
      if (field == 1) Check_Type(issuer, T_STRING);
      gr_ext_set(ext, field, (word)issuer);
    }
  } else {
    Check_Type(input, T_ARRAY);
    const char *oid = g_cert_text(rb_ary_entry(input, 0));
    const char *value = g_cert_text(rb_ary_entry(input, 1));
    int nid = OBJ_txt2nid(oid);
    VALUE source = rb_ary_entry(input, 2);
    CONF *config = NIL_P(source) ? NULL : g_config_load(source);
    if (!g_extension_allowed(nid))
      gr_ssl_fail(0);
    X509 *sub = NIL_P(subject) ? NULL : g_cert_build(subject, 0);
    X509 *ca = NIL_P(issuer) ? NULL : g_cert_build(issuer, 1);
    X509V3_CTX ctx = {0};
    VALUE fields = rb_ary_entry(input, 3);
    X509_CRL *crl = NIL_P(fields) ? NULL : g_crl_build(fields);
    X509V3_set_ctx(&ctx, ca, sub, NULL, crl, 0);
    if (config)
      X509V3_set_nconf(&ctx, config);
    else
      X509V3_set_ctx_nodb(&ctx);
    ext = X509V3_EXT_nconf_nid(config, &ctx, nid, value);
    if (!ext)
      return g_x509_errors();
    g_crypto_state()->extension = ext;
  }
  word fields[5];
  gr_cert_ext_fields(ext, fields);
  VALUE result = rb_ary_new_from_args(5, (VALUE)fields[0], (VALUE)fields[1],
      (VALUE)fields[2], (VALUE)fields[3], (VALUE)fields[4]);
  gr_ssl_reset();
  ERR_clear_error();
  return result;
}
static void g_init_cert(void) {
  VALUE x509 = rb_define_module_under(mOSSL, "X509");
  rb_define_singleton_method(mOSSL, "__config", g_config_parse, 1);
  rb_define_singleton_method(x509, "__crl", g_crl_call, 4);
  rb_define_singleton_method(x509, "__revoked", g_revoked_call, 1);
  rb_define_singleton_method(x509, "__request", g_request, 4);
  rb_define_singleton_method(x509, "__attribute", g_attribute_der, 1);
  rb_define_singleton_method(x509, "__certificate", g_cert_call, 4);
  rb_define_singleton_method(x509, "__extension", g_cert_extension, 3);
}
