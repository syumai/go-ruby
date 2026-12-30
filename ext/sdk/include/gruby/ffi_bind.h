// Fixed library symbols, argument types and writable bounds come exclusively
// from the trusted build. Never interpret a guest integer as an address.
#include <errno.h>
typedef struct {
  void *function;
  unsigned count, output, bools;
  ffi_type *result, *args[4];
} gr_ffi_binding;
#include "ffi_bindings.h"
int gr_ffi_invoke(unsigned, ffi_type **, ffi_type *, void *, void **, void *);

static VALUE g_ffi_bound(VALUE self, VALUE id, VALUE data) {
  if (!RB_INTEGER_TYPE_P(id) ||
      NUM2ULL(id) >= sizeof(gr_ffi_bindings) / sizeof(gr_ffi_bindings[0]))
    rb_raise(rb_eArgError, "invalid binding");
  Check_Type(data, T_STRING);
  gr_ffi_binding binding = gr_ffi_bindings[NUM2ULL(id)];
  union cell { ffi_arg word; uint64_t bits; double real; void *ptr; };
  union cell args[4] = {0}, result = {0};
  void *values[4];
  int64_t out[512] = {0};
  size_t offset = 0, length = RSTRING_LEN(data);
  for (unsigned i = 0; i < binding.count; ++i) {
    ffi_type *type = binding.args[i];
    values[i] = &args[i];
    if (type == &ffi_type_pointer) {
      args[i].ptr = out;
    } else {
      if (type->size > sizeof(args[i]) || type->size > length - offset)
        rb_raise(rb_eArgError, "invalid FFI input");
      if ((binding.bools & (1u << i)) && (unsigned char)RSTRING_PTR(data)[offset] > 1)
        rb_raise(rb_eArgError, "invalid boolean");
      memcpy(&args[i], RSTRING_PTR(data) + offset, type->size);
      offset += type->size;
    }
  }
  if (offset != length || binding.output > sizeof(out))
    rb_raise(rb_eArgError, "invalid FFI call");
  int saved = errno;
  errno = 0;
  int ok = gr_ffi_invoke(binding.count, binding.args, binding.result,
                         binding.function, values, &result);
  int error = errno;
  errno = saved;
  if (!ok)
    rb_raise(rb_eArgError, "invalid FFI call");
  VALUE reply = rb_ary_new();
  VALUE bytes = Qnil;
  if (binding.output)
    bytes = rb_str_new((char *)out, binding.output);
  else if (binding.result != &ffi_type_void)
    bytes = rb_str_new((char *)&result, binding.result->size);
  rb_ary_push(reply, bytes);
  rb_ary_push(reply, INT2NUM(error));
  return reply;
}
