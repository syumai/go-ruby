#ifndef GRUBY_VALUES_H
#define GRUBY_VALUES_H
#include <stdarg.h>

#define T_STRING 's'
#define T_ARRAY 'A'
#define T_HASH 'H'
#define T_FALSE 'f'
#define T_TRUE 't'
#define T_NIL 'n'
static inline int TYPE(VALUE v) { return v ? v->type : T_NIL; }
#define RB_TYPE_P(v, t) (TYPE(v) == (t))
static inline int RTEST(VALUE v) { return v != Qnil && v != Qfalse; }
#define rb_eArgError rb_define_class("ArgumentError", rb_cObject)
#define rb_eRuntimeError rb_define_class("RuntimeError", rb_cObject)
#define rb_eTypeError rb_define_class("TypeError", rb_cObject)
#define rb_cEncoding rb_define_class("Encoding", rb_cObject)
#define rb_mKernel Qnil
#define rb_intern(s) (s)
#define ID2SYM(s) g_symbol(s)
#define rb_const_get(owner, id) g_namespace(owner, id, 0)

static inline _Noreturn void rb_raise(VALUE klass, const char *fmt, ...) {
  va_list ap;
  va_start(ap, fmt);
  char *buf = gruby_sdk_state.error;
  size_t cap = sizeof(gruby_sdk_state.error);
  int len = snprintf(buf, cap, "%s\n", RSTRING_PTR(klass));
  if (len > 0 && (size_t)len < cap)
    vsnprintf(buf + len, cap - len, fmt, ap);
  va_end(ap);
  g_fail();
}
#define Check_Type(v, t)                                                       \
  do {                                                                         \
    if (!RB_TYPE_P(v, t))                                                      \
      rb_raise(rb_eTypeError, "unexpected argument type");                     \
  } while (0)
#define StringValue(v) g_string(v)
#define rb_memerror() g_fail()
#define rb_warn(...) fprintf(stderr, __VA_ARGS__)
#define INT2FIX INT2NUM
#define FIX2INT NUM2INT
#define NUM2LL g_integer
#define NUM2ULL(v) ((unsigned long long)g_integer(v))
#define NUM2UINT(v) ((unsigned int)g_integer(v))
#define UINT2NUM(v) g_num((unsigned int)(v))
#define ULONG2NUM ULL2NUM
static inline VALUE ULL2NUM(uint64_t n) {
  VALUE v = g_num((int64_t)n);
  if (n > INT64_MAX)
    v->type = 'U';
  return v;
}
static inline VALUE rb_float_new(double n) {
  VALUE v = g_value_new('d');
  v->real = n;
  return v;
}
static inline double NUM2DBL(VALUE v) {
  if (TYPE(v) == 'd')
    return v->real;
  if (!RB_INTEGER_TYPE_P(v))
    rb_raise(rb_eTypeError, "expected a number");
  return v->type == 'U' ? (double)NUM2ULL(v) : (double)g_integer(v);
}
static inline void *g_alloc(size_t size, size_t count) {
  if (!size || count > SIZE_MAX / size)
    g_fail();
  void *p = malloc(size * count);
  if (!p)
    g_fail();
  return p;
}
static inline void *ruby_xmalloc(size_t size) {
  return g_alloc(1, size ? size : 1);
}
#define xmalloc ruby_xmalloc
#define xfree free
#define ALLOC_N(type, n) ((type *)g_alloc(sizeof(type), n))
static inline VALUE rb_ary_new2(long capacity) {
  if (capacity < 0 || capacity > 4096 - gruby_sdk_state.used)
    g_fail();
  VALUE a = g_value_new(T_ARRAY);
  a->capacity = capacity;
  a->items = gruby_sdk_state.slots + gruby_sdk_state.used;
  gruby_sdk_state.used += capacity;
  return a;
}
#define rb_ary_new() rb_ary_new2(0)
static inline VALUE g_push(VALUE a, VALUE item) {
  if (a->len >= a->capacity) {
    size_t capacity = a->capacity ? 2 * a->capacity : 4;
    VALUE larger = rb_ary_new2(capacity);
    memcpy(larger->items, a->items, a->len * sizeof(VALUE));
    a->items = larger->items;
    a->capacity = capacity;
  }
  a->items[a->len++] = item;
  return a;
}
static inline VALUE g_array(VALUE a) {
  Check_Type(a, T_ARRAY);
  return a;
}
#define RARRAY_LEN(a) ((long)g_array(a)->len)
#define RARRAY_PTR(a) (g_array(a)->items)
static inline VALUE rb_ary_push(VALUE a, VALUE item) {
  if (g_array(a)->frozen)
    rb_raise(rb_define_class("FrozenError", rb_cObject), "frozen array");
  return g_push(a, item);
}
static inline VALUE g_lookup(VALUE h, const char *key) {
  Check_Type(h, T_HASH);
  for (size_t i = 0; i < h->len; i += 2)
    if (!strcmp(StringValueCStr(h->items[i]), key))
      return h->items[i + 1];
  return Qnil;
}
#include "objects.h"

