// The upstream wasm wrapper normally owns a single result in its instance.
// Keep that storage per VM and copy it into an SDK string before returning.
#include <ruby.h>
typedef struct {
  char *bytes;
  int32_t size, offset;
} g_rbs_result;
static void g_rbs_clear(void *ptr) {
  g_rbs_result *result = ptr;
  free(result->bytes);
  result->bytes = NULL;
  result->size = result->offset = 0;
}
static g_rbs_result *g_rbs_storage(void) {
  return gruby_vm_data(sizeof(g_rbs_result), g_rbs_clear);
}
#define result_buffer (g_rbs_storage()->bytes)
#define result_length (g_rbs_storage()->size)
#include "rbs_wasm.h"
#undef result_buffer
#undef result_length

static VALUE g_rbs_parse(int argc, VALUE *argv, VALUE self) {
  if (argc != 10) rb_raise(rb_eArgError, "expected ten arguments");
  long op = NUM2LONG(argv[0]);
  Check_Type(argv[1], T_STRING);
  Check_Type(argv[2], T_STRING);
  const char *source = RSTRING_PTR(argv[1]);
  int len = (int)RSTRING_LEN(argv[1]);
  const char *encoding = RSTRING_PTR(argv[2]);
  int elen = (int)RSTRING_LEN(argv[2]);
  long start = NUM2LONG(argv[3]), end = NUM2LONG(argv[4]);
  if (start < 0 || start > len || end < 0 || end > INT_MAX)
    rb_raise(rb_eArgError, "invalid RBS byte range");
  const char *vars = "";
  int vlen = -1;
  if (!NIL_P(argv[5])) {
    Check_Type(argv[5], T_STRING);
    vars = RSTRING_PTR(argv[5]);
    vlen = (int)RSTRING_LEN(argv[5]);
  }
  int flag = RTEST(argv[6]), status;
#define G_RBS_INPUT source, len, encoding, elen
#define G_RBS_RANGE G_RBS_INPUT, (int)start, (int)end
#define G_RBS_VARS G_RBS_RANGE, vars, vlen
  switch (op) {
  case 0: status = rbs_wasm_parse_signature(G_RBS_RANGE); break;
  case 1: status = rbs_wasm_parse_type(G_RBS_VARS, flag, RTEST(argv[7]), RTEST(argv[8]), RTEST(argv[9])); break;
  case 2: status = rbs_wasm_parse_method_type(G_RBS_VARS, flag); break;
  case 3: status = rbs_wasm_parse_type_params(G_RBS_RANGE, flag); break;
  case 4: status = rbs_wasm_lex(G_RBS_INPUT, (int)end); break;
  case 5: status = rbs_wasm_parse_inline_leading_annotation(G_RBS_VARS); break;
  case 6: status = rbs_wasm_parse_inline_trailing_annotation(G_RBS_VARS); break;
  default: rb_raise(rb_eArgError, "invalid RBS operation");
  }
  g_rbs_result *result = g_rbs_storage();
  result->offset = 0;
  if ((size_t)result->size > 8 * 1024 * 1024) {
    g_rbs_clear(result);
    rb_raise(rb_eArgError, "RBS result exceeds 8 MiB");
  }
  return rb_ary_new_from_args(2, INT2NUM(status), INT2NUM(result->size));
}
// Keep the upstream result intact and drain it in SDK-sized frames.
static VALUE g_rbs_read(VALUE self) {
  g_rbs_result *result = g_rbs_storage();
  int n = result->size - result->offset;
  if (!result->bytes || n <= 0) rb_raise(rb_eArgError, "no pending RBS result");
  if (n > 60000) n = 60000;
  VALUE bytes = rb_str_new(result->bytes + result->offset, n);
  result->offset += n;
  if (result->offset == result->size) g_rbs_clear(result);
  return bytes;
}
void Init_gruby_rbs(void) {
  VALUE mod = rb_define_module("RBS");
  rb_define_singleton_method(mod, "__native_read", g_rbs_read, 0);
  rb_define_singleton_method(mod, "__native_parse", g_rbs_parse, -1);
}
