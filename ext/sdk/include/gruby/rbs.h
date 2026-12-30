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
// Build the gem's extra serialization wrapper verbatim. Its static result
// is moved into the active VM under a lock before returning to the guest.
#include <pthread.h>
#include "rbs/parser.h"
// The Wasm serializer uses the default parser constructor. Pass through
// MRI's opt-in forwarding syntax while holding the serializer lock.
static int g_rbs_forwarding;
#define rbs_parser_new(...) rbs_parser_new_with_options(__VA_ARGS__, (rbs_parser_options_t){.enable_forwarding_params = g_rbs_forwarding})
#include "wasm/rbs_wasm.c"
#undef rbs_parser_new
static pthread_mutex_t g_rbs_lock = PTHREAD_MUTEX_INITIALIZER;

typedef uintptr_t (*gr_signature_fn)(uintptr_t,uintptr_t,uintptr_t,uintptr_t,uintptr_t);
static gr_signature_fn g_signature;
static _Thread_local jmp_buf *g_rbs_rescue;
const char *gr_rbs_ptr(uintptr_t word) { return RSTRING_PTR((VALUE)word); }
long gr_rbs_len(uintptr_t word) { return RSTRING_LEN((VALUE)word); }
_Noreturn void gr_rbs_raise(void) {
  if (g_rbs_rescue) longjmp(*g_rbs_rescue, 1);
  rb_raise(rb_eArgError, "RBS parser error");
}
uintptr_t gr_rbs_ensure(uintptr_t (*fn)(uintptr_t), uintptr_t arg,
                        uintptr_t (*cleanup)(uintptr_t), uintptr_t data) {
  jmp_buf rescue;
  jmp_buf *previous = g_rbs_rescue;
  g_rbs_rescue = &rescue;
  uintptr_t result = 0;
  if (!setjmp(rescue)) result = fn(arg);
  g_rbs_rescue = previous;
  cleanup(data);
  return result;
}
uintptr_t gr_rbs_save(const char *bytes, long len) {
  if (len <= 0 || len > 8 * 1024 * 1024) gr_rbs_raise();
  g_rbs_result *r = g_rbs_storage();
  g_rbs_clear(r);
  r->bytes = malloc((size_t)len);
  if (!r->bytes) gr_rbs_raise();
  memcpy(r->bytes, bytes, (size_t)len);
  r->size = (int32_t)len;
  return (uintptr_t)len;
}
static VALUE g_rbs_signature(VALUE self, VALUE source, VALUE start, VALUE end) {
  Check_Type(source, T_STRING);
  long a = NUM2LONG(start), b = NUM2LONG(end);
  if (a < 0 || a > b || b > RSTRING_LEN(source) || memchr(RSTRING_PTR(source), 0, RSTRING_LEN(source)))
    return Qnil;
  g_rbs_storage();
  uintptr_t size = g_signature(0, (uintptr_t)source, a, b, 0);
  return size ? ULONG2NUM(size) : Qnil;
}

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
  if (op < 0 || op > 6) rb_raise(rb_eArgError, "invalid RBS operation");
  g_rbs_result *result = g_rbs_storage();
  g_rbs_clear(result);
  pthread_mutex_lock(&g_rbs_lock);
  g_rbs_forwarding = (op == 0 && flag) || (op == 2 && RTEST(argv[7]));
  switch (op) {
  case 0: status = rbs_wasm_parse_signature(G_RBS_RANGE); break;
  case 1: status = rbs_wasm_parse_type(G_RBS_VARS, flag, RTEST(argv[7]), RTEST(argv[8]), RTEST(argv[9])); break;
  case 2: status = rbs_wasm_parse_method_type(G_RBS_VARS, flag); break;
  case 3: status = rbs_wasm_parse_type_params(G_RBS_RANGE, flag); break;
  case 4: status = rbs_wasm_lex(G_RBS_INPUT, (int)end); break;
  case 5: status = rbs_wasm_parse_inline_leading_annotation(G_RBS_VARS); break;
  case 6: status = rbs_wasm_parse_inline_trailing_annotation(G_RBS_VARS); break;
  }
  result->bytes = result_buffer;
  result->size = result_length;
  result_buffer = NULL;
  result_length = 0;
  pthread_mutex_unlock(&g_rbs_lock);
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
void gr_rbs_register(gr_signature_fn fn) {
  g_signature = fn;
  VALUE mod = rb_define_module("RBS");
  rb_define_singleton_method(mod, "__native_signature", g_rbs_signature, 3);
  rb_define_singleton_method(mod, "__native_read", g_rbs_read, 0);
  rb_define_singleton_method(mod, "__native_parse", g_rbs_parse, -1);
}
