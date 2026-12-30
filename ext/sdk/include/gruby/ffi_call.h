// Only the host selects functions, signatures and pointer lifetimes.
// The guest never supplies a library path, address or ffi_cif.
#include <ruby.h>
#include <ffi.h>
typedef struct rbffi_frame rbffi_frame_t;
#define ADJ(p, a) (++(p))
#define unlikely(x) (x)
#define id_map_symbol "map_symbol"
typedef struct { int nativeType; } Type;
enum { NATIVE_INT32, NATIVE_ULONG, NATIVE_STRING };
#define T_NONE -1
#include "call.h"

static VALUE g_ffi_call(int argc, VALUE *argv, VALUE self) {
  if (argc < 2 || argc > 4) rb_raise(rb_eArgError, "invalid FFI arity");
  if (!RB_INTEGER_TYPE_P(argv[0])) rb_raise(rb_eArgError, "invalid operation");
  int64_t op = NUM2LL(argv[0]);
  int n = argc - 1;
  VALUE args[3];
  FFIStorage storage[3];
  void *values[3];
  ffi_type *types[3] = {&ffi_type_pointer, &ffi_type_pointer, &ffi_type_ulong};
  ffi_type *ret = &ffi_type_sint;
  Type string = {NATIVE_STRING}, integer = {NATIVE_INT32}, size = {NATIVE_ULONG};
  Type *native[3] = {&string, &string, &size};
  ffi_arg result = 0;
  rbffi_blocking_call_t call = {.ffiValues = values, .retval = &result};
  if (op == 0 && n == 1) {
    call.function = (void *)strlen;
    ret = &ffi_type_ulong;
  } else if (op == 1 && n == 2) {
    call.function = (void *)strcmp;
  } else if ((op == 4 || op == 5) && n == 2) {
    call.function = op == 4 ? (void *)strspn : (void *)strcspn;
    ret = &ffi_type_ulong;
  } else if (op == 6 && n == 3) {
    if (!RB_INTEGER_TYPE_P(argv[3]) || NUM2LL(argv[3]) < 0)
      rb_raise(rb_eArgError, "invalid length");
    call.function = (void *)strncmp;
  } else if (op == 2 && n == 3) {
    call.function = (void *)memcmp;
    Check_Type(argv[1], T_STRING);
    Check_Type(argv[2], T_STRING);
    if (!RB_INTEGER_TYPE_P(argv[3])) rb_raise(rb_eArgError, "invalid length");
    int64_t len = NUM2LL(argv[3]);
    if (len < 0 || len > RSTRING_LEN(argv[1]) || len > RSTRING_LEN(argv[2]))
      rb_raise(rb_eArgError, "buffer length out of range");
  } else if (op == 3 && n == 1) {
    if (!RB_INTEGER_TYPE_P(argv[1])) rb_raise(rb_eArgError, "invalid integer");
    int64_t x = NUM2LL(argv[1]);
    if (argv[1]->type == 'U' || x <= INT_MIN || x > INT_MAX)
      rb_raise(rb_eArgError, "integer out of range");
    call.function = (void *)abs;
    types[0] = &ffi_type_sint;
    native[0] = &integer;
  } else {
    rb_raise(rb_eArgError, "unsupported FFI operation or arity");
  }
  for (int i = 0; i < n; ++i) {
    args[i] = argv[i + 1];
    if (native[i] == &string) {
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
  rbffi_SetupCallParams(n, args, n, native, storage, values, NULL, 0, Qnil);
  if (op == 2) {
    storage[0].ptr = RSTRING_PTR(argv[1]);
    storage[1].ptr = RSTRING_PTR(argv[2]);
  }
  if (ffi_prep_cif(&call.cif, FFI_DEFAULT_ABI, (unsigned)n, ret, types) != FFI_OK)
    rb_raise(rb_eRuntimeError, "libffi signature rejected");
  call_blocking_function(&call);
  return ret == &ffi_type_ulong ? ULONG2NUM(result) : INT2NUM((int)(ffi_sarg)result);
}
void Init_gruby_ffi(void) {
  rb_define_singleton_method(rb_define_module("FFI"), "__native_call", g_ffi_call, -1);
}
