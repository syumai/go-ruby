// Guest classes and constants already exist in Wasm. Binding profiles
// opt in only to methods with a compatible guest representation.
#include <ruby.h>
#include <ruby/encoding.h>
#include <ruby/util.h>
#include <ruby/version.h>
#include <string.h>
#undef RB_EXT_RACTOR_SAFE
#define RB_EXT_RACTOR_SAFE(x) ((void)0)
#undef rb_define_method
#undef rb_define_singleton_method
#undef rb_define_private_method
#undef rb_define_module_function
#undef rb_define_class
#undef rb_define_class_under
#undef rb_define_module
#undef rb_define_module_under
#define rb_define_method(...) ((void)0)
#define rb_define_private_method(...) ((void)0)
#define rb_define_module_function(...) ((void)0)
#define rb_define_class(...) Qnil
#define rb_define_class_under(...) Qnil
#define rb_define_module(...) Qnil
#define rb_define_module_under(...) Qnil
#define rb_define_alloc_func(...) ((void)0)
#define rb_define_const(...) ((void)0)
#define rb_define_alias(...) ((void)0)
#define rb_include_module(...) ((void)0)
#define rb_undef_method(...) ((void)0)
#define rb_gc_register_mark_object(v) ((void)0)
#define rb_global_variable(v) ((void)0)
#undef rb_intern
#undef rb_intern_const
#define rb_intern(s) ((ID)(uintptr_t)(s))
#define rb_intern_const rb_intern
#undef ID2SYM
#define ID2SYM(id) ((VALUE)(id))
