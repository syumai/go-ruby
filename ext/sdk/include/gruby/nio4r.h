// nio4r uses a separately allocated char buffer. Keep the bytes inline in
// guest TypedData and reconstruct the pointer only in call-local scratch.
#define GRUBY_NIO_MAX 16384
static inline VALUE g_nio_wrap(VALUE klass, const rb_data_type_t *type, void *p, size_t n) {
  free(p);
  rb_data_type_t plain = {.wrap_struct_name = type->wrap_struct_name};
  return g_make_data(klass, &plain, n + GRUBY_NIO_MAX);
}
#define TypedData_Wrap_Struct(klass, t, p) g_nio_wrap(klass, t, p, sizeof(*(p)))

static inline void *g_nio_view(VALUE v, const rb_data_type_t *t, size_t n) {
  if (!rb_typeddata_is_kind_of(v, t) || v->len != n + GRUBY_NIO_MAX)
    rb_raise(rb_eTypeError, "invalid byte buffer");
  if (!v->payload) {
    char *scratch = g_data_storage(v->len);
    memcpy(scratch, v->ptr, v->len);
    v->payload = v->ptr;
    v->ptr = scratch;
    v->next_data = gruby_sdk_state.declared;
    gruby_sdk_state.declared = v;
    char *bytes = scratch + n;
    memcpy(scratch, &bytes, sizeof(bytes));
  }
  return v->ptr;
}
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(v, type, t, var) do { \
  _Static_assert(offsetof(type, buffer) == 0, "expected leading buffer"); \
  (var) = g_nio_view(v, t, sizeof(type)); \
  if ((var)->position < 0 || (var)->position > (var)->limit || \
      (var)->limit > (var)->capacity || (var)->capacity > GRUBY_NIO_MAX || \
      (var)->mark < -1 || (var)->mark > (var)->limit) \
    rb_raise(rb_eArgError, "invalid byte buffer"); \
} while (0)
#undef xmalloc
static inline void *g_nio_alloc(size_t n) {
  VALUE view = gruby_sdk_state.declared;
  if (!view) return ruby_xmalloc(n);
  if (n > GRUBY_NIO_MAX) rb_raise(rb_eArgError, "capacity outside SDK range");
  return view->ptr + view->len - GRUBY_NIO_MAX;
}
#define xmalloc g_nio_alloc
#undef rb_define_method
#define rb_define_method(m,n,f,a) do { \
  if (strcmp(n, "each")) \
    g_define(m, (!strcmp(n,"inspect") || !strcmp(n,"read_from") || !strcmp(n,"write_to")) ? "__native_" n : n, (g_func)(f), a, 2); \
} while (0)
// Format the guest-owned offsets only. Never expose the native self pointer.
static inline VALUE g_nio_offsets(int position, int limit, int capacity) {
  char text[96];
  int len = snprintf(text, sizeof(text), "@position=%d @limit=%d @capacity=%d", position, limit, capacity);
  return rb_utf8_str_new(text, len);
}
#define rb_sprintf(fmt, klass, ptr, pos, lim, cap) g_nio_offsets(pos, lim, cap)
#undef StringValue
#define StringValue(v) Check_Type(v, T_STRING)
#undef NUM2INT
static inline int g_nio_int(VALUE value) {
  if (!RB_INTEGER_TYPE_P(value))
    rb_raise(rb_eTypeError, "expected Integer");
  if (value->number < INT32_MIN || value->number > INT32_MAX)
    rb_raise(rb_eArgError, "integer out of range");
  return (int)value->number;
}
#define NUM2INT(v) g_nio_int(v)
#undef rb_convert_type
#define rb_convert_type(v,...) (v)
#undef rb_io_descriptor
#define rb_io_descriptor(io) (io)
static inline ssize_t g_nio_read(VALUE io, char *dst, ssize_t n) {
  Check_Type(io, T_STRING);
  long len = RSTRING_LEN(io);
  if (len > n) rb_raise(rb_eArgError, "oversized read");
  memcpy(dst, RSTRING_PTR(io), (size_t)len);
  return len;
}
static inline ssize_t g_nio_write(VALUE io, ssize_t n) {
  long count = NUM2LONG(io);
  if (count < 0 || count > n) rb_raise(rb_eArgError, "invalid write count");
  return count;
}
#define read(io, dst, n) g_nio_read(io, dst, n)
#define write(io, src, n) g_nio_write(io, n)
