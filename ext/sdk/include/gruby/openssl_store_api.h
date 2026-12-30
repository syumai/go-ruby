// Only a live, SDK-owned X509_STORE_CTX is passed to these upstream methods.
#include "openssl_api.h"
#undef rb_str_new_cstr
#define rb_str_new_cstr(s) gr_ssl_new((s), strlen(s))
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(obj, type, desc, ptr) ((ptr) = (type *)(obj))
VALUE gr_tls_number(int);
#undef INT2NUM
#define INT2NUM(n) gr_tls_number(n)

static VALUE ossl_x509stctx_get_err(VALUE);
static VALUE ossl_x509stctx_get_err_string(VALUE);
static VALUE ossl_x509stctx_get_err_depth(VALUE);
void gr_store_result(X509_STORE_CTX *ctx, VALUE *result) {
  result[0] = ossl_x509stctx_get_err((VALUE)ctx);
  result[1] = ossl_x509stctx_get_err_string((VALUE)ctx);
  result[2] = ossl_x509stctx_get_err_depth((VALUE)ctx);
}
