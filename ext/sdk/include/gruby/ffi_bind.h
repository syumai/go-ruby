// Fixed library symbols, argument types and writable bounds come exclusively
// from the trusted build. Never interpret a guest integer as an address.
#include <errno.h>
typedef struct {
  void *function;
  unsigned count, output, bools;
  ffi_type *result, *args[4];
  unsigned refs[5]; // width of a copied result followed by up to four inputs
} gr_ffi_binding;
#include "ffi_bindings.h"
int gr_ffi_invoke(unsigned, ffi_type **, ffi_type *, void *, void **, void *);

static VALUE g_ffi_bound(VALUE self, VALUE id, VALUE data) {
  if (!RB_INTEGER_TYPE_P(id) ||
      NUM2ULL(id) >= sizeof(gr_ffi_bindings) / sizeof(gr_ffi_bindings[0]))
    rb_raise(rb_eArgError, "invalid binding");
  Check_Type(data, T_STRING);
  gr_ffi_binding binding = gr_ffi_bindings[NUM2ULL(id)];
  union cell { ffi_arg word; uint64_t bits; double real; void *ptr; uint64_t record[8]; };
  union cell args[4] = {0}, result = {0};
  void *values[4];
  uint64_t records[4][8] = {0};
  int64_t out[512] = {0};
  size_t offset = 0, length = RSTRING_LEN(data);
  for (unsigned i = 0; i < binding.count; ++i) {
    ffi_type *type = binding.args[i];
    values[i] = &args[i];
    if (type == &ffi_type_pointer) {
      size_t width = binding.refs[i + 1];
      if (width) {
        if (width > sizeof(records[i]) || width > length - offset)
          rb_raise(rb_eArgError, "invalid FFI record");
        memcpy(records[i], RSTRING_PTR(data) + offset, width);
        args[i].ptr = records[i];
        offset += width;
      } else {
        args[i].ptr = out;
      }
    } else {
      if (type->size > sizeof(args[i]) || type->size > length - offset)
        rb_raise(rb_eArgError, "invalid FFI input");
      if ((binding.bools & (1u << i)) && (unsigned char)RSTRING_PTR(data)[offset] > 1)
        rb_raise(rb_eArgError, "invalid boolean");
      memcpy(&args[i], RSTRING_PTR(data) + offset, type->size);
      offset += type->size;
    }
  }
  if (offset != length || binding.output > sizeof(out) || binding.result->size > sizeof(result))
    rb_raise(rb_eArgError, "invalid FFI call");
  int saved = errno;
  errno = 0;
  int ok = gr_ffi_invoke(binding.count, binding.args, binding.result,
                         binding.function, values, &result);
  int error = errno;
  errno = saved;
  if (!ok)
    rb_raise(rb_eArgError, "invalid FFI call");
  // Snapshot borrowed results before any SDK allocation. The manifest
  // promises readable, pointer-free static storage of this exact width.
  if (binding.refs[0]) {
    if (!result.ptr || binding.refs[0] > sizeof(out))
      rb_raise(rb_eArgError, "invalid FFI record result");
    memcpy(out, result.ptr, binding.refs[0]);
    binding.output = binding.refs[0];
  }
  VALUE reply = rb_ary_new();
  VALUE bytes = Qnil;
  if (binding.result == &ffi_type_pointer && !binding.refs[0]) {
    // An explicit echo binding can only confirm the guest's own opaque
    // integer token. Never copy an unrecognized native address back.
    if ((uintptr_t)result.ptr != args[0].bits)
      rb_raise(rb_eArgError, "unexpected pointer identity");
    bytes = data;
  } else if (binding.output)
    bytes = rb_str_new((char *)out, binding.output);
  else if (binding.result != &ffi_type_void)
    bytes = rb_str_new((char *)&result, binding.result->size);
  rb_ary_push(reply, bytes);
  rb_ary_push(reply, INT2NUM(error));
  return reply;
}
