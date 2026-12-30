// Guest EC objects contain curve parameters and encoded point bytes.
// Reconstruct OpenSSL objects for one operation in the current VM.
EC_GROUP *gr_ec_prime(BIGNUM *, BIGNUM *, BIGNUM *);
EC_POINT *gr_ec_decode(word);
void gr_ec_generator(EC_POINT *, BIGNUM *, BIGNUM *);
word gr_ec_operation(EC_POINT *, int, EC_POINT *, BIGNUM *, BIGNUM *);
void **gr_ec_result(void) { return &g_crypto_state()->point_result; }
word gr_ec_curves(void);
word gr_ec_check(EVP_PKEY *);
word gr_ec_field(int);
word gr_ec_octets(EC_POINT *, int, int);
EC_GROUP *gr_ec_group(void) { return g_crypto_state()->group; }
BN_CTX *gr_ec_bn_ctx(void) { return g_crypto_state()->bn_ctx; }
word gr_ec_push(word list, word value) {
  return gr_ssl_push(list, value ? value : (word)Qnil);
}

static VALUE g_ec_curves(VALUE owner) {
  return (VALUE)gr_ec_curves();
}
static VALUE g_ec_check(VALUE owner, VALUE der, VALUE priv) {
  Check_Type(der, T_STRING);
  const unsigned char *p = (const unsigned char *)RSTRING_PTR(der);
  gr_ssl_reset();
  ERR_clear_error();
  g_crypto *state = g_crypto_state();
  state->key = RTEST(priv) ? d2i_AutoPrivateKey(NULL, &p, RSTRING_LEN(der))
                           : d2i_PUBKEY(NULL, &p, RSTRING_LEN(der));
  if (!state->key || p != (const unsigned char *)RSTRING_PTR(der) + RSTRING_LEN(der))
    gr_ssl_fail(0);
  VALUE result = (VALUE)gr_ec_check(state->key);
  gr_ssl_reset();
  return result;
}

static BIGNUM *g_ec_number(g_crypto *state, int index, VALUE value) {
  Check_Type(value, T_STRING);
  long n = RSTRING_LEN(value);
  if (n < 1 || n > 80) gr_ssl_fail(0);
  BIGNUM *bn = BN_bin2bn((const unsigned char *)RSTRING_PTR(value), n, NULL);
  if (!bn) gr_ssl_fail(0);
  return state->ec_params[index] = bn;
}

static EC_POINT *g_ec_decode(VALUE bytes) {
  Check_Type(bytes, T_STRING);
  if (RSTRING_LEN(bytes) > 161) gr_ssl_fail(0);
  return gr_ec_decode((word)bytes);
}

static g_crypto *g_ec_load_group(VALUE curve) {
  gr_ssl_reset();
  ERR_clear_error();
  g_crypto *state = g_crypto_state();
  if (!(state->bn_ctx = BN_CTX_new())) gr_ssl_fail(0);
  if (RB_TYPE_P(curve, T_ARRAY)) {
    long count = RARRAY_LEN(curve);
    if (count != 3 && count != 6) gr_ssl_fail(0);
    BIGNUM **params = state->ec_params;
    for (int i = 0; i < 3; ++i) g_ec_number(state, i, rb_ary_entry(curve, i));
    if (BN_num_bits(params[0]) < 3 || !BN_is_odd(params[0]) ||
        BN_check_prime(params[0], state->bn_ctx, NULL) != 1)
      gr_ssl_fail(0);
    state->group = gr_ec_prime(params[0], params[1], params[2]);
    if (EC_GROUP_check_discriminant(state->group, state->bn_ctx) != 1)
      gr_ssl_fail(0);
    if (count == 6) {
      state->point = g_ec_decode(rb_ary_entry(curve, 3));
      BIGNUM *order = g_ec_number(state, 3, rb_ary_entry(curve, 4));
      BIGNUM *cofactor = g_ec_number(state, 4, rb_ary_entry(curve, 5));
      gr_ec_generator(state->point, order, cofactor);
      EC_POINT_free(state->point);
      state->point = NULL;
      if (EC_GROUP_check(state->group, state->bn_ctx) != 1) gr_ssl_fail(0);
    }
    return state;
  }
  Check_Type(curve, T_STRING);
  int nid = NID_undef;
  const unsigned char *p = (const unsigned char *)RSTRING_PTR(curve);
  long n = RSTRING_LEN(curve);
  if (n < 1 || n > 256) gr_ssl_fail(0);
  if (*p == V_ASN1_OBJECT) {
    const unsigned char *end = p + n;
    state->oid = d2i_ASN1_OBJECT(NULL, &p, n);
    if (state->oid && p == end) nid = OBJ_obj2nid(state->oid);
  } else {
    const char *name = StringValueCStr(curve);
    nid = OBJ_sn2nid(name);
    if (nid == NID_undef) nid = EC_curve_nist2nid(name);
  }
  if (nid == NID_undef || !(state->group = EC_GROUP_new_by_curve_name(nid))) gr_ssl_fail(0);
  return state;
}

