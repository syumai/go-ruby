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

static VALUE g_prism_success(VALUE self, VALUE input) {
  Check_Type(input, T_STRING);
  return pm_serialize_parse_success_p((const uint8_t *)RSTRING_PTR(input),
                                      RSTRING_LEN(input), NULL) ? Qtrue : Qfalse;
}

void Init_gruby_prism(void) {
  VALUE mod = rb_define_module("Prism");
  rb_define_singleton_method(mod, "parse_success?", g_prism_success, 1);
  rb_define_singleton_method(mod, "__native_serialize", g_prism_serialize, 2);
}
