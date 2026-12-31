// All native objects live for one dispatch. Unsigned BasicResponses cannot
// be serialized yet, so replay their bounded list of DER inputs and times.
OCSP_CERTID *gr_ocsp_create_id(X509 *, X509 *, word);
word gr_ocsp_hash(OCSP_CERTID *, int);
word gr_ocsp_compare(OCSP_CERTID *, OCSP_CERTID *, int);
void gr_ocsp_add_status(OCSP_BASICRESP *, OCSP_CERTID *, word, word, time_t *, int);
word gr_ocsp_der(int, void *);
word gr_ocsp_signed(OCSP_REQUEST *);
word gr_ocsp_status(OCSP_RESPONSE *);
void gr_ocsp_add_id(OCSP_REQUEST *, OCSP_CERTID *);
void gr_ocsp_nonce(int, void *, word);
word gr_ocsp_copy(OCSP_BASICRESP *, OCSP_REQUEST *);
word gr_ocsp_check(OCSP_REQUEST *, OCSP_BASICRESP *);
word gr_ocsp_valid(OCSP_SINGLERESP *, word, word);
void gr_ocsp_sign(int, void *, X509 *, EVP_PKEY *, word, word, word);
word gr_ocsp_verify(int, void *, X509_STORE *, word);
word gr_ocsp_integer(int n) { return (word)INT2NUM(n); }

// The upstream sign and verify functions consume the stack.
STACK_OF(X509) *gr_ocsp_take_chain(void) {
  g_crypto *s = g_crypto_state();
  STACK_OF(X509) *chain = s->untrusted;
  s->untrusted = NULL;
  return chain;
}

static void g_oc_list(VALUE list, int size) {
  Check_Type(list, T_ARRAY);
  if (RARRAY_LEN(list) != size) gr_ssl_fail(0);
}

static void *g_oc_decode(g_crypto *s, int kind, VALUE der) {
  const unsigned char *p = g_cert_bytes(der), *start = p;
  long n = RSTRING_LEN(der);
  void *ptr = NULL;
  switch (kind) {
  case 0: ptr = s->cid = d2i_OCSP_CERTID(NULL, &p, n); break;
  case 1: ptr = s->oc_req = d2i_OCSP_REQUEST(NULL, &p, n); break;
  case 2: ptr = s->oc_basic = d2i_OCSP_BASICRESP(NULL, &p, n); break;
  case 3: ptr = s->oc_single = d2i_OCSP_SINGLERESP(NULL, &p, n); break;
  case 4: ptr = s->oc_res = d2i_OCSP_RESPONSE(NULL, &p, n); break;
  }
  if (!ptr || p != start + n) gr_ssl_fail(0);
  return ptr;
}

static void g_oc_chain(g_crypto *s, VALUE list, int trusted) {
  Check_Type(list, T_ARRAY);
  if (RARRAY_LEN(list) > 64) gr_ssl_fail(0);
  if (!trusted && !(s->untrusted = sk_X509_new_null())) gr_ssl_fail(0);
  for (int i = 0; i < RARRAY_LEN(list); ++i) {
    VALUE der = rb_ary_entry(list, i);
    Check_Type(der, T_STRING);
    X509 *cert = g_cert_build(der, 1);
    if (trusted) {
      if (!X509_STORE_add_cert(s->store, cert)) gr_ssl_fail(0);
      X509_free(cert);
    } else if (!sk_X509_push(s->untrusted, cert)) gr_ssl_fail(0);
    s->certs[1] = NULL;
  }
}

static void g_oc_sign(g_crypto *s, int basic, void *obj, VALUE args) {
  g_oc_list(args, 5);
  VALUE cert = rb_ary_entry(args, 0), key = rb_ary_entry(args, 1);
  VALUE chain = rb_ary_entry(args, 2), flags = rb_ary_entry(args, 3), digest = rb_ary_entry(args, 4);
  Check_Type(cert, T_STRING);
  g_cert_build(cert, 0);
  const unsigned char *p = g_cert_bytes(key);
  s->key = d2i_AutoPrivateKey(NULL, &p, RSTRING_LEN(key));
  if (!s->key) gr_ssl_fail(0);
  if (!NIL_P(digest)) Check_Type(digest, T_STRING);
  if (!NIL_P(chain)) g_oc_chain(s, chain, 0);
  gr_ocsp_sign(basic, obj, s->certs[0], s->key, NIL_P(chain) ? 0 : (word)chain,
               (word)flags, NIL_P(digest) ? 0 : (word)digest);
}

