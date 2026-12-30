#include "mri.h"
#undef NUM2INT
#undef NUM2LL
#undef TypedData_Get_Struct
#undef TypedData_Make_Struct
#undef RB_OBJ_FREEZE
#undef OBJ_FREEZE
#undef CLASS_OF
#define NUM2INT(...) (gr_json_error(), 0)
#define NUM2LL(...) (gr_json_error(), 0LL)
// Only the synchronous parser's stack spills need TypedData. Both
// handles are created here from private call storage and die with it.
#define TypedData_Get_Struct(obj, type, desc, ptr)                             \
  do {                                                                         \
    if (strcmp(#type, "json_frame_stack") && strcmp(#type, "rvalue_stack"))    \
      gr_json_error();                                                         \
    (ptr) = (type *)(uintptr_t)(obj);                                           \
  } while (0)
#define TypedData_Make_Struct(klass, type, desc, ptr)                          \
  ((!strcmp(#type, "json_frame_stack") || !strcmp(#type, "rvalue_stack"))      \
       ? (VALUE)(uintptr_t)((ptr) = ALLOC_N(type, 1))                          \
       : (gr_json_error(), Qnil))
#define HAVE_RUBY_TYPED_EMBEDDABLE 1
#define OBJ_FREEZE(v) (v)
#define RB_OBJ_FREEZE(v) (v)
#define CLASS_OF(v) ((VALUE)gr_json_type(v))
#define rb_class_of CLASS_OF
#define rb_cArray ((VALUE)T_ARRAY)
#define rb_cInteger ((VALUE)T_FIXNUM)
#define rb_cHash ((VALUE)T_HASH)
#define rb_cSymbol ((VALUE)T_SYMBOL)
#define rb_cTrueClass ((VALUE)T_TRUE)
#define rb_cFalseClass ((VALUE)T_FALSE)
#define rb_cNilClass ((VALUE)T_NIL)
#define rb_cFloat ((VALUE)T_FLOAT)
#define rb_check_funcall(...) (gr_json_error(), Qnil)
#define rb_obj_is_proc(...) 0
#undef rb_check_frozen
#define rb_check_frozen(...) ((void)0)
#define rb_str_modify(...) ((void)0)
#define rb_struct_aref(...) (gr_json_error(), Qnil)
#define rb_rescue(...) (gr_json_error(), Qnil)
#define rb_vsprintf(...) (gr_json_error(), Qnil)
#define rb_ary_join(...) (gr_json_error(), Qnil)
#undef rb_utf8_str_new_cstr
#define rb_utf8_str_new_cstr(s) gr_json_new(s, strlen(s))
// Use MRI immediates for nil/true/false and opaque descriptors otherwise.
#undef HAVE_RB_EXT_RACTOR_SAFE
#define rb_require(...) ((void)0)
#define rb_path2class(...) Qnil
#ifdef JSON_GENERATOR
#define rb_const_get(...) Qnil
#else
VALUE gr_json_const(const char *);
#define rb_const_get(obj, id) gr_json_const((const char *)(uintptr_t)(id))
#endif
#define rb_undef_alloc_func(...) ((void)0)
#define rb_obj_hide(v) (v)
#define rb_utf8_encindex() 1
#define rb_usascii_encindex() 2
#define rb_ascii8bit_encindex() 0
void gr_json_error(void) __attribute__((noreturn));
#define rb_raise(...) gr_json_error()
#define rb_exc_raise(...) gr_json_error()
#define rb_bug(...) gr_json_error()
#define rb_respond_to(...) 0
#define rb_io_write(...) gr_json_error()
#define rb_io_flush(...) gr_json_error()
#undef rb_funcall
#define rb_funcall(...) (gr_json_error(), Qnil)
#undef RSTRING_LEN
#undef RSTRING_PTR
#undef RSTRING_GETMEM
#undef rb_utf8_str_new
#undef RB_ENCODING_GET
#undef RB_ENCODING_GET_INLINED
#undef RB_ENC_CODERANGE
#undef StringValue
#undef Check_Type
#define StringValue(v) (v)
#define Check_Type(v, t)                                                       \
  do {                                                                         \
    if (gr_json_type(v) != (t))                                                \
      gr_json_error();                                                         \
  } while (0)
#define RB_ENCODING_GET(v) 1
#define RB_ENCODING_GET_INLINED(v) 1
#define RB_ENC_CODERANGE(v) ENC_CODERANGE_VALID
#define rb_str_new_frozen(v) (v)
#define rb_utf8_str_new gr_json_new
#define RSTRING_PTR gr_json_ptr
#define RSTRING_LEN gr_json_len
#define RSTRING_GETMEM(v, p, n)                                                \
  do {                                                                         \
    (p) = gr_json_ptr(v);                                                      \
    (n) = gr_json_len(v);                                                      \
  } while (0)
char *gr_json_ptr(VALUE);
long gr_json_len(VALUE);
VALUE gr_json_new(const char *, long);
#undef ALLOC_N
#define ALLOC_N(t, n) ((t *)gr_json_resize(NULL, n, sizeof(t), 0))
void *gr_json_resize(void *, size_t, size_t, size_t);
#define ruby_xrealloc2_sized gr_json_resize
#define ruby_xfree_sized(p, s) ((void)0)
#ifdef JSON_GENERATOR
typedef VALUE (*gr_writer)(VALUE, VALUE, VALUE, VALUE);
void gr_json_register(gr_writer, VALUE, VALUE, VALUE);
#define rb_define_singleton_method(m, n, f, a)                                 \
  do {                                                                         \
    if (!strcmp(n, "_generate_no_fallback"))                                   \
      gr_json_register((gr_writer)f, Qnil, Qfalse, Qtrue);                     \
  } while (0)
#define rb_ensure(f, d, clean, arg) ((f)(d))
#define ruby_stack_check() 0
#define rb_proc_call_with_block(...) (gr_json_error(), Qnil)
#define rb_convert_type(...) (gr_json_error(), Qnil)
#define rb_obj_freeze(v) (v)
#define rb_ary_push(...) (gr_json_error(), Qnil)
#define rb_ary_new() (gr_json_error(), Qnil)
#define rb_str_freeze(v) (v)
#define rb_sym2str(v) (v)
#undef RBASIC_CLASS
#undef RB_SPECIAL_CONST_P
#undef RB_BUILTIN_TYPE
#undef RB_FIXNUM_P
#undef RB_FLONUM_P
#undef RB_STATIC_SYM_P
#undef RB_TYPE_P
#undef rb_type
#undef FIX2LEN
#undef RFLOAT_VALUE
#undef RARRAY_LEN
#undef RARRAY_AREF
#undef RHASH_SIZE
#undef RB_OBJ_WRITE
#define RB_OBJ_WRITE(o, p, v) (*(p) = (v))
#define rb_cString ((VALUE)T_STRING)
#define RBASIC_CLASS(v) ((VALUE)gr_json_type(v))
#define RB_BUILTIN_TYPE gr_json_type
#define RB_TYPE_P(v, t) (gr_json_type(v) == (t))
#define rb_type gr_json_type
#define RB_SPECIAL_CONST_P(v)                                                  \
  (RB_FIXNUM_P(v) || RB_FLONUM_P(v) || RB_STATIC_SYM_P(v))
#define RB_FIXNUM_P(v) RB_TYPE_P(v, T_FIXNUM)
#define RB_FLONUM_P(v) RB_TYPE_P(v, T_FLOAT)
#define RB_STATIC_SYM_P(v) RB_TYPE_P(v, T_SYMBOL)
long gr_json_int(VALUE);
double gr_json_float(VALUE);
VALUE gr_json_item(VALUE, long);
void gr_json_each(VALUE, int (*)(VALUE, VALUE, VALUE), VALUE);
#define FIX2LEN gr_json_int
#define RFLOAT_VALUE gr_json_float
#define RARRAY_LEN gr_json_len
#define RARRAY_AREF gr_json_item
#define RHASH_SIZE gr_json_len
#define rb_hash_foreach gr_json_each
#else
typedef VALUE (*gr_parser)(VALUE, VALUE, VALUE);
void gr_json_register(gr_parser, VALUE, VALUE, VALUE);
#define rb_define_singleton_method(m, n, f, a)                                 \
  do {                                                                         \
    if (!strcmp(n, "parse"))                                                   \
      gr_json_register((gr_parser)f, Qnil, Qfalse, Qtrue);                     \
  } while (0)
#undef RHASH_SIZE
#define RHASH_SIZE(v) (NIL_P(v) ? 0 : gr_json_len(v))
#endif
#define rb_utf8_encoding() NULL
#define rb_enc_associate_index(v, i) (v)
#define rb_proc_call_with_block(...) (gr_json_error(), Qnil)
#define rb_exc_new_str(...) (gr_json_error(), Qnil)
#define rb_enc_sprintf(...) (gr_json_error(), Qnil)
#define rb_sprintf(...) (gr_json_error(), Qnil)
#define rb_funcallv(...) (gr_json_error(), Qnil)
#define rb_inspect(...) (gr_json_error(), Qnil)
#define rb_ivar_set(...) (gr_json_error(), Qnil)
#define rb_str_catf(...) (gr_json_error(), Qnil)
#define rb_str_concat(...) (gr_json_error(), Qnil)
#define rb_obj_freeze(v) (v)
#define rb_obj_freeze_inline(v) (v)
#define rb_str_tmp_new(...) (gr_json_error(), Qnil)
#define rb_str_intern(...) (gr_json_error(), Qnil)
#define rb_str_to_interned_str(v) (v)
#define rb_sym2str(v) (v)
#ifndef JSON_GENERATOR
#define rb_throw_obj(...) gr_json_error()
#define rb_cstr2inum(...) (gr_json_error(), Qnil)
#define rb_cstr_to_dbl(...) (gr_json_error(), 0.0)
#define rb_ary_new_capa(...) (gr_json_error(), Qnil)
#define rb_ary_push(...) (gr_json_error(), Qnil)
#define rb_data_typed_object_zalloc(...) (gr_json_error(), Qnil)
#define rb_enc_interned_str(s, n, e) gr_json_new(s, n)
#define rb_enc_strlen(...) (gr_json_error(), 0)
#define rb_hash_aset(...) (gr_json_error(), Qnil)
#define rb_str_buf_new(n) gr_json_new(NULL, n)
void gr_json_set_len(VALUE, long);
#define rb_str_set_len gr_json_set_len
#undef rb_str_new
#define rb_str_new gr_json_new
VALUE gr_json_array(long, const VALUE *);
VALUE gr_json_hash(long);
void gr_json_insert(long, const VALUE *, VALUE);
VALUE gr_json_signed(int64_t);
VALUE gr_json_unsigned(uint64_t);
VALUE gr_json_number(double);
#include "../json.h"
#undef INT64T2NUM
#undef UINT64T2NUM
#define INT64T2NUM gr_json_signed
#define UINT64T2NUM gr_json_unsigned
#define rb_float_new gr_json_number
#define rb_ary_new_from_values gr_json_array
#define rb_hash_new_capa gr_json_hash
#define rb_hash_bulk_insert gr_json_insert
#endif
#undef RSTRUCT_GET
#define RSTRUCT_GET(...) (gr_json_error(), Qnil)
#undef NUM2SSIZET
#define NUM2SSIZET(...) (gr_json_error(), 0)
#define ruby_malloc_size_overflow(...) gr_json_error()
char gr_json_tag(VALUE);
static inline int gr_json_type(VALUE v) {
  switch (gr_json_tag(v)) {
  case 'n':
    return T_NIL;
  case 't':
    return T_TRUE;
  case 'f':
    return T_FALSE;
  case 'i':
    return T_FIXNUM;
  case 'U':
    return T_FIXNUM;
  case 'd':
    return T_FLOAT;
  case 's':
    return T_STRING;
  case 'Y':
    return T_STRING;
  case 'A':
    return T_ARRAY;
  case 'H':
    return T_HASH;
  default:
    gr_json_error();
  }
}
#ifndef JSON_GENERATOR
#define rb_hash_foreach(...) gr_json_error()
#define rb_ary_new() (gr_json_error(), Qnil)
#define rb_class_name(...) (gr_json_error(), Qnil)
#define rb_path_to_class(...) (gr_json_error(), Qnil)
#define rb_str_substr(...) (gr_json_error(), Qnil)
#undef RB_OBJ_WRITE
#define RB_OBJ_WRITE(o, p, v) (*(p) = (v))
#endif
