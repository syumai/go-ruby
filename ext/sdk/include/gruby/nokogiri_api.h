#if defined(GR_NOKO_NODE) || defined(GR_NOKO_PI) || defined(GR_NOKO_SCHEMA) || defined(GR_NOKO_DECL) || defined(GR_NOKO_SAX) || defined(GR_NOKO_INIT) || defined(GR_NOKO_DOC) || defined(GR_NOKO_XPATH) || \
    defined(GR_NOKO_ELEMENT) || defined(GR_NOKO_ENCODING) || defined(GR_NOKO_STREAM) || defined(GR_NOKO_ENTITY)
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
#ifdef GR_NOKO_SAX
#include "nokogiri_sax.h"
#endif
#ifdef GR_NOKO_DECL
// Receivers are borrowed libxml nodes for the duration of a getter only.
#undef Noko_Node_Get_Struct
#define Noko_Node_Get_Struct(obj, type, ptr) ((ptr) = (type *)(obj))
#undef NOKOGIRI_STR_NEW
VALUE gr_xml_bytes(const char *, long);
#define NOKOGIRI_STR_NEW(p, n) gr_xml_bytes((const char *)(p), n)
#undef INT2NUM
#define INT2NUM gr_xml_num
void gr_xml_push(VALUE, VALUE);
#define rb_ary_push(a, b) gr_xml_push(a, b)
#undef assert
#define assert(expr) ((void)0)
#undef rb_define_method
void gr_xml_getter(const char *, VALUE (*)(VALUE));
#define rb_define_method(c, n, f, a) gr_xml_getter(#f, f)
#undef rb_funcall
#define rb_funcall(...) Qnil
VALUE gr_xml_content(xmlElementContentPtr);
#define noko_xml_element_content_wrap(doc, ptr) gr_xml_content(ptr)
#endif
#ifdef GR_NOKO_INIT
// Keep the system allocator. The SDK registers selected EXSLT modules.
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
#define noko_init_xml_dtd(...) __VA_OPT__(noko_init_xml_dtd(void))
#define noko_init_xml_entity_reference(...)                                    \
  __VA_OPT__(noko_init_xml_entity_reference(void))
#define noko_init_xml_comment(...) __VA_OPT__(noko_init_xml_comment(void))
#define noko_init_xml_text(...) __VA_OPT__(noko_init_xml_text(void))
#define noko_init_xml_cdata(...) __VA_OPT__(noko_init_xml_cdata(void))
#define noko_init_xml_document_fragment(...)                                   \
  __VA_OPT__(noko_init_xml_document_fragment(void))
#define noko_init_gumbo(...) __VA_OPT__(noko_init_gumbo(void))
#define noko_init_test_global_handlers(...)                                    \
  __VA_OPT__(noko_init_test_global_handlers(void))
#endif
#ifdef GR_NOKO_XML_DOC
// Use the same estimator as xml_doc_type.function.dsize.
static size_t memsize(const void *);
size_t gr_document_size(xmlDocPtr doc) { return memsize(doc); }

// remove_namespaces! pins each unlinked xmlNs in an MRI st_table.
// These documents are private to one call. Chain the pins through the
// otherwise unused _private field without disturbing the ns->next walk.
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(obj, type, data, out) ((out) = (type *)(obj))
static VALUE remove_namespaces_bang(VALUE);
static _Thread_local xmlNsPtr gr_pinned_ns;
static void gr_pin_namespace(xmlNsPtr ns) {
  ns->_private = gr_pinned_ns;
  gr_pinned_ns = ns;
}
#undef st_insert
#define st_insert(table, key, value) gr_pin_namespace((xmlNsPtr)(value))
void gr_remove_namespaces(xmlDocPtr doc) {
  remove_namespaces_bang((VALUE)doc);
  while (gr_pinned_ns) {
    xmlNsPtr ns = gr_pinned_ns;
    gr_pinned_ns = ns->_private;
    ns->_private = NULL;
    ns->next = NULL;
    xmlFreeNs(ns);
  }
}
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
VALUE gr_xml_concat(VALUE, VALUE);
#undef rb_str_new2
#define rb_str_new2(text) gr_xml_text(text)
#define rb_str_concat(a, b) gr_xml_concat(a, b)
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
#ifdef GR_NOKO_ELEMENT
// The descriptor returned by htmlTagLookup is a read-only libxml record.
// Only pass it to upstream accessors in this translation unit.
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(obj, type, desc, ptr) ((ptr) = (const type *)(uintptr_t)(obj))
#undef TypedData_Wrap_Struct
#define TypedData_Wrap_Struct(klass, type, data) ((VALUE)(uintptr_t)(data))
void gr_xml_push(VALUE, VALUE);
#define rb_ary_push(a, b) gr_xml_push(a, b)
static VALUE get_description(VALUE, VALUE);
static VALUE name(VALUE), implied_start_tag_eh(VALUE), implied_end_tag_eh(VALUE),
    save_end_tag_eh(VALUE), empty_eh(VALUE), deprecated_eh(VALUE), inline_eh(VALUE),
    description(VALUE), sub_elements(VALUE), default_sub_element(VALUE),
    optional_attributes(VALUE), deprecated_attributes(VALUE), required_attributes(VALUE);
