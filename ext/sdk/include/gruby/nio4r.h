// Inline storage keeps TypedData relocatable. The guest owns the whole
// buffer and can change its bytes, so validate all offsets on every call.
#include <ruby.h>
#define SIZET2NUM ULONG2NUM
#define rb_eIOError rb_define_class("IOError", rb_cObject)
#define MARK_UNSET -1
#define GRUBY_NIO_MAX 16384
struct NIO_ByteBuffer {
  int position, limit, capacity, mark;
  char buffer[GRUBY_NIO_MAX];
};
static const rb_data_type_t NIO_ByteBuffer_type = {
    .wrap_struct_name = "NIO::ByteBuffer"};
static VALUE NIO_ByteBuffer_allocate(VALUE klass) {
  return g_make_data(klass, &NIO_ByteBuffer_type, sizeof(struct NIO_ByteBuffer));
}
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(v, type, t, var) \
  do { \
    (var) = (type *)g_get_data(v, t, sizeof(type)); \
    if ((var)->position < 0 || (var)->position > (var)->limit || \
        (var)->limit > (var)->capacity || (var)->capacity > GRUBY_NIO_MAX || \
        (var)->mark < -1 || (var)->mark > (var)->limit) \
      rb_raise(rb_eArgError, "invalid byte buffer"); \
  } while (0)
