// Parameter-only PKeys have no SubjectPublicKeyInfo. Keep a separate DER
// encoding so a guest can request key generation in a later call.
word gr_dh_export(EVP_PKEY *, int);
word gr_dh_check(EVP_PKEY *);
EVP_PKEY *gr_generate_parameters(word, const char **);
word gr_dh_component(EVP_PKEY *, const char *);
EVP_PKEY *gr_generate_from(void);
EVP_PKEY *gr_param_key(void) { return g_crypto_state()->peer; }

static VALUE g_param_der(EVP_PKEY *key) {
  if (EVP_PKEY_base_id(key) == EVP_PKEY_DH)
    return (VALUE)gr_dh_export(key, 0);
  int n = i2d_KeyParams(key, NULL);
  if (n <= 0) gr_ssl_fail(0);
  VALUE bytes = (VALUE)gr_ssl_new(NULL, n);
  unsigned char *ptr = (unsigned char *)RSTRING_PTR(bytes);
  if (i2d_KeyParams(key, &ptr) != n) gr_ssl_fail(0);
  return bytes;
}

// This routine also runs in a resumable frame. Use only validated
// scalar controls and let ossl_pkey.c own the generation callback.
static VALUE g_parameters(VALUE owner, VALUE type, VALUE first, VALUE second) {
  gr_ssl_reset();
  ERR_clear_error();
  Check_Type(type, T_STRING);
  VALUE algorithm = rb_str_new(RSTRING_PTR(type), RSTRING_LEN(type));
  const char *name = StringValueCStr(algorithm);
  const char *controls[5] = {0};
  char a[16], b[16];
  if (!strcmp(name, "EC")) {
    Check_Type(first, T_STRING);
    if (!NIL_P(second) || RSTRING_LEN(first) > 128) gr_ssl_fail(0);
    VALUE curve = rb_str_new(RSTRING_PTR(first), RSTRING_LEN(first));
    controls[0] = "ec_paramgen_curve";
    controls[1] = StringValueCStr(curve);
  } else if (!strcmp(name, "DH") && RB_TYPE_P(first, T_STRING)) {
    if (!NIL_P(second) || RSTRING_LEN(first) > 32) gr_ssl_fail(0);
    VALUE group = rb_str_new(RSTRING_PTR(first), RSTRING_LEN(first));
    const char *g = StringValueCStr(group);
    if (strcmp(g, "ffdhe2048") && strcmp(g, "ffdhe3072") && strcmp(g, "ffdhe4096"))
      gr_ssl_fail(0);
    controls[0] = "group";
    controls[1] = g;
  } else {
    int64_t bits = g_integer(first), option = g_integer(second);
    if (!strcmp(name, "DSA")) {
      if ((bits != 1024 && bits != 2048 && bits != 3072) ||
          (option != 160 && option != 224 && option != 256)) gr_ssl_fail(0);
      controls[0] = "dsa_paramgen_bits";
      controls[2] = "dsa_paramgen_q_bits";
    } else if (!strcmp(name, "DH")) {
      if (bits < 512 || bits > 4096 || (option != 2 && option != 5)) gr_ssl_fail(0);
      controls[0] = "dh_paramgen_prime_len";
      controls[2] = "dh_paramgen_generator";
    } else gr_ssl_fail(0);
    snprintf(a, sizeof(a), "%d", (int)bits);
    snprintf(b, sizeof(b), "%d", (int)option);
    controls[1] = a;
    controls[3] = b;
  }
  EVP_PKEY *params = gr_generate_parameters((word)algorithm, controls);
  if (!params) gr_ssl_fail(0);
  g_crypto_state()->key = params;
  VALUE bytes = g_param_der(params);
  gr_ssl_reset();
  return bytes;
}

static EVP_PKEY *g_load_params(VALUE type, VALUE der) {
  Check_Type(type, T_STRING);
  Check_Type(der, T_STRING);
  const char *name = StringValueCStr(type);
  int nid = !strcmp(name, "DH") ? EVP_PKEY_DH :
            !strcmp(name, "DSA") ? EVP_PKEY_DSA : NID_undef;
  long length = RSTRING_LEN(der);
  if (!nid || length < 1 || length > 2048) gr_ssl_fail(0);
  const unsigned char *p = (const unsigned char *)RSTRING_PTR(der), *end = p + length;
  EVP_PKEY *key = d2i_KeyParams(nid, NULL, &p, length);
  if (!key || p != end || EVP_PKEY_bits(key) > 4096) {
    EVP_PKEY_free(key);
    gr_ssl_fail(0);
  }
  return key;
}

static VALUE g_key_snapshot(g_crypto *, EVP_PKEY *);
static VALUE g_key_from_params(VALUE owner, VALUE type, VALUE der) {
  gr_ssl_reset();
  ERR_clear_error();
  g_crypto *state = g_crypto_state();
  state->peer = g_load_params(type, der);
  EVP_PKEY *key = gr_generate_from();
  if (!key) gr_ssl_fail(0);
  return g_key_snapshot(state, key);
}
static VALUE g_dh_params(VALUE owner, VALUE der, VALUE check) {
  gr_ssl_reset();
  ERR_clear_error();
  EVP_PKEY *key = g_crypto_state()->key = g_load_params(rb_str_new_cstr("DH"), der);
  VALUE result = (VALUE)(RTEST(check) ? gr_dh_check(key) : gr_dh_export(key, 1));
  gr_ssl_reset();
  return result;
}
