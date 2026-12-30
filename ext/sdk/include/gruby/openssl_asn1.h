// Use the upstream decoder's rb_protect boundary to let it release each
// temporary ASN.1 object even when an SDK allocation fails.
extern word gr_asn1_decode(word, int);
extern word gr_asn1_encode(word, int, int, word);

_Noreturn void gr_asn1_error(const char *message) {
  ERR_clear_error();
  rb_raise(rb_eArgError, "%s", message ? message : "invalid ASN.1 data");
}
word gr_asn1_set(word obj, word id, word value) {
  if ((id == 2 || id == 3) && value)
    value = gr_ssl_integer(value);
  rb_ary_store((VALUE)obj, id, (VALUE)value);
  return value;
}
word gr_asn1_get(word obj, word id) {
  VALUE value = rb_ary_entry((VALUE)obj, id);
  if ((id == 2 || id == 3) && value)
    return (word)NUM2INT(value);
  return (word)value;
}

static word g_asn1_convert(const char *fn, word data) {
  if (!strcmp(fn, "asn1obj_to_string_i"))
    return gr_ssl_oid((const ASN1_OBJECT *)data);
  if (!strcmp(fn, "asn1time_to_time_i")) {
    struct tm tm;
    if (!ASN1_TIME_to_tm((const ASN1_TIME *)data, &tm))
      gr_asn1_error("invalid time");
    return (word)rb_ary_new_from_args(6, INT2NUM(tm.tm_year + 1900),
        INT2NUM(tm.tm_mon + 1), INT2NUM(tm.tm_mday), INT2NUM(tm.tm_hour),
        INT2NUM(tm.tm_min), INT2NUM(tm.tm_sec));
  }
  if (!strcmp(fn, "asn1integer_to_num_i")) {
    const ASN1_STRING *num = (const ASN1_STRING *)data;
    return (word)rb_ary_new_from_args(2, (VALUE)gr_ssl_asn1_string(num),
        (ASN1_STRING_type(num) & V_ASN1_NEG) ? Qtrue : Qfalse);
  }
  gr_asn1_error("unsupported conversion");
}
word gr_asn1_protect(const char *fn, word data, int *status) {
  jmp_buf guard, *previous = gruby_sdk_state.guard;
  gruby_sdk_state.guard = &guard;
  if (setjmp(guard)) {
    gruby_sdk_state.guard = previous;
    *status = 1;
    return 0;
  }
  word value = g_asn1_convert(fn, data);
  gruby_sdk_state.guard = previous;
  *status = 0;
  return value;
}
word gr_asn1_bytes(const char *data, long n, int *status) {
  jmp_buf guard, *previous = gruby_sdk_state.guard;
  gruby_sdk_state.guard = &guard;
  if (setjmp(guard)) {
    gruby_sdk_state.guard = previous;
    *status = 1;
    return 0;
  }
  word value = gr_ssl_new(data, n);
  gruby_sdk_state.guard = previous;
  *status = 0;
  return value;
}
// Postorder rows keep the SDK wire depth bounded even for BER containers.
// Primitive integer/time payloads are tuples whose first member is scalar.
static void g_asn1_flatten(VALUE rows, VALUE node) {
  VALUE value = rb_ary_entry(node, 0);
  if (value && TYPE(value) == T_ARRAY &&
      (!RARRAY_LEN(value) || TYPE(rb_ary_entry(value, 0)) == T_ARRAY)) {
    long n = RARRAY_LEN(value);
    for (long i = 0; i < n; i++)
      g_asn1_flatten(rows, rb_ary_entry(value, i));
    rb_ary_store(node, 0, LONG2NUM(n));
  }
  rb_ary_push(rows, node);
}
static VALUE g_asn1_decode(VALUE mod, VALUE data, VALUE all) {
  Check_Type(data, T_STRING);
  ERR_clear_error();
  VALUE decoded = (VALUE)gr_asn1_decode((word)data, RTEST(all));
  VALUE rows = rb_ary_new();
  if (RTEST(all)) {
    for (long i = 0; i < RARRAY_LEN(decoded); i++)
      g_asn1_flatten(rows, rb_ary_entry(decoded, i));
  } else {
    g_asn1_flatten(rows, decoded);
  }
  return rows;
}
static VALUE g_asn1_encode(VALUE mod, VALUE row, VALUE constructed, VALUE body) {
  Check_Type(row, T_ARRAY);
  Check_Type(body, T_STRING);
  if (RARRAY_LEN(row) != 7)
    gr_ssl_fail(0);
  int tag = NUM2INT(rb_ary_entry(row, 1));
  int type = NUM2INT(rb_ary_entry(row, 2));
  int base = NUM2INT(rb_ary_entry(row, 6));
  int indefinite = RTEST(rb_ary_entry(row, 4));
  if (tag < 0 || type < 1 || type > 4 || base < -1 || base > 30 ||
      (indefinite && !RTEST(constructed)))
    gr_ssl_fail(0);
  return (VALUE)gr_asn1_encode((word)row, RTEST(constructed), indefinite, (word)body);
}
static VALUE g_asn1_oid(VALUE mod, VALUE text) {
  gr_ssl_reset();
  ERR_clear_error();
  Check_Type(text, T_STRING);
  VALUE copy = rb_str_new(RSTRING_PTR(text), RSTRING_LEN(text));
  ASN1_OBJECT *obj = OBJ_txt2obj(StringValueCStr(copy), 0);
  if (!obj)
    gr_ssl_fail(0);
  g_crypto_state()->oid = obj;
  int nid = OBJ_obj2nid(obj);
  int len = OBJ_obj2txt(NULL, 0, obj, 1);
  if (len < 1)
    gr_ssl_fail(0);
  VALUE oid = (VALUE)gr_ssl_new(NULL, len);
  if (OBJ_obj2txt(RSTRING_PTR(oid), len + 1, obj, 1) != len)
    gr_ssl_fail(0);
  const char *sn = nid ? OBJ_nid2sn(nid) : NULL;
  const char *ln = nid ? OBJ_nid2ln(nid) : NULL;
  VALUE result = rb_ary_new_from_args(4, oid, sn ? rb_str_new_cstr(sn) : Qnil,
      ln ? rb_str_new_cstr(ln) : Qnil,
      (VALUE)gr_ssl_new((const char *)OBJ_get0_data(obj), OBJ_length(obj)));
  gr_ssl_reset();
  return result;
}
// Replay successful header events before reporting any later parse error.
extern void gr_asn1_traverse(word);
void gr_asn1_event(word row) {
  rb_ary_push(g_crypto_state()->events, (VALUE)row);
}
static VALUE g_asn1_traverse(VALUE mod, VALUE data) {
  Check_Type(data, T_STRING);
  ERR_clear_error();
  VALUE rows = rb_ary_new();
  g_crypto *state = g_crypto_state();
  state->events = rows;
  jmp_buf guard, *previous = gruby_sdk_state.guard;
  gruby_sdk_state.guard = &guard;
  if (setjmp(guard)) {
    gruby_sdk_state.guard = previous;
    state->events = NULL;
    char *error = strchr(gruby_sdk_state.error, '\n');
    if (!error)
      g_fail();
    VALUE message = rb_str_new_cstr(error + 1);
    gruby_sdk_state.error[0] = 0;
    return rb_ary_new_from_args(2, rows, message);
  }
  gr_asn1_traverse((word)data);
  gruby_sdk_state.guard = previous;
  state->events = NULL;
  return rb_ary_new_from_args(2, rows, Qnil);
}
static void g_init_asn1(void) {
  VALUE asn1 = rb_define_module_under(mOSSL, "ASN1");
  rb_define_singleton_method(asn1, "__traverse", g_asn1_traverse, 1);
  rb_define_singleton_method(asn1, "__oid", g_asn1_oid, 1);
  rb_define_singleton_method(asn1, "__decode", g_asn1_decode, 2);
  rb_define_singleton_method(asn1, "__encode", g_asn1_encode, 3);
}
