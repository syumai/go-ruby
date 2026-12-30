#ifndef GRUBY_OBJECTS_H
#define GRUBY_OBJECTS_H

#define T_SYMBOL 'Y'
#define T_DATA 'D'
#define RARRAY_AREF(a, i) rb_ary_entry(a, i)
#define RARRAY_CONST_PTR(a) RARRAY_PTR(a)
#define RHASH_SIZE(h) ((h)->len / 2)
static inline void rb_check_frozen(VALUE v) {
  if (v && v->frozen)
    rb_raise(rb_define_class("FrozenError", rb_cObject),
             "can't modify frozen object");
}
static inline VALUE rb_ary_entry(VALUE a, long i) {
  long n = RARRAY_LEN(a);
  if (i < 0)
    i += n;
  return i < 0 || i >= n ? Qnil : a->items[i];
}
static inline void rb_ary_store(VALUE a, long i, VALUE x) {
  long n = RARRAY_LEN(a);
  rb_check_frozen(a);
  if (i < 0)
    i += n;
  if (i < 0)
    rb_raise(rb_define_class("IndexError", rb_cObject), "index too small");
  if (i >= 4096)
    g_fail();
  while (a->len <= (size_t)i)
    rb_ary_push(a, Qnil);
  a->items[i] = x;
}
static inline VALUE rb_ary_pop(VALUE a) {
  rb_check_frozen(g_array(a));
  return a->len ? a->items[--a->len] : Qnil;
}
static inline VALUE rb_ary_clear(VALUE a) {
  rb_check_frozen(g_array(a));
  a->len = 0;
  return a;
}
#define rb_ary_new_capa rb_ary_new2
#define rb_ary_new4 rb_ary_new_from_values
#define rb_ary_new3 rb_ary_new_from_args
#define rb_ary_modify(a) rb_check_frozen(g_array(a))
static inline VALUE rb_ary_new_from_values(long count, const VALUE *values) {
  VALUE a = rb_ary_new2(count);
  for (long i = 0; i < count; i++)
    g_push(a, values[i]);
  return a;
}
static inline VALUE rb_ary_new_from_args(long count, ...) {
  VALUE a = rb_ary_new2(count);
  va_list ap;
  va_start(ap, count);
  for (long i = 0; i < count; i++)
    g_push(a, va_arg(ap, VALUE));
  va_end(ap);
  return a;
}
static inline VALUE rb_ary_shift(VALUE a) {
  rb_ary_modify(a);
  if (!a->len)
    return Qnil;
  VALUE first = a->items[0];
  memmove(a->items, a->items + 1, --a->len * sizeof(VALUE));
  return first;
}
static inline VALUE rb_ary_unshift(VALUE a, VALUE item) {
  rb_ary_push(a, Qnil);
  memmove(a->items + 1, a->items, (a->len - 1) * sizeof(VALUE));
  a->items[0] = item;
  return a;
}
static inline VALUE g_symbol(const char *s) {
  VALUE v = rb_str_new_cstr(s);
  v->type = T_SYMBOL;
  return v;
}
typedef struct {
  VALUE left[16], right[16];
  unsigned remaining;
} g_comparison;
static inline int g_equal_depth(VALUE a, VALUE b, int depth, g_comparison *ctx) {
  if (!ctx->remaining--)
    g_fail();
  if (a == b)
    return 1;
  if (TYPE(a) != TYPE(b))
    return 0;
  if (TYPE(a) == T_STRING || TYPE(a) == T_SYMBOL)
    return a->len == b->len && !memcmp(a->ptr, b->ptr, a->len);
  if (RB_INTEGER_TYPE_P(a))
    return a->number == b->number;
  if (TYPE(a) == T_ARRAY || TYPE(a) == T_HASH) {
    for (int i = 0; i < depth; i++)
      if (ctx->left[i] == a && ctx->right[i] == b)
        return 1;
    if (a->len != b->len || depth >= 16)
      return 0;
    ctx->left[depth] = a;
    ctx->right[depth] = b;
    if (TYPE(a) == T_ARRAY) {
      for (size_t i = 0; i < a->len; i++)
        if (!g_equal_depth(a->items[i], b->items[i], depth + 1, ctx))
          return 0;
    } else {
      for (size_t i = 0; i < a->len; i += 2) {
        size_t j = 0;
        while (j < b->len &&
               !g_equal_depth(a->items[i], b->items[j], depth + 1, ctx))
          j += 2;
        if (j == b->len || !g_equal_depth(a->items[i + 1], b->items[j + 1],
                                          depth + 1, ctx))
          return 0;
      }
    }
    return 1;
  }
  if (TYPE(a) == 'd')
    return a->real == b->real;
  return 0;
}
static inline VALUE rb_hash_new(void) {
  VALUE h = rb_ary_new();
  h->type = T_HASH;
  return h;
}
static inline size_t g_position(VALUE h, VALUE key) {
  Check_Type(h, T_HASH);
  g_comparison ctx = {.remaining = 65536};
  for (size_t i = 0; i < h->len; i += 2)
    if (g_equal_depth(h->items[i], key, 0, &ctx))
      return i;
  return h->len;
}
static inline VALUE rb_hash_lookup2(VALUE h, VALUE key, VALUE fallback) {
  size_t i = g_position(h, key);
  return i < h->len ? h->items[i + 1] : fallback;
}
#define rb_hash_aref(h, k) rb_hash_lookup2(h, k, Qnil)
#define rb_hash_lookup rb_hash_aref
static inline VALUE rb_hash_aset(VALUE h, VALUE key, VALUE value) {
  rb_check_frozen(h);
  size_t i = g_position(h, key);
  if (i == h->len) {
    g_push(h, key);
    g_push(h, value);
  } else
    h->items[i + 1] = value;
  return value;
}
static inline VALUE rb_hash_delete(VALUE h, VALUE key) {
  rb_check_frozen(h);
  size_t i = g_position(h, key);
  if (i == h->len)
    return Qnil;
  VALUE v = h->items[i + 1];
  h->len -= 2;
  memmove(h->items + i, h->items + i + 2, (h->len - i) * sizeof(VALUE));
  return v;
}
static inline VALUE rb_hash_clear(VALUE h) {
  Check_Type(h, T_HASH);
  rb_check_frozen(h);
  h->len = 0;
  return h;
}

