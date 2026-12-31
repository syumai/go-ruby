// Only the host selects functions, signatures and pointer lifetimes.
// The guest never supplies a library path, address or ffi_cif.
#include <ruby.h>
#include <ffi.h>
_Noreturn void gr_ffi_error(void) {
  rb_raise(rb_eArgError, "invalid FFI conversion");
}
int gr_ffi_int(uintptr_t v) { return NUM2INT((VALUE)v); }
unsigned long gr_ffi_ulong(uintptr_t v) { return NUM2ULONG((VALUE)v); }
char *gr_ffi_string(uintptr_t v) { return RSTRING_PTR((VALUE)v); }
ffi_arg gr_ffi_run(int, uintptr_t *, ffi_type **, ffi_type *, void *, char *,
                   char *);

static VALUE g_ffi_call(int argc, VALUE *argv, VALUE self) {
  if (argc < 2 || argc > 4)
    rb_raise(rb_eArgError, "invalid FFI arity");
  if (!RB_INTEGER_TYPE_P(argv[0]))
    rb_raise(rb_eArgError, "invalid operation");
  int64_t op = NUM2LL(argv[0]);
  int n = argc - 1;
  VALUE args[3];
  uintptr_t words[3];
  ffi_type *types[3] = {&ffi_type_pointer, &ffi_type_pointer, &ffi_type_ulong};
  ffi_type *ret = &ffi_type_sint;
  void *function;
  if (op == 0 && n == 1) {
    function = (void *)strlen;
    ret = &ffi_type_ulong;
  } else if (op == 1 && n == 2) {
    function = (void *)strcmp;
  } else if ((op == 4 || op == 5) && n == 2) {
    function = op == 4 ? (void *)strspn : (void *)strcspn;
    ret = &ffi_type_ulong;
  } else if (op == 6 && n == 3) {
    if (!RB_INTEGER_TYPE_P(argv[3]) || NUM2LL(argv[3]) < 0)
      rb_raise(rb_eArgError, "invalid length");
    function = (void *)strncmp;
  } else if (op == 2 && n == 3) {
    function = (void *)memcmp;
    Check_Type(argv[1], T_STRING);
    Check_Type(argv[2], T_STRING);
    if (!RB_INTEGER_TYPE_P(argv[3]))
      rb_raise(rb_eArgError, "invalid length");
    int64_t len = NUM2LL(argv[3]);
    if (len < 0 || len > RSTRING_LEN(argv[1]) || len > RSTRING_LEN(argv[2]))
      rb_raise(rb_eArgError, "buffer length out of range");
  } else if (op == 3 && n == 1) {
    if (!RB_INTEGER_TYPE_P(argv[1]))
      rb_raise(rb_eArgError, "invalid integer");
    int64_t x = NUM2LL(argv[1]);
    if (argv[1]->type == 'U' || x <= INT_MIN || x > INT_MAX)
      rb_raise(rb_eArgError, "integer out of range");
    function = (void *)abs;
    types[0] = &ffi_type_sint;
  } else {
    rb_raise(rb_eArgError, "unsupported FFI operation or arity");
  }
  for (int i = 0; i < n; ++i) {
    args[i] = argv[i + 1];
    if (types[i] == &ffi_type_pointer) {
      Check_Type(args[i], T_STRING);
      // The C string converter needs its own trailing zero. For memcmp
      // the input is binary and the length was checked against both slices.
      if (op == 2) {
        args[i] = Qnil;
      } else {
        long size = RSTRING_LEN(args[i]);
        if (size > 32000 || memchr(RSTRING_PTR(args[i]), 0, (size_t)size))
          rb_raise(rb_eArgError, "invalid C string");
        args[i] = rb_str_new(RSTRING_PTR(args[i]), size);
      }
    }
  }
  for (int i = 0; i < n; i++)
    words[i] = (uintptr_t)args[i];
  ffi_arg result = gr_ffi_run(n, words, types, ret, function,
                              op == 2 ? RSTRING_PTR(argv[1]) : NULL,
                              op == 2 ? RSTRING_PTR(argv[2]) : NULL);
  return ret == &ffi_type_ulong ? ULONG2NUM(result)
                                : INT2NUM((int)(ffi_sarg)result);
}
extern uintptr_t gr_ffi_mem_access(int, char *, uintptr_t, int);
uintptr_t gr_ffi_mem_integer(uint64_t bits, int unsign) {
  return (uintptr_t)(unsign ? ULL2NUM(bits) : INT2NUM((int64_t)bits));
}
uintptr_t gr_ffi_mem_double(double value) { return (uintptr_t)rb_float_new(value); }
long long gr_ffi_mem_num(uintptr_t value) { return NUM2LL((VALUE)value); }
double gr_ffi_mem_real(uintptr_t value) { return NUM2DBL((VALUE)value); }

static VALUE g_ffi_memory(VALUE self, VALUE kind, VALUE value) {
  static const unsigned widths[] = {1,1,2,2,4,4,8,8,4,8};
  if (!RB_INTEGER_TYPE_P(kind) || NUM2ULL(kind) >= sizeof(widths)/sizeof(widths[0]))
    rb_raise(rb_eArgError, "invalid memory type");
  int code = NUM2INT(kind);
  unsigned width = widths[code];
  char bytes[8] = {0};
  if (RB_TYPE_P(value, T_STRING)) {
    if (RSTRING_LEN(value) != width)
      rb_raise(rb_eArgError, "wrong memory width");
    memcpy(bytes, RSTRING_PTR(value), width);
    return (VALUE)gr_ffi_mem_access(code, bytes, 0, 0);
  }
  if (!RB_INTEGER_TYPE_P(value) && !(code >= 8 && TYPE(value) == 'd'))
    rb_raise(rb_eTypeError, "expected numeric value");
  gr_ffi_mem_access(code, bytes, (uintptr_t)value, 1);
  return rb_str_new(bytes, width);
}
extern void gr_ffi_measure(uintptr_t);
void gr_ffi_size(uintptr_t out, const char *name, int size) {
  rb_ary_push((VALUE)out, rb_utf8_str_new_cstr(name));
  rb_ary_push((VALUE)out, INT2NUM(size));
}
static VALUE g_ffi_abi(VALUE self) {
  VALUE out = rb_ary_new();
  gr_ffi_measure((uintptr_t)out);
  return out;
}
#ifdef GR_FFI_BINDINGS
#include "ffi_bind.h"
#endif
extern void Init_ffi_c(void);
#undef GRUBY_INIT
#define GRUBY_INIT Init_gruby_ffi
void Init_gruby_ffi(void) {
  Init_ffi_c();
#ifdef GR_FFI_EXTENSION_INIT
  GR_FFI_EXTENSION_INIT();
#endif
  rb_define_singleton_method(rb_define_module("FFI"), "__memory", g_ffi_memory, 2);
#ifdef GR_FFI_BINDINGS
  rb_define_singleton_method(rb_define_module("FFI"), "__extra_call", g_ffi_extra, 2);
  gruby_define_callback_method(rb_define_module("FFI"), "__callback_call", g_ffi_callback, 3);
  rb_define_singleton_method(rb_define_module("FFI"), "__bound_call", g_ffi_bound, 2);
#endif
  rb_define_singleton_method(rb_define_module("FFI"), "__abi", g_ffi_abi, 0);
  rb_define_singleton_method(rb_define_module("FFI"), "__native_call",
                             g_ffi_call, -1);
}
