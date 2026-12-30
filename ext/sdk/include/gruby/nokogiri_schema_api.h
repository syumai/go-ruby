// Included before the unmodified Schema and RelaxNG translation units.
// All handles below are private to a single synchronous libxml call.
void gr_schema_reader(int, VALUE (*)(int, VALUE *, VALUE));
void gr_schema_validator(int, VALUE (*)(VALUE, VALUE));
#if LIBXML_VERSION >= 21200
void gr_schema_error(void *, const xmlError *);
#else
void gr_schema_error(void *, xmlError *);
#endif
int gr_schema_count(void);
void gr_schema_fallback(void);
#define noko__error_array_pusher gr_schema_error
#define noko__structured_error_func_save_and_set(...) ((void)0)
#define noko__structured_error_func_restore(...) ((void)0)
#undef rb_define_singleton_method
#undef rb_define_private_method
#define rb_define_singleton_method(c, n, f, a) gr_schema_reader(GR_NOKO_SCHEMA, f)
#define rb_define_private_method(c, n, f, a) \
  do { if (!strcmp(n, "validate_document")) gr_schema_validator(GR_NOKO_SCHEMA, f); } while (0)
#undef rb_define_class_under
#define rb_define_class_under(...) Qnil
#undef rb_scan_args
#define rb_scan_args(n, args, spec, doc, opts) (*(doc) = (args)[0], *(opts) = (args)[1])
#undef TypedData_Get_Struct
#undef TypedData_Wrap_Struct
#define TypedData_Get_Struct(o, t, type, ptr) ((ptr) = (t *)(o))
#define TypedData_Wrap_Struct(c, type, data) ((VALUE)(data))
#define noko_xml_document_unwrap(o) ((xmlDocPtr)(o))
#undef DOC_NODE_CACHE
#define DOC_NODE_CACHE(d) Qnil
#define rb_obj_is_kind_of(...) 1
#undef Noko_Node_Get_Struct
#define Noko_Node_Get_Struct(obj, type, ptr) ((ptr) = (type *)(obj))
#undef NOKO_WARN_DEPRECATION
#define NOKO_WARN_DEPRECATION(...) ((void)0)
#define rb_const_get_at(...) Qnil
#define rb_iv_set(...) ((void)0)
#undef rb_funcall
#define rb_funcall(obj, method, n, ...) Qnil
// External references are rejected before parsing. Do not change the
// process-wide loader, even when the guest passes NONET.
#undef NUM2INT
#define NUM2INT(v) 0
#undef rb_ary_new
#define rb_ary_new() ((VALUE)1)
#undef RARRAY_LEN
#define RARRAY_LEN(v) ((v) ? gr_schema_count() : 0)
#define rb_ary_push(a, b) gr_schema_fallback()
#undef rb_raise
#define rb_raise(...) return Qnil
#undef rb_exc_raise
#define rb_exc_raise(...) return Qnil