// OCSP creates a temporary store context internally. Retain its current
// certificate before returning from the callback and replay in Ruby.
static int g_oc_callback(int ok, X509_STORE_CTX *ctx) {
  X509_STORE *store = X509_STORE_CTX_get0_store(ctx);
  g_store_callbacks *cb = X509_STORE_get_ex_data(store, 0);
  if (!cb || !X509_STORE_CTX_set_app_data(ctx, cb)) return 0;
  int result = g_store_callback(ok, ctx);
  if (cb->pending && cb->current && !g_crypto_state()->certs[1]) {
    if (X509_up_ref(cb->current)) g_crypto_state()->certs[1] = cb->current;
    else cb->mismatch = 1;
  }
  return result;
}

static VALUE g_oc_verify(g_crypto *s, int basic, void *obj, VALUE args) {
  g_oc_list(args, 6);
  s->store = X509_STORE_new();
  if (!s->store) gr_ssl_fail(0);
  g_oc_chain(s, rb_ary_entry(args, 0), 0);
  g_oc_chain(s, rb_ary_entry(args, 1), 1);
  VALUE crls = rb_ary_entry(args, 2), answers = rb_ary_entry(args, 5);
  Check_Type(crls, T_ARRAY);
  if (RARRAY_LEN(crls) > 64) gr_ssl_fail(0);
  for (int i = 0; i < RARRAY_LEN(crls); ++i) g_store_add_crl(s->store, rb_ary_entry(crls, i));
  g_store_settings(X509_STORE_get0_param(s->store), rb_ary_entry(args, 3));
  g_store_callbacks cb = {0};
  if (!NIL_P(answers)) {
    g_store_answers(&cb, answers);
    if (!X509_STORE_set_ex_data(s->store, 0, &cb)) gr_ssl_fail(0);
    X509_STORE_set_verify_cb(s->store, g_oc_callback);
  }
  VALUE result = (VALUE)gr_ocsp_verify(basic, obj, s->store, (word)rb_ary_entry(args, 4));
  if (cb.mismatch || cb.cursor != cb.count) gr_ssl_fail(0);
  if (!cb.pending) return result;
  VALUE current = cb.current ? (VALUE)gr_cert_op(cb.current, 0, NULL, 0) : Qnil;
  return rb_ary_new_from_args(4, INT2NUM(cb.pending), INT2NUM(cb.error), INT2NUM(cb.depth), current);
}

static void g_oc_add_status(g_crypto *s, VALUE row) {
  g_oc_list(row, 7);
  g_oc_decode(s, 0, rb_ary_entry(row, 0));
  int st = NUM2INT(rb_ary_entry(row, 1)), reason = NUM2INT(rb_ary_entry(row, 2));
  if (st != V_OCSP_CERTSTATUS_GOOD && st != V_OCSP_CERTSTATUS_REVOKED &&
      st != V_OCSP_CERTSTATUS_UNKNOWN) gr_ssl_fail(0);
  time_t times[3] = {0};
  int present[3];
  for (int i = 0; i < 3; ++i) {
    VALUE t = rb_ary_entry(row, 3+i);
    present[i] = !NIL_P(t);
    if (present[i]) times[i] = NUM2LONG(t);
  }
  if (!present[1] || (st == V_OCSP_CERTSTATUS_REVOKED && !present[0])) gr_ssl_fail(0);
  gr_ocsp_add_status(s->oc_basic, s->cid, (word)INT2NUM(st), (word)INT2NUM(reason), times, present[2]);
  OCSP_SINGLERESP *single = OCSP_resp_get0(s->oc_basic, OCSP_resp_count(s->oc_basic) - 1);
  OCSP_CERTID_free(s->cid);
  s->cid = NULL;
  if (!single) gr_ssl_fail(0);
  VALUE extensions = rb_ary_entry(row, 6);
  Check_Type(extensions, T_ARRAY);
  if (RARRAY_LEN(extensions) > 64) gr_ssl_fail(0);
  for (int i = 0; i < RARRAY_LEN(extensions); ++i) {
    X509_EXTENSION *ext = g_cert_ext_read(rb_ary_entry(extensions, i));
    if (!OCSP_SINGLERESP_add_ext(single, ext, -1)) gr_ssl_fail(0);
    X509_EXTENSION_free(ext);
    s->extension = NULL;
  }
}