// Fixed required and optional arguments, optionally followed by a keyword hash.
static inline int rb_scan_args(int argc, VALUE *argv, const char *fmt, ...) {
  if (*fmt < '0' || *fmt > '9')
    g_fail();
  int required = *fmt++ - '0';
  int total = required;
  if (*fmt >= '0' && *fmt <= '9')
    total += *fmt++ - '0';
  int kwargs = *fmt == ':';
  if (*(fmt + kwargs))
    g_fail();
  VALUE opts = Qnil;
  if (kwargs && argc > required && TYPE(argv[argc - 1]) == T_HASH)
    opts = argv[--argc];
  if (argc < required || argc > total)
    rb_raise(rb_eArgError, "wrong number of arguments");
  va_list ap;
  va_start(ap, fmt);
  for (int i = 0; i < total; i++)
    *va_arg(ap, VALUE *) = i < argc ? argv[i] : Qnil;
  if (kwargs)
    *va_arg(ap, VALUE *) = opts;
  va_end(ap);
  return argc;
}
static inline VALUE rb_utf8_str_new(const void *ptr, long n) {
  VALUE v = rb_str_new(ptr, n);
  v->encoding = 'u';
  return v;
}
static inline VALUE rb_str_buf_new(long capacity) {
  VALUE v = rb_str_new(NULL, capacity);
  v->capacity = capacity;
  v->len = 0;
  v->ptr[0] = 0;
  return v;
}
static inline void rb_str_modify(VALUE v) {
  if (g_string(v)->frozen)
    rb_raise(rb_define_class("FrozenError", rb_cObject),
             "can't modify frozen String");
}
#define OBJ_FROZEN(v) ((v) && (v)->frozen)
static inline VALUE rb_str_cat(VALUE v, const char *ptr, long n) {
  rb_str_modify(v);
  if (v->borrowed && n)
    rb_raise(rb_eRuntimeError, "cannot resize a borrowed guest string");
  if (n < 0 || n > 65535 || RSTRING_LEN(v) + n > 65535)
    g_fail();
  size_t len = v->len + n;
  if (len > v->capacity) {
    VALUE buf = rb_str_new(NULL, len + 1);
    memcpy(buf->ptr, v->ptr, v->len);
    v->ptr = buf->ptr;
    v->capacity = len + 1;
  }
  memmove(v->ptr + v->len, ptr, n);
  v->len = len;
  v->ptr[len] = 0;
  return v;
}
// Only resumable methods can consult the live guest object.
static inline int rb_respond_to(VALUE obj, ID id) {
  if (gruby_sdk_state.callback) {
    VALUE name = ID2SYM(id);
    return RTEST(gruby_sdk_state.callback(obj, "respond_to?", 1, &name));
  }
  return TYPE(obj) == T_STRING && !strcmp(id, "encoding");
}
static inline VALUE rb_funcall(VALUE obj, ID id, int argc, ...) {
  if (gruby_sdk_state.callback) {
    if (argc < 0 || argc > 64)
      g_fail();
    VALUE args[64];
    va_list ap;
    va_start(ap, argc);
    for (int i = 0; i < argc; i++)
      args[i] = va_arg(ap, VALUE);
    va_end(ap);
    return gruby_sdk_state.callback(obj, id, argc, args);
  }
  if (!argc && TYPE(obj) == T_HASH)
    return g_lookup(obj, id);
  if (!argc && rb_respond_to(obj, id))
    return g_num(obj->encoding);
  if (argc == 1 && TYPE(obj) == T_STRING && !strcmp(id, "force_encoding")) {
    va_list ap;
    va_start(ap, argc);
    VALUE enc = va_arg(ap, VALUE);
    va_end(ap);
    obj->encoding = (char)g_integer(enc);
    return obj;
  }
  g_fail();
}
static inline VALUE rb_funcallv(VALUE obj, ID id, int argc, const VALUE *args) {
  if (argc < 0 || argc > 64 || (argc && !args))
    g_fail();
  if (gruby_sdk_state.callback)
    return gruby_sdk_state.callback(obj, id, argc, args);
  if (!argc)
    return rb_funcall(obj, id, 0);
  if (argc == 1)
    return rb_funcall(obj, id, 1, args[0]);
  g_fail();
}
static inline int rb_block_given_p(void) {
  return gruby_sdk_state.block != Qnil;
}
static inline VALUE rb_block_proc(void) {
  if (!rb_block_given_p())
    rb_raise(rb_eArgError, "tried to create Proc object without a block");
  return gruby_sdk_state.block;
}
static inline VALUE rb_yield_values2(int count, const VALUE *values) {
  if (!rb_block_given_p())
    rb_raise(rb_define_class("LocalJumpError", rb_cObject), "no block given");
  return rb_funcallv(rb_block_proc(), "call", count, values);
}
static inline VALUE rb_yield(VALUE item) {
  return rb_yield_values2(1, &item);
}
static inline VALUE rb_yield_values(int count, ...) {
  if (count < 0 || count > 64)
    g_fail();
  VALUE args[64];
  va_list ap;
  va_start(ap, count);
  for (int i = 0; i < count; i++)
    args[i] = va_arg(ap, VALUE);
  va_end(ap);
  return rb_yield_values2(count, args);
}
static inline VALUE rb_obj_as_string(VALUE v) {
  if (!v)
    return rb_str_new_cstr("");
  if (v == Qtrue || v == Qfalse)
    return rb_str_new_cstr(v == Qtrue ? "true" : "false");
  if (RB_INTEGER_TYPE_P(v)) {
    char buf[32];
    if (v->type == 'U')
      snprintf(buf, sizeof(buf), "%llu", NUM2ULL(v));
    else
      snprintf(buf, sizeof(buf), "%lld", (long long)g_integer(v));
    return rb_str_new_cstr(buf);
  }
  return g_string(v);
}
// Private table hash for extensions that use st_hash for bucket selection.
static inline size_t st_hash(const void *data, size_t n, size_t seed) {
  const unsigned char *p = data;
  while (n--)
    seed = (seed * 33) ^ *p++;
  return seed;
}
#endif
