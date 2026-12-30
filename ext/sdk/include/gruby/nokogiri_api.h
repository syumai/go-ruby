#if defined(GR_NOKO_INIT) || defined(GR_NOKO_DOC) || defined(GR_NOKO_XPATH) || \
    defined(GR_NOKO_ENTITY)
#include "mri.h"
#include <nokogiri.h>
#define rb_const_set(...) ((void)0)
#define rb_undef_alloc_func(...) ((void)0)
#undef rb_define_protected_method
#define rb_define_protected_method(...) ((void)0)
#define rb_define_attr(...) ((void)0)
#undef Qnil
#undef Qtrue
#undef Qfalse
#undef Qundef
#undef NIL_P
#define Qnil ((VALUE)0)
#define NIL_P(v) (!(v))
#define Qtrue gr_xml_bool(1)
#define Qfalse gr_xml_bool(0)
#define Qundef Qnil
VALUE gr_xml_bool(int);
VALUE gr_xml_text(const char *);
VALUE gr_xml_num(unsigned);
VALUE gr_xml_double(double);
char *gr_xml_ptr(VALUE, int);
long gr_xml_len(VALUE);
int gr_xml_int(VALUE);
VALUE gr_xml_list(void);
VALUE gr_xml_first(VALUE);
void gr_xml_handler(VALUE);
void gr_xml_fail(VALUE) __attribute__((noreturn));
#undef NOKOGIRI_STR_NEW2
#define NOKOGIRI_STR_NEW2(p) gr_xml_text((const char *)(p))
#undef UINT2NUM
#define UINT2NUM gr_xml_num
#define rb_float_new gr_xml_double
#undef StringValueCStr
#undef StringValuePtr
#undef RSTRING_LEN
#undef RARRAY_LEN
#undef NUM2INT
#define StringValueCStr(v) gr_xml_ptr(v, 1)
#define StringValuePtr(v) gr_xml_ptr(v, 0)
#define RSTRING_LEN gr_xml_len
#define RARRAY_LEN gr_xml_len
#define NUM2INT gr_xml_int
#define rb_ary_new() gr_xml_list()
#define rb_ary_entry(v, i) gr_xml_first(v)
#define rb_raise(...) gr_xml_fail(Qnil)
#define rb_exc_raise(e) gr_xml_fail(e)
#ifdef GR_NOKO_INIT
// Keep the system allocator and avoid installing global XSLT extensions.
#define xmlMemSetup(...) 0
#define exsltRegisterAll() ((void)0)
#define xsltExtModuleFunctionLookup(...) NULL
#define noko_init_xml_syntax_error(...)                                        \
  __VA_OPT__(noko_init_xml_syntax_error(void))
#define noko_init_xml_element_content(...)                                     \
  __VA_OPT__(noko_init_xml_element_content(void))
#define noko_init_xml_encoding_handler(...)                                    \
  __VA_OPT__(noko_init_xml_encoding_handler(void))
#define noko_init_xml_namespace(...) __VA_OPT__(noko_init_xml_namespace(void))
#define noko_init_xml_node_set(...) __VA_OPT__(noko_init_xml_node_set(void))
#define noko_init_xml_reader(...) __VA_OPT__(noko_init_xml_reader(void))
#define noko_init_xml_sax_parser(...) __VA_OPT__(noko_init_xml_sax_parser(void))
#define noko_init_html4_sax_parser(...)                                        \
  __VA_OPT__(noko_init_html4_sax_parser(void))
#define noko_init_xml_xpath_context(...)                                       \
  __VA_OPT__(noko_init_xml_xpath_context(void))
#define noko_init_xslt_stylesheet(...)                                         \
  __VA_OPT__(noko_init_xslt_stylesheet(void))
#define noko_init_html_element_description(...)                                \
  __VA_OPT__(noko_init_html_element_description(void))
#define noko_init_xml_schema(...) __VA_OPT__(noko_init_xml_schema(void))
#define noko_init_xml_relax_ng(...) __VA_OPT__(noko_init_xml_relax_ng(void))
#define noko_init_xml_sax_parser_context(...)                                  \
  __VA_OPT__(noko_init_xml_sax_parser_context(void))
#define noko_init_html_sax_parser_context(...)                                 \
  __VA_OPT__(noko_init_html_sax_parser_context(void))
#define noko_init_xml_sax_push_parser(...)                                     \
  __VA_OPT__(noko_init_xml_sax_push_parser(void))
#define noko_init_html_sax_push_parser(...)                                    \
  __VA_OPT__(noko_init_html_sax_push_parser(void))
