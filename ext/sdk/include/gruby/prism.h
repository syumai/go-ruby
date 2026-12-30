// Use libprism's serialization boundary. Never pass raw option buffers
// supplied by the guest to the trusted pm_options_read C interface.
#include <ruby.h>
#include <prism.h>
#include <prism/serialize.h>

// pm_options_read has no end pointer. Validate all lengths, counts and
// discriminants before libprism can read from the borrowed option string.
static void gr_prism_bad_options(void) {
  rb_raise(rb_eArgError, "invalid serialized Prism options");
}
static uint32_t gr_prism_u32(const uint8_t **cursor, const uint8_t *end) {
  if (end - *cursor < 4)
    gr_prism_bad_options();
  const uint8_t *p = *cursor;
  *cursor += 4;
  return p[0] | (uint32_t)p[1] << 8 | (uint32_t)p[2] << 16 |
         (uint32_t)p[3] << 24;
}
static void gr_prism_skip(const uint8_t **cursor, const uint8_t *end) {
  uint32_t size = gr_prism_u32(cursor, end);
  if (size > (size_t)(end - *cursor))
    gr_prism_bad_options();
  *cursor += size;
}
static const char *gr_prism_options(VALUE opts) {
  Check_Type(opts, T_STRING);
  const uint8_t *p = (const uint8_t *)RSTRING_PTR(opts),
                *end = p + RSTRING_LEN(opts);
  gr_prism_skip(&p, end);
  gr_prism_u32(&p, end);
  gr_prism_skip(&p, end);
  if (end - p < 8 || (p[0] > 1 && p[0] != 255) || p[1] > 63 || p[2] > 4)
    gr_prism_bad_options();
  for (int i = 3; i < 8; i++)
    if (p[i] > 1)
      gr_prism_bad_options();
  p += 8;
  uint32_t scopes = gr_prism_u32(&p, end);
  if (scopes > 1024)
    gr_prism_bad_options();
  for (uint32_t i = 0; i < scopes; i++) {
    uint32_t count = gr_prism_u32(&p, end);
    if (p == end || *p++ > 15)
      gr_prism_bad_options();
    for (uint32_t j = 0; j < count; j++)
      gr_prism_skip(&p, end);
  }
  if (p != end)
    gr_prism_bad_options();
  return RSTRING_PTR(opts);
}
static VALUE g_prism_options(VALUE self, VALUE input, VALUE operation,
                             VALUE opts) {
  const char *data = NIL_P(opts) ? NULL : gr_prism_options(opts);
  Check_Type(input, T_STRING);
  const uint8_t *src = (const uint8_t *)RSTRING_PTR(input);
  size_t len = RSTRING_LEN(input);
  long op = NUM2LONG(operation);
  if (op < 0 || op > 6)
    rb_raise(rb_eArgError, "unknown Prism operation");
  pm_buffer_t *out = pm_buffer_new();
  int level = -1;
  switch (op) {
  case 0:
    pm_serialize_parse(out, src, len, data);
    break;
  case 1:
    pm_serialize_lex(out, src, len, data);
    break;
  case 2:
    pm_serialize_parse_comments(out, src, len, data);
    break;
  case 3:
    pm_serialize_parse_lex(out, src, len, data);
    break;
  default:
    level = pm_serialize_parse_errors_format(out, src, len, data,
                                             (pm_errors_format_type_t)(op - 3));
    break;
  }
  size_t n = pm_buffer_length(out);
  if (n > 65000 ||
      n >= sizeof(gruby_sdk_state.strings) - gruby_sdk_state.offset) {
    pm_buffer_free(out);
    rb_raise(rb_eArgError, "Prism result exceeds SDK frame");
  }
  VALUE result = rb_str_new(pm_buffer_value(out), n);
  pm_buffer_free(out);
  if (op >= 4)
    return rb_ary_new_from_args(2, INT2NUM(level), result);
  return result;
}
static VALUE g_prism_serialize(VALUE self, VALUE input, VALUE operation) {
  return g_prism_options(self, input, operation, Qnil);
}

// Call the variable-arity MRI entry points with one validated string.
// Guest VALUE descriptors and the MRI boolean constants are distinct.
typedef uintptr_t (*gr_prism_fn)(int, uintptr_t *, uintptr_t);
static gr_prism_fn g_success, g_failure, g_dump;
static uintptr_t g_true_word;
const char *gr_prism_ptr(uintptr_t v) { return RSTRING_PTR((VALUE)v); }
long gr_prism_len(uintptr_t v) { return RSTRING_LEN((VALUE)v); }
uintptr_t gr_prism_bytes(const char *s, long n) {
  if (n < 0 || n > 65000 ||
      (size_t)n >= sizeof(gruby_sdk_state.strings) - gruby_sdk_state.offset)
    return 0; // allow dump_input to release the arena before raising
  return (uintptr_t)rb_str_new(s, n);
}
_Noreturn void gr_prism_error(void) {
  rb_raise(rb_eArgError, "Prism binding error");
}
static uintptr_t g_prism_invoke(gr_prism_fn fn, VALUE input) {
  Check_Type(input, T_STRING);
  uintptr_t arg = (uintptr_t)input;
  return fn(1, &arg, 0);
}
static VALUE g_prism_success(VALUE self, VALUE input) {
  return g_prism_invoke(g_success, input) == g_true_word ? Qtrue : Qfalse;
}
static VALUE g_prism_failure(VALUE self, VALUE input) {
  return g_prism_invoke(g_failure, input) == g_true_word ? Qtrue : Qfalse;
}
static VALUE g_prism_dump(VALUE self, VALUE input) {
  uintptr_t result = g_prism_invoke(g_dump, input);
  if (!result)
    rb_raise(rb_eArgError, "Prism result exceeds SDK frame");
  return (VALUE)result;
}
void gr_prism_define(const char *name, gr_prism_fn fn, uintptr_t truth) {
  VALUE mod = rb_define_module("Prism");
  g_true_word = truth;
  if (!strcmp(name, "dump")) {
    g_dump = fn;
    rb_define_singleton_method(mod, name, g_prism_dump, 1);
    rb_define_singleton_method(mod, "__native_options", g_prism_options, 3);
    rb_define_singleton_method(mod, "__native_serialize", g_prism_serialize, 2);
  } else if (!strcmp(name, "parse_success?")) {
    g_success = fn;
    rb_define_singleton_method(mod, name, g_prism_success, 1);
  } else if (!strcmp(name, "parse_failure?")) {
    g_failure = fn;
    rb_define_singleton_method(mod, name, g_prism_failure, 1);
  }
}
