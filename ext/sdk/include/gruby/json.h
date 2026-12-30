// Parsed JSON is an acyclic value tree. Match JSON's default nesting
// limit on replies without increasing the guest argument depth.
#ifndef GR_JSON_GENERATOR
#define GRUBY_RESULT_DEPTH 100
#endif
#include <ruby.h>
#include <math.h>
static uintptr_t nil_word, no_word, yes_word;
_Noreturn void gr_json_error(void) {
  rb_raise(rb_eArgError, "unsupported JSON input or SDK frame exceeded");
}
#undef rb_intern
uintptr_t rb_intern(const char *name) {
  const char *keys[] = {"indent",   "space",     "space_before",
                        "array_nl", "object_nl", "strict"};
  for (int i = 0; i < 6; i++)
    if (!strcmp(keys[i], name))
      return 100 + i;
  return (uintptr_t)name;
}
static uintptr_t wrap(VALUE v) {
  return v == Qnil     ? nil_word
         : v == Qfalse ? no_word
         : v == Qtrue  ? yes_word
                       : (uintptr_t)v;
}
// Init_parser caches these constants across calls. Store immutable tokens,
// not VALUEs allocated in the transient SDK arena.
static const char positive_inf, negative_inf, not_number;
uintptr_t gr_json_const(const char *name) {
  if (!strcmp(name, "Infinity"))
    return (uintptr_t)&positive_inf;
  if (!strcmp(name, "MinusInfinity"))
    return (uintptr_t)&negative_inf;
  if (!strcmp(name, "NaN"))
    return (uintptr_t)&not_number;
  return nil_word;
}
static VALUE unwrap(uintptr_t v) {
  if (v == (uintptr_t)&positive_inf)
    return rb_float_new(INFINITY);
  if (v == (uintptr_t)&negative_inf)
    return rb_float_new(-INFINITY);
  if (v == (uintptr_t)&not_number)
    return rb_float_new(NAN);
  if (v == nil_word)
    return Qnil;
  if (v == no_word)
    return Qfalse;
  if (v == yes_word)
    return Qtrue;
  if (v < 4096)
    gr_json_error();
  return (VALUE)v;
}
static _Thread_local VALUE options;
char gr_json_tag(uintptr_t w) {
  return w == (uintptr_t)&options ? T_HASH : TYPE(unwrap(w));
}
long gr_json_len(uintptr_t w) {
  if (w == (uintptr_t)&options)
    return 6;
  VALUE v = unwrap(w);
  if (!v)
    gr_json_error();
  return TYPE(v) == T_HASH ? RHASH_SIZE(v) : v->len;
}
char *gr_json_ptr(uintptr_t w) {
  VALUE v = unwrap(w);
  if (TYPE(v) != T_STRING && TYPE(v) != T_SYMBOL)
    gr_json_error();
  return v->ptr;
}
uintptr_t gr_json_new(const char *p, long n) {
  if (n < 0 || n > 65536)
    gr_json_error();
  return wrap(rb_utf8_str_new(p, n));
}
void *gr_json_resize(void *p, size_t n, size_t size, size_t old) {
  if (!size || n > 131072 / size || old > 131072 / size)
    gr_json_error();
  void *q = g_data_storage(n * size);
  if (p)
    memcpy(q, p, (old < n ? old : n) * size);
  return q;
}
#ifdef GR_JSON_GENERATOR
long gr_json_int(uintptr_t v) { return NUM2LONG(unwrap(v)); }
double gr_json_float(uintptr_t v) { return NUM2DBL(unwrap(v)); }
uintptr_t gr_json_item(uintptr_t v, long i) {
  return wrap(rb_ary_entry(unwrap(v), i));
}
void gr_json_each(uintptr_t w, int (*visit)(uintptr_t, uintptr_t, uintptr_t),
                  uintptr_t a) {
  if (w == (uintptr_t)&options) {
    visit(105, yes_word, a);
    if (options)
      for (int i = 0; i < 5; i++) {
        VALUE v = rb_ary_entry(options, i);
        if (v) {
          Check_Type(v, T_STRING);
          visit(100 + i, wrap(v), a);
        }
      }
    return;
  }
  VALUE h = unwrap(w);
  Check_Type(h, T_HASH);
  for (size_t i = 0; i < h->len; i += 2)
    visit(wrap(h->items[i]), wrap(h->items[i + 1]), a);
}
typedef uintptr_t (*writer)(uintptr_t, uintptr_t, uintptr_t, uintptr_t);
static writer generate;
static VALUE g_format(VALUE self, VALUE obj, VALUE opts) {
  if (opts)
    Check_Type(opts, T_ARRAY);
  options = opts;
  return unwrap(generate(nil_word, wrap(obj), (uintptr_t)&options, nil_word));
}
static VALUE g_generate(VALUE self, VALUE obj) {
  return g_format(self, obj, Qnil);
}
void gr_json_register(writer fn, uintptr_t n, uintptr_t f, uintptr_t t) {
  nil_word = n;
  no_word = f;
  yes_word = t;
  generate = fn;
  VALUE json = rb_define_module("JSON");
  rb_define_singleton_method(json, "__native_generate", g_generate, 1);
  rb_define_singleton_method(json, "__native_format", g_format, 2);
}
#else
_Noreturn void ruby_malloc_size_overflow(size_t a, size_t b) {
  gr_json_error();
}
void gr_json_set_len(uintptr_t w, long len) {
  VALUE v = unwrap(w);
  if (TYPE(v) != T_STRING || len < 0 || len > v->capacity)
    gr_json_error();
  v->len = len;
}
uintptr_t gr_json_unsigned(uint64_t n) { return wrap(ULL2NUM(n)); }
uintptr_t gr_json_signed(int64_t n) { return wrap(LONG2NUM(n)); }
uintptr_t gr_json_number(double n) { return wrap(rb_float_new(n)); }
uintptr_t gr_json_array(long n, const uintptr_t *items) {
  VALUE a = rb_ary_new2(n);
  for (long i = 0; i < n; i++)
    rb_ary_push(a, unwrap(items[i]));
  return wrap(a);
}
uintptr_t gr_json_hash(long n) { return wrap(rb_hash_new()); }
void gr_json_insert(long n, const uintptr_t *items, uintptr_t w) {
  VALUE h = unwrap(w);
  for (long i = 0; i < n; i += 2) {
    size_t before = h->len;
    rb_hash_aset(h, unwrap(items[i]), unwrap(items[i + 1]));
    if (h->len == before)
      gr_json_error();
  }
}
typedef uintptr_t (*reader)(uintptr_t, uintptr_t, uintptr_t);
static reader parse;
static VALUE g_parse(VALUE self, VALUE src) {
  Check_Type(src, T_STRING);
  return unwrap(parse(nil_word, wrap(src), nil_word));
}
void gr_json_register(reader fn, uintptr_t n, uintptr_t f, uintptr_t t) {
  nil_word = n;
  no_word = f;
  yes_word = t;
  parse = fn;
  rb_define_singleton_method(rb_define_module("JSON"), "__native_parse",
                             g_parse, 1);
}
#endif