static VALUE g_oc_basic(g_crypto *s, VALUE data) {
  g_oc_list(data, 2);
  VALUE der = rb_ary_entry(data, 0), actions = rb_ary_entry(data, 1), result = Qnil;
  if (NIL_P(der)) s->oc_basic = OCSP_BASICRESP_new();
  else g_oc_decode(s, 2, der);
  if (!s->oc_basic) gr_ssl_fail(0);
  Check_Type(actions, T_ARRAY);
  if (RARRAY_LEN(actions) > 128) gr_ssl_fail(0);
  for (int i = 0; i < RARRAY_LEN(actions); ++i) {
    VALUE action = rb_ary_entry(actions, i);
    g_oc_list(action, 2);
    VALUE input = rb_ary_entry(action, 1);
    switch (NUM2INT(rb_ary_entry(action, 0))) {
    case 0: g_oc_add_status(s, input); break;
    case 1:
      Check_Type(input, T_STRING);
      gr_ocsp_nonce(1, s->oc_basic, (word)input);
      break;
    case 2:
      g_oc_decode(s, 1, input);
      result = (VALUE)gr_ocsp_copy(s->oc_basic, s->oc_req);
      OCSP_REQUEST_free(s->oc_req);
      s->oc_req = NULL;
      break;
    default: gr_ssl_fail(0);
    }
  }
  return result;
}

static VALUE g_oc_time(ASN1_GENERALIZEDTIME *t) {
  return t ? (VALUE)g_asn1_convert("asn1time_to_time_i", (word)t) : Qnil;
}

static VALUE g_oc_fields(OCSP_SINGLERESP *single) {
  int reason = -1;
  ASN1_GENERALIZEDTIME *rev = NULL, *now = NULL, *next = NULL;
  int status = OCSP_single_get0_status(single, &reason, &rev, &now, &next);
  const OCSP_CERTID *id = OCSP_SINGLERESP_get0_id(single);
  if (status < 0 || !id || !now) gr_ssl_fail(0);
  VALUE extensions = rb_ary_new();
  int count = OCSP_SINGLERESP_get_ext_count(single);
  if (count > 64) gr_ssl_fail(0);
  for (int i = 0; i < count; ++i)
    rb_ary_push(extensions, (VALUE)gr_cert_ext_der(OCSP_SINGLERESP_get_ext(single, i)));
  return rb_ary_new_from_args(7, (VALUE)gr_ocsp_der(0, (void *)id), INT2NUM(status),
    reason < 0 ? Qnil : INT2NUM(reason), g_oc_time(rev), g_oc_time(now), g_oc_time(next), extensions);
}