static VALUE g_ec_field(VALUE owner, VALUE curve, VALUE operation, VALUE named) {
  int64_t op = g_integer(operation);
  if (op < 0 || op > 6) gr_ssl_fail(0);
  g_crypto *state = g_ec_load_group(curve);
  EC_GROUP_set_asn1_flag(state->group, RTEST(named) ? OPENSSL_EC_NAMED_CURVE : 0);
  word value = gr_ec_field(op);
  VALUE result = value ? (VALUE)value : Qnil;
  if (op == 5 || op == 6) {
    if (!state->param || (BIGNUM *)value != state->param) gr_ssl_fail(0);
    int n = BN_num_bytes(state->param);
    result = (VALUE)gr_ssl_new(NULL, n);
    if (BN_bn2bin(state->param, (unsigned char *)RSTRING_PTR(result)) != n)
      gr_ssl_fail(0);
  }
  gr_ssl_reset();
  return result;
}

static VALUE g_ec_point(VALUE owner, VALUE curve, VALUE bytes, VALUE form, VALUE invert) {
  int64_t conversion = g_integer(form);
  if (conversion != 2 && conversion != 4 && conversion != 6) gr_ssl_fail(0);
  if (!NIL_P(bytes)) Check_Type(bytes, T_STRING);
  g_crypto *state = g_ec_load_group(curve);
  if (NIL_P(bytes)) {
    const EC_POINT *generator = EC_GROUP_get0_generator(state->group);
    if (!generator) gr_ssl_fail(0);
    state->point = EC_POINT_dup(generator, state->group);
    if (!state->point) gr_ssl_fail(0);
  } else {
    state->point = g_ec_decode(bytes);
  }
  VALUE result = (VALUE)gr_ec_octets(state->point, conversion, RTEST(invert));
  gr_ssl_reset();
  return result;
}

static VALUE g_ec_operation(VALUE owner, VALUE curve, VALUE bytes, VALUE operation, VALUE args) {
  int64_t op = g_integer(operation);
  Check_Type(args, T_ARRAY);
  if (op < 0 || op > 4 || RARRAY_LEN(args) != (op < 3 ? 0 : op == 3 ? 1 : 2))
    gr_ssl_fail(0);
  g_crypto *state = g_ec_load_group(curve);
  state->point = g_ec_decode(bytes);
  if (op == 3) state->other_point = g_ec_decode(rb_ary_entry(args, 0));
  if (op == 4) {
    g_ec_number(state, 5, rb_ary_entry(args, 0));
    VALUE second = rb_ary_entry(args, 1);
    if (!NIL_P(second)) {
      if (!EC_GROUP_get0_generator(state->group)) gr_ssl_fail(0);
      g_ec_number(state, 6, second);
    }
  }
  VALUE result = (VALUE)gr_ec_operation(state->point, op, state->other_point,
                                        state->ec_params[5], state->ec_params[6]);
  gr_ssl_reset();
  return result;
}
