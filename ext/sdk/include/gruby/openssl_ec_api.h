// Only SDK-owned keys, groups and points are passed to this translation unit.
#include "openssl_api.h"
#undef GetPKey
#define GetPKey(v, key) ((key) = (EVP_PKEY *)(v))
#undef TypedData_Get_Struct
// Group and input point receivers are native pointers. The upstream
// constructor allocates its result into an initially empty scratch slot.
void **gr_ec_result(void);
static void *gr_ec_receiver(VALUE v) {
  return v == (VALUE)gr_ec_result() ? *gr_ec_result() : (void *)v;
}
#define TypedData_Get_Struct(o, t, d, p) ((p) = (t *)gr_ec_receiver(o))
#undef RTYPEDDATA_DATA
#define RTYPEDDATA_DATA(o) (*(void **)(o))
#undef ossl_want_uninitialized
#define ossl_want_uninitialized(o, type) do { if (RTYPEDDATA_DATA(o)) gr_ssl_fail(0); } while (0)
#undef rb_obj_alloc
#define rb_obj_alloc(klass) ((VALUE)gr_ec_result())
#undef rb_ivar_set
#define rb_ivar_set(...) ((void)0)
#undef RB_TYPE_P
#define RB_TYPE_P(v, type) 0
#undef SYMBOL_P
#define SYMBOL_P(v) ((v) == sym_GFp)
#define ossl_obj2bio(v) (gr_ssl_fail(0), (BIO *)NULL)
static VALUE sym_GFp = 1;
#undef rb_attr_get
#define rb_attr_get(obj, id) ((VALUE)gr_ec_group())
#undef ossl_bn_ctx
#define ossl_bn_ctx gr_ec_bn_ctx()
EC_GROUP *gr_ec_group(void);
BN_CTX *gr_ec_bn_ctx(void);
#undef GetBNPtr
#define GetBNPtr(v) ((BIGNUM *)(v))
BIGNUM *gr_key_param_bn(const BIGNUM *);
#define ossl_bn_new(n) ((VALUE)gr_key_param_bn(n))
VALUE gr_ssl_array(void);
VALUE gr_ec_push(VALUE, VALUE);
VALUE gr_ssl_output(BIO *);
VALUE gr_key_info(int);
#define ossl_membio2str gr_ssl_output
#undef rb_ary_new2
#undef rb_ary_push
#undef rb_str_new2
#undef rb_str_new_cstr
#undef INT2NUM
#define rb_ary_new2(n) gr_ssl_array()
#define rb_ary_push gr_ec_push
#define rb_str_new2(s) gr_ssl_new((s), strlen(s))
#define rb_str_new_cstr rb_str_new2
#define INT2NUM gr_key_info
// EC_get_builtin_curves returns a provider-dependent list. Bound the
// upstream stack allocation before converting the number of entries.
static int gr_ec_count(size_t count) {
  if (!count || count > 512) gr_ssl_fail(0);
  return (int)count;
}
#undef rb_long2int
#define rb_long2int gr_ec_count
#undef ALLOCA_N
#define ALLOCA_N(t, n) ((t *)__builtin_alloca(sizeof(t) * gr_ec_count(n)))

// The SDK does not invoke Init_ossl_pkey_ec or share MRI's symbol table.
static VALUE sym_uncompressed = POINT_CONVERSION_UNCOMPRESSED;
static VALUE sym_compressed = POINT_CONVERSION_COMPRESSED;
static VALUE sym_hybrid = POINT_CONVERSION_HYBRID;
static VALUE ossl_ec_key_check_key(VALUE);
static VALUE ossl_s_builtin_curves(VALUE);
static VALUE ossl_ec_group_get_curve_name(VALUE);
static VALUE ossl_ec_group_get_seed(VALUE);
static VALUE ossl_ec_group_get_degree(VALUE);
static VALUE ossl_ec_group_get_order(VALUE);
static VALUE ossl_ec_group_get_cofactor(VALUE);
static VALUE ossl_ec_group_to_der(VALUE);
static VALUE ossl_ec_group_to_pem(VALUE);
static VALUE ossl_ec_point_invert(VALUE);
static VALUE ossl_ec_point_is_on_curve(VALUE);
static VALUE ossl_ec_point_to_octet_string(VALUE, VALUE);

VALUE gr_ec_curves(void) { return ossl_s_builtin_curves(Qnil); }
VALUE gr_ec_check(EVP_PKEY *key) { return ossl_ec_key_check_key((VALUE)key); }
VALUE gr_ec_field(int op) {
  VALUE group = (VALUE)gr_ec_group();
  switch (op) {
  case 0: return ossl_ec_group_get_curve_name(group);
  case 1: return ossl_ec_group_to_der(group);
  case 2: return ossl_ec_group_to_pem(group);
  case 3: return ossl_ec_group_get_seed(group);
  case 4: return ossl_ec_group_get_degree(group);
  case 5: return ossl_ec_group_get_order(group);
  case 6: return ossl_ec_group_get_cofactor(group);
  default: gr_ssl_fail(0);
  }
}
VALUE gr_ec_octets(EC_POINT *point, int form, int invert) {
  if (invert) ossl_ec_point_invert((VALUE)point);
  if (ossl_ec_point_is_on_curve((VALUE)point) != Qtrue) gr_ssl_fail(0);
  return ossl_ec_point_to_octet_string((VALUE)point, form);
}

static VALUE ossl_ec_group_initialize(int, VALUE *, VALUE);
static VALUE ossl_ec_group_set_generator(VALUE, VALUE, VALUE, VALUE);
static VALUE ossl_ec_point_initialize(int, VALUE *, VALUE);
static VALUE ossl_ec_point_is_at_infinity(VALUE);
static VALUE ossl_ec_point_set_to_infinity(VALUE);
static VALUE ossl_ec_point_add(VALUE, VALUE);
static VALUE ossl_ec_point_mul(int, VALUE *, VALUE);

// Four-argument prime-field constructor. All BNs belong to the SDK.
EC_GROUP *gr_ec_prime(BIGNUM *p, BIGNUM *a, BIGNUM *b) {
  void *out = NULL;
  VALUE params[] = {sym_GFp, (VALUE)p, (VALUE)a, (VALUE)b};
  ossl_ec_group_initialize(4, params, (VALUE)&out);
  return out;
}

EC_POINT *gr_ec_decode(VALUE octets) {
  void *out = NULL;
  VALUE params[] = {(VALUE)gr_ec_group(), octets};
  ossl_ec_point_initialize(2, params, (VALUE)&out);
  return out;
}

void gr_ec_generator(EC_POINT *generator, BIGNUM *order, BIGNUM *cofactor) {
  ossl_ec_group_set_generator((VALUE)gr_ec_group(), (VALUE)generator, (VALUE)order, (VALUE)cofactor);
}

VALUE gr_ec_operation(EC_POINT *point, int op, EC_POINT *other, BIGNUM *a, BIGNUM *b) {
  VALUE receiver = (VALUE)point;
  VALUE params[] = {(VALUE)a, (VALUE)b};
  switch (op) {
  case 0: return ossl_ec_point_is_at_infinity(receiver);
  case 1: return ossl_ec_point_is_on_curve(receiver);
  case 2: ossl_ec_point_set_to_infinity(receiver); break;
  case 3: receiver = ossl_ec_point_add(receiver, (VALUE)other); break;
  case 4: receiver = ossl_ec_point_mul(2, params, receiver); break;
  default: gr_ssl_fail(0);
  }
  return ossl_ec_point_to_octet_string(receiver, sym_uncompressed);
}
