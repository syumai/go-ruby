NETSCAPE_SPKI *gr_spki_read(word);
word gr_spki_encode(NETSCAPE_SPKI *, int);
EVP_PKEY *gr_spki_key(NETSCAPE_SPKI *);
word gr_spki_challenge(NETSCAPE_SPKI *);
void gr_spki_fields(NETSCAPE_SPKI *, EVP_PKEY *, word);
void gr_spki_sign(NETSCAPE_SPKI *, EVP_PKEY *, word);
word gr_spki_verify(NETSCAPE_SPKI *, EVP_PKEY *);

static EVP_PKEY *g_spki_public(g_crypto *s, VALUE der) {
  const unsigned char *p = g_cert_bytes(der), *start = p;
  s->peer = d2i_PUBKEY(NULL, &p, RSTRING_LEN(der));
  if (!s->peer || p != start + RSTRING_LEN(der)) gr_ssl_fail(0);
  return s->peer;
}

static VALUE g_spki_call(VALUE mod, VALUE action, VALUE input, VALUE args) {
  gr_ssl_reset();
  ERR_clear_error();
  g_crypto *s = g_crypto_state();
  const char *op = g_cert_text(action);
  if (!NIL_P(input)) {
    Check_Type(input, T_STRING);
    if (!RSTRING_LEN(input)) gr_ssl_fail(0);
  } else if (strcmp(op, "sign")) gr_ssl_fail(0);
  NETSCAPE_SPKI *spki = s->spki = gr_spki_read(NIL_P(input) ? 0 : (word)input);
  if (!spki) gr_ssl_fail(0);
  VALUE out;
  if (!strcmp(op, "read")) {
    s->key = gr_spki_key(spki);
    int n = i2d_PUBKEY(s->key, NULL);
    if (n <= 0) gr_ssl_fail(0);
    VALUE pub = (VALUE)gr_ssl_new(NULL, n);
    unsigned char *p = (unsigned char *)RSTRING_PTR(pub);
    if (i2d_PUBKEY(s->key, &p) != n) gr_ssl_fail(0);
    out = rb_ary_new_from_args(3, (VALUE)gr_spki_encode(spki, 0), pub,
                               (VALUE)gr_spki_challenge(spki));
  } else if (!strcmp(op, "pem") || !strcmp(op, "text")) {
    out = (VALUE)gr_spki_encode(spki, !strcmp(op, "pem") ? 1 : 2);
  } else if (!strcmp(op, "verify")) {
    out = (VALUE)gr_spki_verify(spki, g_spki_public(s, args));
  } else if (!strcmp(op, "sign") || !strcmp(op, "update")) {
    int sign = !strcmp(op, "sign");
    g_message_list(args, sign ? 4 : 2);
    VALUE challenge = rb_ary_entry(args, 1);
    Check_Type(challenge, T_STRING);
    gr_spki_fields(spki, g_spki_public(s, rb_ary_entry(args, 0)), (word)challenge);
    if (sign) {
      VALUE digest = rb_ary_entry(args, 3);
      Check_Type(digest, T_STRING);
      gr_spki_sign(spki, g_message_key(s, rb_ary_entry(args, 2)), (word)digest);
    }
    out = (VALUE)gr_spki_encode(spki, 0);
  } else gr_ssl_fail(0);
  gr_ssl_reset();
  ERR_clear_error();
  return out;
}