VALUE gr_html_element(VALUE key) {
  VALUE desc = get_description(Qnil, key);
  if (!desc)
    return Qnil;
  static VALUE (*const fields[])(VALUE) = {
      name, implied_start_tag_eh, implied_end_tag_eh, save_end_tag_eh,
      empty_eh, deprecated_eh, inline_eh, description, sub_elements,
      default_sub_element, optional_attributes, deprecated_attributes, required_attributes};
  VALUE row = gr_xml_list();
  for (size_t i = 0; i < sizeof(fields) / sizeof(*fields); ++i)
    gr_xml_push(row, fields[i](desc));
  return row;
}
#endif
#ifdef GR_NOKO_ENCODING
// Snapshot the name and release the iconv handler before calling the SDK.
static VALUE rb_xml_encoding_handler_s_get(VALUE, VALUE);
static void xml_encoding_handler_dealloc(void *);
static VALUE gr_encoding_snapshot(xmlCharEncodingHandlerPtr handler) {
  char name[128];
  size_t n = handler->name ? strlen(handler->name) : 0;
  if (n && n < sizeof(name))
    memcpy(name, handler->name, n + 1);
  xml_encoding_handler_dealloc(handler);
  return n > 0 && n < sizeof(name) ? gr_xml_text(name) : Qnil;
}
#undef TypedData_Wrap_Struct
#define TypedData_Wrap_Struct(klass, type, data) gr_encoding_snapshot(data)
VALUE gr_encoding_lookup(VALUE key) {
  const char *name = StringValueCStr(key);
  if (!*name || strlen(name) > 100 ||
      name[strspn(name, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._:-")])
    return Qnil;
  return rb_xml_encoding_handler_s_get(Qnil, key);
}
#endif
#ifdef GR_NOKO_STREAM
// Only the private native dispatcher passes a reader here. Neither object
// handles nor addresses from Ruby are accepted.
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(obj, type, desc, ptr)                             \
  ((ptr) = &(type){.reader = (xmlTextReaderPtr)(uintptr_t)(obj)})
#undef INT2NUM
#define INT2NUM gr_xml_num
// The reader consumes in-memory bytes. No Ruby IO callbacks can run
// during inner_xml and outer_xml. Errors use its per-reader handler.
#define noko_io_read_reset_exception() ((void)0)
#define noko_io_read_take_exception() Qnil
#define noko_io_read_raise_exception(e) gr_xml_fail(Qnil)
#define noko__structured_error_func_save_and_set(...) ((void)0)
#define noko__structured_error_func_restore(...) ((void)0)
#undef rb_funcall
#define rb_funcall(...) Qnil
#undef RB_TEST
#define RB_TEST(v) ((v) != Qnil)
VALUE gr_reader_text(const char *);
#undef NOKOGIRI_STR_NEW2
#define NOKOGIRI_STR_NEW2(p) gr_reader_text((const char *)(p))
static VALUE inner_xml(VALUE), outer_xml(VALUE);
VALUE gr_xml_fragment(xmlTextReaderPtr reader, int outer) {
  return (outer ? outer_xml : inner_xml)((VALUE)(uintptr_t)reader);
}
static VALUE name(VALUE), local_name(VALUE), namespace_uri(VALUE), prefix(VALUE),
    node_type(VALUE), depth(VALUE), empty_element_p(VALUE), value(VALUE),
    value_eh(VALUE), lang(VALUE), attribute_count(VALUE), default_eh(VALUE),
    xml_version(VALUE), attributes_eh(VALUE), state(VALUE);
void gr_xml_fields(xmlTextReaderPtr reader, void (*append)(VALUE, VALUE), VALUE row) {
  static VALUE (*const fields[])(VALUE) = {
      name, local_name, namespace_uri, prefix, node_type, depth, empty_element_p,
      value, value_eh, lang, attribute_count, default_eh, xml_version, attributes_eh, state};
  for (size_t i = 0; i < sizeof(fields) / sizeof(*fields); ++i)
    append(row, fields[i]((VALUE)(uintptr_t)reader));
}
#endif
#ifdef GR_NOKO_XPATH
static const xmlChar *NOKOGIRI_BUILTIN_PREFIX, *NOKOGIRI_BUILTIN_URI;
static void noko_xml_xpath_context_xpath_func_css_class(xmlXPathParserContextPtr, int);
static void noko_xml_xpath_context_xpath_func_local_name_is(xmlXPathParserContextPtr, int);
int gr_xml_builtins(xmlXPathContextPtr ctx) {
  return xmlXPathRegisterNs(ctx, NOKOGIRI_BUILTIN_PREFIX, NOKOGIRI_BUILTIN_URI) ||
         xmlXPathRegisterFuncNS(ctx, BAD_CAST "css-class", NOKOGIRI_BUILTIN_URI,
                                noko_xml_xpath_context_xpath_func_css_class) ||
         xmlXPathRegisterFuncNS(ctx, BAD_CAST "local-name-is", NOKOGIRI_BUILTIN_URI,
                                noko_xml_xpath_context_xpath_func_local_name_is);
}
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
#ifdef GR_NOKO_SCHEMA
#include "nokogiri_schema_api.h"
#endif

#ifdef GR_NOKO_NODE
static void output_node(VALUE, xmlNodePtr, bool, bool);
static bool should_prepend_newline(xmlNodePtr);
#undef rb_enc_str_buf_cat
#define rb_enc_str_buf_cat(out, p, len, enc) gr_gumbo_append((xmlBufferPtr)(out), (p), (len))
static void gr_gumbo_append(xmlBufferPtr buf, const char *str, size_t len) {
  if (len > 1048576 || xmlBufferLength(buf) > 1048576 - len ||
      xmlBufferAdd(buf, BAD_CAST str, (int)len))
    gr_xml_fail(Qnil);
}
int gr_gumbo_output(xmlBufferPtr buf, xmlNodePtr node, int newline, int scripting) {
  if (!buf) return should_prepend_newline(node);
  output_node((VALUE)buf, node, newline, scripting);
  return 0;
}
// Both arguments to compare belong to the same live XPath snapshot.
#undef Noko_Node_Get_Struct
#define Noko_Node_Get_Struct(obj, type, ptr) ((ptr) = (type *)(obj))
#undef INT2NUM
#define INT2NUM gr_xml_signed
VALUE gr_xml_signed(int);
static VALUE compare(VALUE, VALUE);
static VALUE encode_special_chars(VALUE, VALUE);
VALUE gr_node_compare(xmlNodePtr node, xmlNodePtr other) {
  return compare((VALUE)node, (VALUE)other);
}
VALUE gr_node_encode(VALUE string) {
  // xmlEncodeSpecialChars accepts a null document for detached nodes.
  xmlNode node = {0};
  return encode_special_chars((VALUE)&node, string);
}
#endif
#ifdef GR_NOKO_PI
void gr_register_pi(VALUE (*)(int, VALUE *, VALUE));
#undef rb_define_singleton_method
#define rb_define_singleton_method(c, n, f, a) gr_register_pi(f)
#undef rb_define_class_under
#define rb_define_class_under(...) Qnil
#undef assert
#define assert(e) ((void)0)
#undef rb_scan_args
#define rb_scan_args(n, args, spec, doc, name, content, rest) \
  (*(doc) = (args)[0], *(name) = (args)[1], *(content) = (args)[2])
#define noko_xml_document_unwrap(doc) ((xmlDocPtr)(doc))
#define noko_xml_document_pin_node(node) ((void)0)
#define noko_xml_node_wrap(c, node) ((VALUE)(node))
#define rb_obj_call_init(...) ((void)0)
#define rb_block_given_p() 0
#define rb_yield(n) Qnil
#endif