static VALUE g_ocsp(VALUE mod, VALUE type, VALUE data, VALUE action, VALUE arg) {
  gr_ssl_reset();
  ERR_clear_error();
  g_crypto *s = g_crypto_state();
  int kind = NUM2INT(type), op = NUM2INT(action);
  VALUE result = Qnil;
  void *ptr = NULL;
  if (kind == 0 && op == 1) {
    g_oc_list(arg, 3);
    VALUE cert = rb_ary_entry(arg, 0), issuer = rb_ary_entry(arg, 1), digest = rb_ary_entry(arg, 2);
    Check_Type(cert, T_STRING);
    Check_Type(issuer, T_STRING);
    Check_Type(digest, T_STRING);
    ptr = s->cid = gr_ocsp_create_id(g_cert_build(cert, 0), g_cert_build(issuer, 1), (word)digest);
  } else if (kind == 1 && NIL_P(data)) {
    ptr = s->oc_req = OCSP_REQUEST_new();
  } else if (kind == 2) {
    result = g_oc_basic(s, data);
    ptr = s->oc_basic;
  } else if (kind == 4 && op == 1) {
    if (!NIL_P(arg)) g_oc_decode(s, 2, arg);
    ptr = s->oc_res = OCSP_response_create(NUM2INT(data), s->oc_basic);
  } else ptr = g_oc_decode(s, kind, data);
  if (!ptr) gr_ssl_fail(0);
  if (op == 0 || op == 1) {
    result = (VALUE)gr_ocsp_der(kind, ptr);
  } else if (kind == 0 && (op == 2 || op == 3)) {
    result = (VALUE)gr_ocsp_hash(s->cid, op == 3);
  } else if (kind == 0 && (op == 4 || op == 5)) {
    const unsigned char *p = g_cert_bytes(arg), *start = p;
    OCSP_CERTID *other = d2i_OCSP_CERTID(NULL, &p, RSTRING_LEN(arg));
    if (other && p == start + RSTRING_LEN(arg))
      result = (VALUE)gr_ocsp_compare(s->cid, other, op == 5);
    OCSP_CERTID_free(other);
    if (NIL_P(result)) gr_ssl_fail(0);
  } else if ((kind == 1 || kind == 2) && op == 2) {
    g_oc_sign(s, kind == 2, ptr, arg);
    result = (VALUE)gr_ocsp_der(kind, ptr);
  } else if ((kind == 1 || kind == 2) && op == 3) {
    result = g_oc_verify(s, kind == 2, ptr, arg);
  } else if (kind == 1 && op == 4) {
    Check_Type(arg, T_STRING);
    gr_ocsp_nonce(0, ptr, (word)arg);
    result = (VALUE)gr_ocsp_der(kind, ptr);
  } else if (kind == 1 && op == 5) {
    gr_ocsp_add_id(ptr, g_oc_decode(s, 0, arg));
    result = (VALUE)gr_ocsp_der(kind, ptr);
  } else if (kind == 1 && op == 6) {
    result = (VALUE)gr_ocsp_signed(ptr);
  } else if (kind == 1 && op == 7) {
    g_oc_list(arg, 2);
    // Replaying a copy_nonce action needs the request slot.
    OCSP_REQUEST_free(s->oc_req);
    s->oc_req = NULL;
    g_oc_basic(s, arg);
    g_oc_decode(s, 1, data);
    result = (VALUE)gr_ocsp_check(s->oc_req, s->oc_basic);
  } else if (kind == 2 && op == 4) {
    result = rb_ary_new();
    int n = OCSP_resp_count(s->oc_basic);
    if (n > 128) gr_ssl_fail(0);
    for (int i = 0; i < n; ++i)
      rb_ary_push(result, (VALUE)gr_ocsp_der(3, OCSP_resp_get0(s->oc_basic, i)));
  } else if (kind == 3 && op == 4) {
    result = g_oc_fields(ptr);
  } else if (kind == 3 && op == 5) {
    g_oc_list(arg, 2);
    result = (VALUE)gr_ocsp_valid(ptr, (word)rb_ary_entry(arg, 0), (word)rb_ary_entry(arg, 1));
  } else if (kind == 4 && op == 4) {
    result = (VALUE)gr_ocsp_status(ptr);
  } else if (kind == 4 && op == 5) {
    s->oc_basic = OCSP_response_get1_basic(s->oc_res);
    if (s->oc_basic) result = (VALUE)gr_ocsp_der(2, s->oc_basic);
  } else if (kind != 2 || op != 5) gr_ssl_fail(0);
  gr_ssl_reset();
  ERR_clear_error();
  return result;
}

