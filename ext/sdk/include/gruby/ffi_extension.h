// Compile a companion MRI extension against the same SDK module as ffi_c.
// A module function may call a registered FFI thunk outside ffi_call.
#include <ruby.h>
#undef rb_define_module_function
#define rb_define_module_function(mod, name, fn, arity) \
  gruby_define_callback_method(mod, name, fn, arity)