enum { ST_CONTINUE, ST_STOP, ST_DELETE };
static inline void rb_hash_foreach(VALUE h, int (*visit)(VALUE, VALUE, VALUE),
                                   VALUE arg) {
  Check_Type(h, T_HASH);
  for (size_t i = 0; i < h->len;) {
    size_t before = h->len;
    VALUE key = h->items[i];
    int status = visit(key, h->items[i + 1], arg);
    if (status == ST_STOP)
      return;
    if (h->len != before)
      rb_raise(rb_eRuntimeError, "hash changed during iteration");
    if (status == ST_DELETE)
      rb_hash_delete(h, key);
    else
      i += 2;
  }
}

// Only self-contained structs can survive guest GC and memory relocation.
typedef struct rb_data_type_struct {
  const char *wrap_struct_name;
  struct {
    void (*dmark)(void *);
    void (*dfree)(void *);
    size_t (*dsize)(const void *);
    void (*dcompact)(void *);
    void *reserved[1];
  } function;
  const struct rb_data_type_struct *parent;
  void *data;
  uintptr_t flags;
} rb_data_type_t;
#define RUBY_TYPED_FREE_IMMEDIATELY 1
#define RUBY_TYPED_DEFAULT_FREE free
#define rb_define_alloc_func(klass, fn)                                        \
  rb_define_singleton_method(klass, "__gruby_allocate", fn, 0)
static inline VALUE g_make_data(VALUE klass, const rb_data_type_t *t,
                                size_t size) {
  if (t->function.dmark || t->function.dcompact ||
      (t->function.dfree && t->function.dfree != free))
    rb_raise(rb_eTypeError, "native callbacks cannot outlive the guest call");
  if (size > 65535 || !t->wrap_struct_name)
    g_fail();
  VALUE v = g_value_new(T_DATA);
  v->klass = klass->ptr;
  v->tag = t->wrap_struct_name;
  v->len = size;
  size_t alignment = _Alignof(max_align_t);
  gruby_sdk_state.offset =
      (gruby_sdk_state.offset + alignment - 1) & ~(alignment - 1);
  if (gruby_sdk_state.offset + size > sizeof(gruby_sdk_state.strings))
    g_fail();
  v->ptr = gruby_sdk_state.strings + gruby_sdk_state.offset;
  memset(v->ptr, 0, size);
  gruby_sdk_state.offset += size;
  return v;
}
#define TypedData_Make_Struct(klass, type, desc, var)                          \
  ({                                                                           \
    VALUE g_obj_ = g_make_data(klass, desc, sizeof(type));                     \
    (var) = (type *)g_obj_->ptr;                                               \
    g_obj_;                                                                    \
  })
static inline int rb_typeddata_is_kind_of(VALUE v, const rb_data_type_t *t) {
  return TYPE(v) == T_DATA && !strcmp(v->tag, t->wrap_struct_name);
}
static inline void *g_get_data(VALUE v, const rb_data_type_t *t, size_t size) {
  if (!rb_typeddata_is_kind_of(v, t) || v->len != size)
    rb_raise(rb_eTypeError, "incompatible native data");
  return v->ptr;
}
#define TypedData_Get_Struct(v, type, t, var)                                  \
  ((var) = (type *)g_get_data(v, t, sizeof(type)))
#define RTYPEDDATA_DATA(v) ((void *)(v)->ptr)
// Ruby owns the array and marks its elements. Slot numbers may be stored
// in the payload. VALUE pointers expire when this invocation returns.
static inline VALUE gruby_ref_get(VALUE obj, long index) {
  Check_Type(obj, T_DATA);
  if (!obj->roots || index < 0)
    g_fail();
  return rb_ary_entry(obj->roots, index);
}
static inline void gruby_ref_set(VALUE obj, long index, VALUE item) {
  Check_Type(obj, T_DATA);
  rb_check_frozen(obj);
  if (!obj->roots || index < 0 || index >= 4096)
    g_fail();
  rb_ary_store(obj->roots, index, item);
}

// Return this value as the final operation of a method. Ruby dispatches
// after native code has returned and all borrowed pointers have expired.
static inline VALUE gruby_return_call(VALUE receiver, ID method, int n,
                                      const VALUE *args) {
  if (n < 0 || n > 64)
    g_fail();
  VALUE call = rb_ary_new_from_args(2, receiver, g_symbol(method));
  for (int i = 0; i < n; i++)
    rb_ary_push(call, args[i]);
  call->type = 'C';
  return call;
}
#endif
