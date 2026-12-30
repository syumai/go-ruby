// Compiled before the unchanged ossl_x509name.c. These direct calls borrow
// X509_NAME pointers from a single SDK invocation, never from Ruby values.
#include "openssl_api.h"
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(o, t, d, p) ((p) = (t *)(o))
#undef rb_check_arity
#define rb_check_arity(...) ((void)0)
#undef rb_obj_is_kind_of
#define rb_obj_is_kind_of(o, k) ((o) != Qnil)
#undef rb_enc_associate_index
#define rb_enc_associate_index(...) ((void)0)
#undef rb_funcall
#define rb_funcall(...) Qnil
#undef INT2NUM
#undef INT2FIX
#undef ULONG2NUM
#undef NUM2ULONG
VALUE gr_ssl_integer(long);
#define INT2NUM gr_ssl_integer
#define INT2FIX gr_ssl_integer
#define ULONG2NUM gr_ssl_integer
#define NUM2ULONG(v) ((unsigned long)gr_ssl_num(v))
VALUE gr_ssl_line(char *);
VALUE gr_ssl_output(BIO *);
VALUE gr_ssl_oid(const ASN1_OBJECT *);
VALUE gr_ssl_asn1_string(const ASN1_STRING *);
VALUE gr_ssl_array(void);
VALUE gr_ssl_push(VALUE, VALUE);
VALUE gr_ssl_triplet(VALUE, VALUE, VALUE);
#define ossl_buf2str gr_ssl_line
#define ossl_membio2str gr_ssl_output
#define ossl_asn1obj_to_string gr_ssl_oid
#define asn1str_to_str gr_ssl_asn1_string
#undef rb_ary_new_capa
#undef rb_ary_push
#undef rb_ary_new_from_args
#define rb_ary_new_capa(n) gr_ssl_array()
#define rb_ary_push gr_ssl_push
#define rb_ary_new_from_args(n, ...) GR_NAME_ARRAY_##n(__VA_ARGS__)
#define GR_NAME_ARRAY_2(a, b) Qnil
#define GR_NAME_ARRAY_3 gr_ssl_triplet
#undef rb_get_kwargs
#undef rb_scan_args
// The adapter normalizes add_entry to three positional arguments plus
// a pair of explicit loc and set values, including their defaults.
#define rb_scan_args(c, a, f, ...) gr_name_scan(c, a, (VALUE *[]){__VA_ARGS__})
static inline int gr_name_scan(int n, VALUE *args, VALUE **out) {
  for (int i = 0; i < n; i++)
    *out[i] = args[i];
  return n;
}
#undef Qundef
#define Qundef Qnil
#define rb_get_kwargs(opts, ids, req, opt, out) memcpy(out, (void *)(opts), 2 * sizeof(VALUE))
static VALUE ossl_x509name_add_entry(int, VALUE *, VALUE);
static VALUE ossl_x509name_to_s(int, VALUE *, VALUE);
static VALUE ossl_x509name_to_utf8(VALUE);
static VALUE ossl_x509name_to_der(VALUE);
static VALUE ossl_x509name_to_a(VALUE);
static VALUE ossl_x509name_hash(VALUE);
static VALUE ossl_x509name_hash_old(VALUE);
static VALUE ossl_x509name_cmp(VALUE, VALUE);

VALUE gr_name_add(X509_NAME *name, VALUE *args) {
  VALUE argv[] = {args[0], args[1], args[2], (VALUE)(args + 3)};
  ossl_x509name_add_entry(4, argv, (VALUE)name);
  return ossl_x509name_to_der((VALUE)name);
}
VALUE gr_name_get(X509_NAME *name, int op, VALUE arg, X509_NAME *other) {
  VALUE self = (VALUE)name;
  switch (op) {
    case 0: return ossl_x509name_to_der(self);
    case 1: return ossl_x509name_to_s(1, &arg, self);
    case 2: return ossl_x509name_to_utf8(self);
    case 3: return ossl_x509name_to_a(self);
    case 4: return ossl_x509name_hash(self);
    case 5: return ossl_x509name_hash_old(self);
    case 6: return ossl_x509name_cmp(self, (VALUE)other);
    default: gr_ssl_fail(0);
  }
}