#define noko_init_xml_node(...) __VA_OPT__(noko_init_xml_node(void))
#define noko_init_xml_attr(...) __VA_OPT__(noko_init_xml_attr(void))
#define noko_init_xml_attribute_decl(...)                                      \
  __VA_OPT__(noko_init_xml_attribute_decl(void))
#define noko_init_xml_dtd(...) __VA_OPT__(noko_init_xml_dtd(void))
#define noko_init_xml_element_decl(...)                                        \
  __VA_OPT__(noko_init_xml_element_decl(void))
#define noko_init_xml_entity_decl(...)                                         \
  __VA_OPT__(noko_init_xml_entity_decl(void))
#define noko_init_xml_entity_reference(...)                                    \
  __VA_OPT__(noko_init_xml_entity_reference(void))
#define noko_init_xml_processing_instruction(...)                              \
  __VA_OPT__(noko_init_xml_processing_instruction(void))
#define noko_init_xml_comment(...) __VA_OPT__(noko_init_xml_comment(void))
#define noko_init_xml_text(...) __VA_OPT__(noko_init_xml_text(void))
#define noko_init_xml_cdata(...) __VA_OPT__(noko_init_xml_cdata(void))
#define noko_init_xml_document_fragment(...)                                   \
  __VA_OPT__(noko_init_xml_document_fragment(void))
#define noko_init_gumbo(...) __VA_OPT__(noko_init_gumbo(void))
#define noko_init_test_global_handlers(...)                                    \
  __VA_OPT__(noko_init_test_global_handlers(void))
#endif
#ifdef GR_NOKO_DOC
void gr_xml_reader(int, VALUE (*)(VALUE, VALUE, VALUE, VALUE, VALUE));
#define rb_define_singleton_method(c, n, f, a)                                 \
  do {                                                                         \
    if (!strcmp(n, "read_memory"))                                             \
      gr_xml_reader(!strcmp(#f, "rb_html_document_s_read_memory"),             \
                    (VALUE (*)(VALUE, VALUE, VALUE, VALUE, VALUE))f);          \
  } while (0)
#define xmlSetStructuredErrorFunc(ctx, fn) gr_xml_handler((VALUE)(ctx))
#undef rb_funcall
#define rb_funcall(v, id, n, ...)                                              \
  ((n) ? gr_xml_first(((VALUE[]){0, ##__VA_ARGS__})[1]) : (v))
#define rb_str_concat(a, b) (b)
#define rb_class_new_instance(n, a, c) (*(VALUE *)(a))
#undef RB_TEST
#define RB_TEST(v) ((v) != Qnil)
#undef TypedData_Wrap_Struct
#undef DATA_PTR
#undef st_init_numtable_with_size
extern _Thread_local void *gr_doc;
static _Thread_local nokogiriTuple gr_tuple;
#define TypedData_Wrap_Struct(...) (gr_doc = NULL, gr_xml_list())
#define DATA_PTR(v) gr_doc
#define ruby_xmalloc(n) (&gr_tuple)
#define st_init_numtable_with_size(n) NULL
#define rb_obj_call_init(...) ((void)0)
VALUE gr_xml_snapshot(xmlDocPtr, VALUE);
#define rb_iv_set(v, k, e)                                                     \
  do {                                                                         \
    if (!strcmp(k, "@errors") && (e))                                          \
      (v) = gr_xml_snapshot(gr_doc, e);                                        \
  } while (0)
#else
#define rb_define_singleton_method(...) ((void)0)
#endif
#ifdef GR_NOKO_ENTITY
void gr_xml_entity(VALUE (*)(VALUE, VALUE));
#undef rb_define_method
#define rb_define_method(c, n, f, a) gr_xml_entity(f)
#define rb_const_get_at(...) Qnil
VALUE gr_xml_description(VALUE *);
#define rb_class_new_instance(n, a, c) gr_xml_description(a)
#endif
#ifdef GR_NOKO_XPATH
#undef DOC_RUBY_OBJECT_TEST
#undef DOC_RUBY_OBJECT
#define DOC_RUBY_OBJECT_TEST(d) ((d) != NULL)
#define DOC_RUBY_OBJECT(d) ((VALUE)(d))
VALUE gr_xml_nodes(xmlNodeSetPtr, xmlDocPtr);
#define noko_xml_node_set_wrap(n, d) gr_xml_nodes(n, (xmlDocPtr)(d))
static VALUE _noko_xml_xpath_context__xpath2ruby(xmlXPathObjectPtr,
                                                 xmlXPathContextPtr);
VALUE gr_xml_convert(xmlXPathObjectPtr o, xmlXPathContextPtr ctx) {
  return _noko_xml_xpath_context__xpath2ruby(o, ctx);
}
#endif
#endif
