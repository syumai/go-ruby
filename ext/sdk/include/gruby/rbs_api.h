// The native signature serializer consumes a buffer, two byte offsets and
// a feature flag. Ruby object translation stays in the gem's deserializer.
#include "rbs_extension.h"
#include <ruby/vm.h>
#include <setjmp.h>
typedef VALUE (*gr_signature_fn)(VALUE,VALUE,VALUE,VALUE,VALUE);
void gr_rbs_register(gr_signature_fn);
const char *gr_rbs_ptr(VALUE);
long gr_rbs_len(VALUE);
VALUE gr_rbs_save(const char *, long);
void gr_rbs_raise(void) __attribute__((noreturn));
VALUE gr_rbs_ensure(VALUE (*)(VALUE),VALUE,VALUE (*)(VALUE),VALUE);
#undef HAVE_RB_EXT_RACTOR_SAFE
#define ruby_vm_at_exit(...) ((void)0)
#undef rb_define_class_under
#define rb_define_class_under(...) Qnil
#undef rb_define_method
#undef rb_define_private_method
#undef rb_define_singleton_method
#define rb_define_method(...) ((void)0)
#define rb_define_private_method(...) ((void)0)
#define rb_define_alloc_func(...) ((void)0)
#define rb_define_singleton_method(owner,n,f,a) do { \
  if (!strcmp(n,"_parse_signature_to_bytes")) gr_rbs_register((gr_signature_fn)f); \
} while (0)
#undef rb_ary_new
#define rb_ary_new() Qnil
#define rb_hash_new() Qnil
#define rb_obj_freeze(v) (v)
#define rb_const_get(...) Qnil
#define rb_gc_register_mark_object(...) ((void)0)
#undef rb_funcall
#define rb_funcall(v,id,...) (v)
#undef StringValue
#undef StringValueCStr
#undef RSTRING_PTR
#undef RSTRING_END
#undef RSTRING_LEN
#define StringValue(v) ((void)(v))
#define StringValueCStr(v) gr_rbs_ptr(v)
#define RSTRING_PTR(v) gr_rbs_ptr(v)
#define RSTRING_END(v) (gr_rbs_ptr(v)+gr_rbs_len(v))
#define RSTRING_LEN(v) gr_rbs_len(v)
#define rb_enc_get(v) NULL
#undef rb_enc_name
#define rb_enc_name(v) "UTF-8"
#undef rb_str_new
#define rb_str_new gr_rbs_save
#undef rb_str_new_cstr
#define rb_str_new_cstr(...) Qnil
#define rb_raise(...) gr_rbs_raise()
#define rb_exc_raise(...) gr_rbs_raise()
#define rb_ensure gr_rbs_ensure
#undef FIX2INT
#define FIX2INT(v) ((int)(v))
#undef RB_TEST
#define RB_TEST(v) ((v) != 0)
// Unsupported host object builders must never operate on guest VALUEs.
// A syntax error requesting an MRI Location unwinds through rb_ensure and
// is decoded with the gem's structured error serializer instead.
#undef TypedData_Make_Struct
#define TypedData_Make_Struct(...) (gr_rbs_raise(), Qnil)
#define rb_check_typeddata(...) (gr_rbs_raise(), (void *)0)
#undef rb_enc_str_new
#define rb_enc_str_new(...) (gr_rbs_raise(), Qnil)
#define rb_ary_push(...) (gr_rbs_raise(), Qnil)
#define rb_class_new_instance_kw(...) (gr_rbs_raise(), Qnil)
#define rb_fatal(...) gr_rbs_raise()
#define rb_funcallv(...) (gr_rbs_raise(), Qnil)
#define rb_hash_aset(...) (gr_rbs_raise(), Qnil)
#define rb_hash_clear(...) (gr_rbs_raise(), Qnil)
#define rb_id2sym(...) (gr_rbs_raise(), Qnil)
#define rb_intern3(...) (gr_rbs_raise(), (ID)0)
#define rb_utf8_encoding() NULL
#define ruby_xfree free
#undef rb_intern
#define rb_intern(s) ((ID)(uintptr_t)(s))
