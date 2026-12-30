// Use libprism's serialization boundary. Never pass raw option buffers
// supplied by the guest to the trusted pm_options_read C interface.
#include <ruby.h>
#include <prism.h>
#include <prism/serialize.h>

static VALUE g_prism_serialize(VALUE self, VALUE input, VALUE operation) {
  Check_Type(input, T_STRING);
  const uint8_t *src = (const uint8_t *)RSTRING_PTR(input);
  size_t len = RSTRING_LEN(input);
  long op = NUM2LONG(operation);
  if (op < 0 || op > 3)
    rb_raise(rb_eArgError, "unknown Prism operation");
  pm_buffer_t *out = pm_buffer_new();
  switch (op) {
  case 0: pm_serialize_parse(out, src, len, NULL); break;
  case 1: pm_serialize_lex(out, src, len, NULL); break;
  case 2: pm_serialize_parse_comments(out, src, len, NULL); break;
  case 3: pm_serialize_parse_lex(out, src, len, NULL); break;
  }
  size_t n = pm_buffer_length(out);
  if (n > 65000 || n >= sizeof(gruby_sdk_state.strings) - gruby_sdk_state.offset) {
    pm_buffer_free(out);
    rb_raise(rb_eArgError, "Prism result exceeds SDK frame");
  }
  VALUE result = rb_str_new(pm_buffer_value(out), n);
  pm_buffer_free(out);
  return result;
}

// Call the variable-arity MRI entry points with one validated string.
// Guest VALUE descriptors and the MRI boolean constants are distinct.
typedef uintptr_t (*gr_prism_fn)(int, uintptr_t *, uintptr_t);
static gr_prism_fn g_success, g_failure, g_dump;
static uintptr_t g_true_word;
const char *gr_prism_ptr(uintptr_t v) { return RSTRING_PTR((VALUE)v); }
long gr_prism_len(uintptr_t v) { return RSTRING_LEN((VALUE)v); }
uintptr_t gr_prism_bytes(const char *s, long n) {
  if (n < 0 || n > 65000 || (size_t)n >= sizeof(gruby_sdk_state.strings) - gruby_sdk_state.offset)
    return 0; // allow dump_input to release the arena before raising
  return (uintptr_t)rb_str_new(s, n);
}
_Noreturn void gr_prism_error(void) { rb_raise(rb_eArgError, "Prism binding error"); }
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
  if (!result) rb_raise(rb_eArgError, "Prism result exceeds SDK frame");
  return (VALUE)result;
}
void gr_prism_define(const char *name, gr_prism_fn fn, uintptr_t truth) {
  VALUE mod = rb_define_module("Prism");
  g_true_word = truth;
  if (!strcmp(name, "dump")) {
    g_dump = fn;
    rb_define_singleton_method(mod, name, g_prism_dump, 1);
    rb_define_singleton_method(mod, "__native_serialize", g_prism_serialize, 2);
  } else if (!strcmp(name, "parse_success?")) {
    g_success = fn;
    rb_define_singleton_method(mod, name, g_prism_success, 1);
  } else if (!strcmp(name, "parse_failure?")) {
    g_failure = fn;
    rb_define_singleton_method(mod, name, g_prism_failure, 1);
  }
}
