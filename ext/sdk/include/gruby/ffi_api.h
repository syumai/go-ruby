#ifdef GR_FFI_PLATFORM
#include "mri.h"
// Use the gem's ABI measurement code with a call-local output array.
static void export_primitive_types(VALUE);
void gr_ffi_measure(VALUE out) { export_primitive_types(out); }
void gr_ffi_size(VALUE, const char *, int);
#undef rb_define_const
#undef INT2NUM
#define INT2NUM(v) (v)
#define rb_define_const(module, name, value) gr_ffi_size(module, name, (int)(uintptr_t)(value))
#endif
#if defined(GR_FFI_INIT) || defined(GR_FFI_CALL)
#include "mri.h"
#include <ffi.h>
#include "rbffi.h"
#include "AbstractMemory.h"
#include "Pointer.h"
#include "MemoryPointer.h"
#include "Struct.h"
#include "StructByValue.h"
#include "DynamicLibrary.h"
#include "Platform.h"
#include "Types.h"
#include "LastError.h"
#include "Function.h"
#include "ClosurePool.h"
#include "MethodHandle.h"
#include "Call.h"
#include "ArrayType.h"
#include "MappedType.h"
#ifdef GR_FFI_INIT
// Do not expose pointer, dynamic loader or host thread APIs.
#define rb_ext_ractor_safe(...) ((void)0)
#define rbffi_Thread_Init(...) ((void)0)
#define rbffi_Type_Init(...) ((void)0)
#define rbffi_ArrayType_Init(...) ((void)0)
#define rbffi_LastError_Init(...) ((void)0)
#define rbffi_ClosurePool_Init(...) ((void)0)
#define rbffi_MethodHandle_Init(...) ((void)0)
#define rbffi_Platform_Init(...) ((void)0)
#define rbffi_AbstractMemory_Init(...) ((void)0)
#define rbffi_Pointer_Init(...) ((void)0)
#define rbffi_Function_Init(...) ((void)0)
#define rbffi_MemoryPointer_Init(...) ((void)0)
#define rbffi_Buffer_Init(...) ((void)0)
#define rbffi_StructByValue_Init(...) ((void)0)
#define rbffi_Struct_Init(...) ((void)0)
#define rbffi_DynamicLibrary_Init(...) ((void)0)
#define rbffi_Variadic_Init(...) ((void)0)
#define rbffi_Types_Init(...) ((void)0)
#define rbffi_MappedType_Init(...) ((void)0)
#else
void gr_ffi_error(void) __attribute__((noreturn));
static void *call_blocking_function(void *);
int gr_ffi_invoke(unsigned fixed, unsigned n, ffi_type **types, ffi_type *ret, void *fn,
                  void **values, void *result) {
  rbffi_blocking_call_t call = {
      .function = fn, .ffiValues = values, .retval = result};
  ffi_status status = fixed
      ? ffi_prep_cif_var(&call.cif, FFI_DEFAULT_ABI, fixed, n, ret, types)
      : ffi_prep_cif(&call.cif, FFI_DEFAULT_ABI, n, ret, types);
  if (status != FFI_OK)
    return 0;
  call_blocking_function(&call);
  return 1;
}
ffi_arg gr_ffi_run(int n, VALUE *args, ffi_type **types, ffi_type *ret,
                   void *fn, char *a, char *b) {
  FFIStorage storage[3];
  void *values[3];
  Type string = {.nativeType = NATIVE_STRING},
       integer = {.nativeType = NATIVE_INT32},
       size = {.nativeType = NATIVE_ULONG};
  Type *native[3];
  for (int i = 0; i < n; i++)
    native[i] = types[i] == &ffi_type_pointer ? &string
                : types[i] == &ffi_type_sint  ? &integer
                                              : &size;
  ffi_arg result = 0;
  rbffi_SetupCallParams(n, args, n, native, storage, values, NULL, 0, Qnil);
  if (a) {
    storage[0].ptr = a;
    storage[1].ptr = b;
  }
  if (!gr_ffi_invoke(0, n, types, ret, fn, values, &result))
    gr_ffi_error();
  return result;
}
#undef TYPE
#undef NUM2INT
#undef NUM2ULONG
#undef StringValueCStr
#define TYPE(v) ((v) ? T_STRING : T_NIL)
int gr_ffi_int(VALUE);
unsigned long gr_ffi_ulong(VALUE);
char *gr_ffi_string(VALUE);
#define NUM2INT gr_ffi_int
#define NUM2ULONG gr_ffi_ulong
#define StringValueCStr gr_ffi_string
#define rb_raise(...) gr_ffi_error()
#define rb_block_given_p() 0
#endif
#endif
#ifdef GR_FFI_CALL
#include "LongDouble.h"
#undef NUM2LONG
#undef NUM2LL
#undef NUM2ULL
#undef NUM2UINT
#undef NUM2DBL
#undef rb_funcall
#undef rb_funcall2
#undef StringValuePtr
#undef TypedData_Get_Struct
#define NUM2LONG(v) (gr_ffi_error(), 0L)
#define NUM2LL(v) (gr_ffi_error(), 0LL)
#define NUM2ULL(v) (gr_ffi_error(), 0ULL)
#define NUM2UINT(v) (gr_ffi_error(), 0U)
#define NUM2DBL(v) (gr_ffi_error(), 0.0)
#define rbffi_num2longdouble(v) (gr_ffi_error(), 0.0L)
#define rb_funcall(...) (gr_ffi_error(), Qnil)
#define rb_funcall2(...) (gr_ffi_error(), Qnil)
#define rb_obj_is_kind_of(...) 0
#define rb_respond_to(...) 0
#define StringValuePtr gr_ffi_string
#define TypedData_Get_Struct(...) gr_ffi_error()
#define rbffi_Function_ForProc(...) (gr_ffi_error(), Qnil)
#endif
