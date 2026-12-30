// Default JSON generator only. The guest generator retains custom options,
// callbacks, encodings and classes with application-specific behavior.
#include <ruby.h>
#include <inttypes.h>
typedef long rb_len_t;
#include <math.h>
#define JSON_DEBUG 0
#include "fpconv.h"
#include "jeaiii-ltoa.h"
typedef struct { char *ptr; size_t len, capacity; } FBuffer;
typedef struct {
  VALUE indent, array_nl, object_nl, space, space_before, sort_keys, as_json;
  bool strict, rfc8785, allow_nan;
  size_t max_nesting;
} JSON_Generator_State;
struct generate_json_data {
  FBuffer *buffer;
  JSON_Generator_State *state;
  size_t depth, stack_checked;
};
#define ALWAYS_INLINE(attr) attr inline
#define RB_UNLIKELY(x) (x)
#define RB_LIKELY(x) (x)
#define PRIuSIZE "zu"
#define eNestingError rb_eArgError
#define ruby_stack_check() 0
#define rb_type TYPE
#undef rb_cString
#define rb_eSysStackError rb_define_class("SystemStackError", rb_cObject)
#define rb_cString T_STRING
#define RBASIC_CLASS TYPE
#define rb_sym2str(key) rb_utf8_str_new((key)->ptr, (key)->len)
#define ensure_valid_encoding(data, key, ...) (key)
#define PRIsVALUE "s"
#define raise_generator_error(...) rb_raise(rb_eArgError, "unsupported JSON key")
#define rb_proc_call_with_block(proc, n, args, blk) ((void)(args), g_fail(), Qnil)
#define json_call_as_json(...) (g_fail(), Qnil)
#define convert_string_subclass(...) (g_fail(), Qnil)
#define rb_convert_type(...) (g_fail(), Qnil)
#define fbuffer_append_str(b, s) fbuffer_append(b, RSTRING_PTR(s), (size_t)RSTRING_LEN(s))
static void fbuffer_append_str_repeat(FBuffer *, VALUE, size_t);
static void fbuffer_append(FBuffer *buf, const char *s, size_t n) {
  FBuffer *v = buf;
  if (n > v->capacity - v->len)
    rb_raise(rb_eArgError, "JSON output exceeds SDK frame");
  memcpy(v->ptr + v->len, s, n);
  v->len += n;
}
static void fbuffer_append_str_repeat(FBuffer *b, VALUE s, size_t n) {
  while (n--) fbuffer_append_str(b, s);
}
static void fbuffer_append_char(FBuffer *buf, char c) {
  fbuffer_append(buf, &c, 1);
}
#include "escape.h"
static void raw_generate_json_string(FBuffer *buf, struct generate_json_data *data,
                                     VALUE str) {
  search_state search = {.ptr = str->ptr, .end = str->ptr + str->len,
                         .cursor = str->ptr, .buffer = buf};
  fbuffer_append_char(buf, '"');
  convert_UTF8_to_JSON(&search);
  fbuffer_append_char(buf, '"');
}
static void generate_json(FBuffer *, struct generate_json_data *, VALUE);
#include "containers.h"
#define FIX2LEN NUM2LONG
#define RFLOAT_VALUE NUM2DBL
#define generate_json_rfc8785_number(...) g_fail()
#define fbuffer_append_reserved_char fbuffer_append_char
#define fbuffer_consumed(b, n) ((b)->len += (n))
static void fbuffer_inc_capa(FBuffer *b, size_t n) {
  if (n > b->capacity - b->len)
    rb_raise(rb_eArgError, "JSON output exceeds SDK frame");
}
#define json_to_s(obj) (g_fail(), Qnil)
#include "numbers.h"
static void generate_json(FBuffer *buf, struct generate_json_data *data, VALUE obj) {
  switch (TYPE(obj)) {
  case T_NIL: generate_json_null(buf, data, obj); break;
  case T_TRUE: generate_json_true(buf, data, obj); break;
  case T_FALSE: generate_json_false(buf, data, obj); break;
  case T_STRING:
  case T_SYMBOL: raw_generate_json_string(buf, data, obj); break;
  case T_HASH: generate_json_object(buf, data, obj); break;
  case T_ARRAY: generate_json_array(buf, data, obj); break;
  case 'i':
    if (NUM2LL(obj) == INT64_MIN) rb_raise(rb_eArgError, "large integer");
    generate_json_fixnum(buf, data, obj);
    break;
  case 'd': generate_json_float(buf, data, obj); break;
  default: rb_raise(rb_eArgError, "unsupported JSON value");
  }
}
static VALUE g_json_generate_options(VALUE self, VALUE obj, VALUE opts) {
  size_t left = sizeof(gruby_sdk_state.strings) - gruby_sdk_state.offset;
  if (left < 256) rb_raise(rb_eArgError, "JSON input too large");
  VALUE str = rb_str_new(NULL, left > 65000 ? 65000 : (long)left - 128);
  str->encoding = 'u';
  str->len = 0;
  FBuffer buf = {.ptr = str->ptr, .capacity = str->capacity};
  JSON_Generator_State state = {.strict = true, .max_nesting = 32};
  if (!NIL_P(opts)) {
    Check_Type(opts, T_ARRAY);
    VALUE *fields[] = {&state.indent, &state.space, &state.space_before,
                       &state.array_nl, &state.object_nl};
    for (int i = 0; i < 5; i++) {
      VALUE field = rb_ary_entry(opts, i);
      if (!NIL_P(field)) {
        Check_Type(field, T_STRING);
        *fields[i] = field;
      }
    }
  }
  struct generate_json_data data = {.buffer = &buf, .state = &state};
  generate_json(&buf, &data, obj);
  str->len = buf.len;
  return str;
}
static VALUE g_json_generate(VALUE self, VALUE obj) {
  return g_json_generate_options(self, obj, Qnil);
}
void Init_gruby_json(void) {
  rb_define_singleton_method(rb_define_module("JSON"), "__native_format", g_json_generate_options, 2);
  rb_define_singleton_method(rb_define_module("JSON"), "__native_generate", g_json_generate, 1);
}
