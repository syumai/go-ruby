// Compiled with ossl_ssl_session.c. Only the dispatcher creates these slots.
// No guest integer is interpreted as a host pointer.
#include "openssl_api.h"
typedef struct {
  SSL *socket;
  VALUE data;
} gr_session_input;
#undef rb_obj_is_kind_of
#undef rb_obj_is_instance_of
#undef GetSSL
#undef TypedData_Get_Struct
#undef RTYPEDDATA_DATA
#undef ossl_want_uninitialized
#undef ossl_str_adjust
#define rb_obj_is_kind_of(v, klass) (((gr_session_input *)(v))->socket != NULL)
#define rb_obj_is_instance_of(...) 0
#define GetSSL(v, ptr) ((ptr) = ((gr_session_input *)(v))->socket)
#define TypedData_Get_Struct(obj, type, desc, ptr) ((ptr) = (type *)(obj))
#define RTYPEDDATA_DATA(obj) (*(void **)(obj))
#define ossl_want_uninitialized(obj, type) do { if (RTYPEDDATA_DATA(obj)) gr_ssl_fail(0); } while (0)
#define ossl_str_adjust(s, p) gr_ssl_size(s, (char *)(p) - gr_ssl_ptr(s))
VALUE gr_ssl_output(BIO *);
#define ossl_membio2str gr_ssl_output
static BIO *gr_session_bio(gr_session_input *input) {
  BIO *bio = BIO_new_mem_buf(gr_ssl_ptr(input->data), RSTRING_LENINT(input->data));
  if (!bio) gr_ssl_fail(0);
  return bio;
}
#define ossl_obj2bio(v) gr_session_bio((gr_session_input *)*(v))

// Convert Time to and from integral seconds in the guest.
#undef rb_funcall
#undef TIMET2NUM
#undef NUM2TIMET
#undef LONG2NUM
#undef NUM2LONG
VALUE gr_session_number(long);
long gr_session_long(VALUE);
#define rb_funcall(obj, mid, argc, ...) ((VALUE[]){Qnil, __VA_ARGS__})[argc]
#define TIMET2NUM gr_session_number
#define NUM2TIMET gr_session_long
#define LONG2NUM gr_session_number
#define NUM2LONG gr_session_long

static VALUE ossl_ssl_session_initialize(VALUE, VALUE);
static VALUE ossl_ssl_session_initialize_copy(VALUE, VALUE);
static VALUE ossl_ssl_session_eq(VALUE, VALUE);
static VALUE ossl_ssl_session_get_time(VALUE);
static VALUE ossl_ssl_session_set_time(VALUE, VALUE);
static VALUE ossl_ssl_session_get_timeout(VALUE);
static VALUE ossl_ssl_session_set_timeout(VALUE, VALUE);
static VALUE ossl_ssl_session_get_id(VALUE);
static VALUE ossl_ssl_session_to_der(VALUE);
static VALUE ossl_ssl_session_to_pem(VALUE);
static VALUE ossl_ssl_session_to_text(VALUE);

SSL_SESSION *gr_session_read(SSL *socket, VALUE data) {
  gr_session_input input = {socket, data};
  void *slot = NULL;
  ossl_ssl_session_initialize((VALUE)&slot, (VALUE)&input);
  return slot;
}
SSL_SESSION *gr_session_copy(SSL_SESSION *original) {
  void *slot = NULL;
  ossl_ssl_session_initialize_copy((VALUE)&slot, (VALUE)original);
  return slot;
}
VALUE gr_session_call(SSL_SESSION *session, int op, VALUE arg, SSL_SESSION *other) {
  VALUE s = (VALUE)session;
  switch (op) {
  case 0: return ossl_ssl_session_to_der(s);
  case 1: return ossl_ssl_session_to_pem(s);
  case 2: return ossl_ssl_session_to_text(s);
  case 3: return ossl_ssl_session_get_id(s);
  case 4: return ossl_ssl_session_get_time(s);
  case 5: return ossl_ssl_session_get_timeout(s);
  case 6: ossl_ssl_session_set_time(s, arg); return ossl_ssl_session_to_der(s);
  case 7: ossl_ssl_session_set_timeout(s, arg); return ossl_ssl_session_to_der(s);
  case 8: return ossl_ssl_session_eq(s, (VALUE)other);
  default: gr_ssl_fail(0);
  }
}
