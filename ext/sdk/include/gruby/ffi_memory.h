// Compile this adapter in the upstream AbstractMemory.c translation unit.
// Only an exact-width, call-local copy reaches memory_op_get/put. The
// guest cannot choose the address or offset used by the native accessors.
#include "mri.h"
#include "rbffi.h"
#include "compat.h"
#include "AbstractMemory.h"
#include "Pointer.h"
#include "Function.h"
#include "LongDouble.h"

VALUE gr_ffi_mem_integer(uint64_t, int);
VALUE gr_ffi_mem_double(double);
long long gr_ffi_mem_num(VALUE);
double gr_ffi_mem_real(VALUE);
#undef NUM2INT
#undef NUM2UINT
#undef NUM2LL
#undef NUM2ULL
#undef NUM2DBL
#undef INT2NUM
#undef UINT2NUM
#undef LL2NUM
#undef ULL2NUM
#define NUM2INT(v) ((int)gr_ffi_mem_num(v))
#define NUM2UINT(v) ((unsigned int)gr_ffi_mem_num(v))
#define NUM2LL(v) gr_ffi_mem_num(v)
#define NUM2ULL(v) ((uint64_t)gr_ffi_mem_num(v))
#define NUM2DBL(v) gr_ffi_mem_real(v)
#define INT2NUM(v) gr_ffi_mem_integer((uint64_t)(v), 0)
#define UINT2NUM(v) gr_ffi_mem_integer((uint64_t)(v), 1)
#define LL2NUM(v) INT2NUM(v)
#define ULL2NUM(v) UINT2NUM(v)
#define rb_float_new(v) gr_ffi_mem_double(v)

#define GR_MEM_TYPES(X) \
  X(0, int8) X(1, uint8) X(2, int16) X(3, uint16) X(4, int32) \
  X(5, uint32) X(6, int64) X(7, uint64) X(8, float32) X(9, float64)
#define GR_MEM_DECL(i, name) \
  static VALUE memory_op_get_##name(AbstractMemory *, long); \
  static void memory_op_put_##name(AbstractMemory *, long, VALUE);
GR_MEM_TYPES(GR_MEM_DECL)

VALUE gr_ffi_mem_access(int kind, char *bytes, VALUE value, int write) {
  AbstractMemory mem = {.address = bytes, .size = 8, .flags = MEM_RD | MEM_WR};
  switch (kind) {
#define GR_MEM_ACCESS(i, name) case i: \
    if (!write) return memory_op_get_##name(&mem, 0); \
    memory_op_put_##name(&mem, 0, value); break;
    GR_MEM_TYPES(GR_MEM_ACCESS)
  }
  return Qnil;
}
