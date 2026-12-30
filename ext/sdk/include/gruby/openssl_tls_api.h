// Only the SDK dispatcher supplies the SSL pointer, never a guest VALUE.
#include "openssl_api.h"
#undef rb_str_new_cstr
static inline VALUE gr_tls_string(const char *s) { return gr_ssl_new(s, strlen(s)); }
#define rb_str_new_cstr(s) gr_tls_string(s)
#undef GetSSL
#define GetSSL(obj, ptr) ((ptr) = (SSL *)(obj))
VALUE gr_tls_number(int);
#undef INT2NUM
#define INT2NUM(n) gr_tls_number(n)
static VALUE ossl_ssl_get_version(VALUE);
static VALUE ossl_ssl_pending(VALUE);
VALUE gr_tls_version(SSL *ssl) { return ossl_ssl_get_version((VALUE)ssl); }
VALUE gr_tls_pending(SSL *ssl) { return ossl_ssl_pending((VALUE)ssl); }
