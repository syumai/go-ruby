#include <openssl/x509v3.h>
extern word gr_name_add(X509_NAME *, word *);
extern word gr_name_get(X509_NAME *, int, word, X509_NAME *);

word gr_ssl_integer(long n) { return (word)LONG2NUM(n); }
word gr_ssl_triplet(word a, word b, word c) {
  return (word)rb_ary_new_from_args(3, (VALUE)a, (VALUE)b, (VALUE)c);
}
word gr_ssl_line(char *line) {
  g_crypto_state()->line = line;
  return gr_ssl_new(line, strlen(line));
}
word gr_ssl_output(BIO *bio) {
  g_crypto_state()->output = bio;
  char *data;
  long length = BIO_get_mem_data(bio, &data);
  return gr_ssl_new(data, length);
}
word gr_ssl_asn1_string(const ASN1_STRING *str) {
  return gr_ssl_new((const char *)ASN1_STRING_get0_data(str), ASN1_STRING_length(str));
}
word gr_ssl_oid(const ASN1_OBJECT *obj) {
  int id = OBJ_obj2nid(obj);
  const char *name = id == NID_undef ? NULL : OBJ_nid2sn(id);
  if (name)
    return gr_ssl_new(name, strlen(name));
  int len = OBJ_obj2txt(NULL, 0, obj, 1);
  if (len <= 0)
    gr_ssl_fail(0);
  word result = gr_ssl_new(NULL, len);
  if (OBJ_obj2txt(gr_ssl_ptr(result), len + 1, obj, 1) != len)
    gr_ssl_fail(0);
  return result;
}

static X509_NAME *g_name_decode(VALUE der, int slot) {
  X509_NAME *name;
  if (NIL_P(der)) {
    name = X509_NAME_new();
  } else {
    Check_Type(der, T_STRING);
    const unsigned char *p = (const unsigned char *)RSTRING_PTR(der);
    name = d2i_X509_NAME(NULL, &p, RSTRING_LEN(der));
  }
  if (!name)
    gr_ssl_fail(0);
  g_crypto_state()->names[slot] = name;
  return name;
}

static VALUE g_name_call(VALUE mod, VALUE der, VALUE operation, VALUE arg) {
  gr_ssl_reset();
  ERR_clear_error();
  int op = NUM2INT(operation);
  X509_NAME *name = g_name_decode(der, 0);
  word result;
  if (op == 7) {
    Check_Type(arg, T_ARRAY);
    if (RARRAY_LEN(arg) != 5)
      gr_ssl_fail(0);
    word args[5];
    for (int i = 0; i < 5; i++)
      args[i] = (word)rb_ary_entry(arg, i);
    VALUE oid = (VALUE)args[0];
    Check_Type(oid, T_STRING);
    Check_Type((VALUE)args[1], T_STRING);
    VALUE copy = rb_str_new(RSTRING_PTR(oid), RSTRING_LEN(oid));
    StringValueCStr(copy);
    args[0] = (word)copy;
    for (int i = 2; i < 5; i++)
      (void)NUM2INT((VALUE)args[i]);
    result = gr_name_add(name, args);
  } else {
    X509_NAME *other = op == 6 ? g_name_decode(arg, 1) : NULL;
    result = gr_name_get(name, op, (word)arg, other);
  }
  gr_ssl_reset();
  return (VALUE)result;
}
static VALUE g_name_flags(VALUE mod) {
  return rb_ary_new_from_args(4, LONG2NUM(XN_FLAG_COMPAT), LONG2NUM(XN_FLAG_RFC2253),
                              LONG2NUM(XN_FLAG_ONELINE), LONG2NUM(XN_FLAG_MULTILINE));
}
static void g_init_x509_name(void) {
  VALUE x509 = rb_define_module_under(mOSSL, "X509");
  rb_define_singleton_method(x509, "__native_name", g_name_call, 3);
  rb_define_singleton_method(x509, "__name_flags", g_name_flags, 0);
}