static VALUE g_ocsp_constants(VALUE self) {
  VALUE values = rb_ary_new();
#define G_OC_CONST(name, value) rb_ary_push(values, rb_ary_new_from_args(2, rb_str_new_cstr(#name), INT2NUM(value)))
  G_OC_CONST(RESPONSE_STATUS_INTERNALERROR, OCSP_RESPONSE_STATUS_INTERNALERROR);
  G_OC_CONST(RESPONSE_STATUS_MALFORMEDREQUEST, OCSP_RESPONSE_STATUS_MALFORMEDREQUEST);
  G_OC_CONST(REVOKED_STATUS_NOSTATUS, OCSP_REVOKED_STATUS_NOSTATUS);
  G_OC_CONST(RESPONSE_STATUS_SIGREQUIRED, OCSP_RESPONSE_STATUS_SIGREQUIRED);
  G_OC_CONST(RESPONSE_STATUS_SUCCESSFUL, OCSP_RESPONSE_STATUS_SUCCESSFUL);
  G_OC_CONST(RESPONSE_STATUS_TRYLATER, OCSP_RESPONSE_STATUS_TRYLATER);
  G_OC_CONST(REVOKED_STATUS_AFFILIATIONCHANGED, OCSP_REVOKED_STATUS_AFFILIATIONCHANGED);
  G_OC_CONST(REVOKED_STATUS_CACOMPROMISE, OCSP_REVOKED_STATUS_CACOMPROMISE);
  G_OC_CONST(REVOKED_STATUS_CERTIFICATEHOLD, OCSP_REVOKED_STATUS_CERTIFICATEHOLD);
  G_OC_CONST(REVOKED_STATUS_CESSATIONOFOPERATION, OCSP_REVOKED_STATUS_CESSATIONOFOPERATION);
  G_OC_CONST(REVOKED_STATUS_KEYCOMPROMISE, OCSP_REVOKED_STATUS_KEYCOMPROMISE);
  G_OC_CONST(REVOKED_STATUS_REMOVEFROMCRL, OCSP_REVOKED_STATUS_REMOVEFROMCRL);
  G_OC_CONST(REVOKED_STATUS_SUPERSEDED, OCSP_REVOKED_STATUS_SUPERSEDED);
  G_OC_CONST(RESPONSE_STATUS_UNAUTHORIZED, OCSP_RESPONSE_STATUS_UNAUTHORIZED);
  G_OC_CONST(REVOKED_STATUS_UNSPECIFIED, OCSP_REVOKED_STATUS_UNSPECIFIED);
  G_OC_CONST(NOCERTS, OCSP_NOCERTS);
  G_OC_CONST(NOINTERN, OCSP_NOINTERN);
  G_OC_CONST(NOSIGS, OCSP_NOSIGS);
  G_OC_CONST(NOCHAIN, OCSP_NOCHAIN);
  G_OC_CONST(NOVERIFY, OCSP_NOVERIFY);
  G_OC_CONST(NOEXPLICIT, OCSP_NOEXPLICIT);
  G_OC_CONST(NOCASIGN, OCSP_NOCASIGN);
  G_OC_CONST(NODELEGATED, OCSP_NODELEGATED);
  G_OC_CONST(NOCHECKS, OCSP_NOCHECKS);
  G_OC_CONST(TRUSTOTHER, OCSP_TRUSTOTHER);
  G_OC_CONST(RESPID_KEY, OCSP_RESPID_KEY);
  G_OC_CONST(NOTIME, OCSP_NOTIME);
  G_OC_CONST(V_CERTSTATUS_GOOD, V_OCSP_CERTSTATUS_GOOD);
  G_OC_CONST(V_CERTSTATUS_REVOKED, V_OCSP_CERTSTATUS_REVOKED);
  G_OC_CONST(V_CERTSTATUS_UNKNOWN, V_OCSP_CERTSTATUS_UNKNOWN);
  G_OC_CONST(V_RESPID_NAME, V_OCSP_RESPID_NAME);
  G_OC_CONST(V_RESPID_KEY, V_OCSP_RESPID_KEY);
#undef G_OC_CONST
  return values;
}
