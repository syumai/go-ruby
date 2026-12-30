// Compile the upstream memory readers against libxml2. Keep the xmlDoc
// inside this call, then give the guest an owned UTF-8 snapshot.
#include <ruby.h>
#include <libxml/HTMLparser.h>
#include <libxml/HTMLtree.h>
#include <libxml/globals.h>
#include <libxml/tree.h>
#include <libxml/xmlerror.h>

static VALUE g_syntax;
static ID id_to_s = "to_s";
#define RB_TEST RTEST
#define cNokogiriXmlSyntaxError g_syntax
#define rb_exc_raise(e) rb_raise(g_syntax, "%s", StringValueCStr(e))
#define rb_class_new_instance(n, args, klass) ((args)[0])
#define rb_str_concat(a, b) rb_str_cat((a), RSTRING_PTR(b), RSTRING_LEN(b))

// libxml can invoke this callback while it owns buffers. Never longjmp
// out of its error handler. Collect the first diagnostic in bounded storage.
static _Thread_local char g_diagnostic[512];
#if LIBXML_VERSION >= 21200
static void g_xml_error(void *context, const xmlError *error) {
#else
static void g_xml_error(void *context, xmlError *error) {
#endif
  (void)context;
  if (!g_diagnostic[0] && error && error->message)
    snprintf(g_diagnostic, sizeof(g_diagnostic), "%s", error->message);
}
static _Thread_local xmlStructuredErrorFunc g_previous;
static _Thread_local void *g_context;
static _Thread_local VALUE g_errors;
static void g_handler(VALUE errors) {
  if (errors) {
    g_diagnostic[0] = 0;
    g_errors = errors;
    g_previous = xmlStructuredError;
    g_context = xmlStructuredErrorContext;
    xmlSetStructuredErrorFunc(NULL, g_xml_error);
  } else {
    xmlSetStructuredErrorFunc(g_context, g_previous);
    VALUE list = g_errors;
    g_errors = NULL;
    if (g_diagnostic[0])
      rb_ary_push(list, rb_utf8_str_new_cstr(g_diagnostic));
  }
}

static VALUE g_snapshot(VALUE klass, xmlDocPtr doc) {
  (void)klass;
  xmlNodePtr root = xmlDocGetRootElement(doc);
  xmlBufferPtr output = xmlBufferCreate();
  int html = doc->type == XML_HTML_DOCUMENT_NODE;
  int n = -1;
  if (root && output && (html || !doc->intSubset))
    n = html ? htmlNodeDump(output, doc, root)
             : xmlNodeDump(output, doc, root, 0, 0);
  xmlChar *text = n >= 0 ? xmlNodeGetContent(root) : NULL;
  xmlFreeDoc(doc);
  if (!text || gruby_sdk_state.count > 4080 || gruby_sdk_state.used > 4080 ||
      (size_t)n + xmlStrlen(text) + gruby_sdk_state.offset + 16 >=
                   sizeof(gruby_sdk_state.strings)) {
    if (output) xmlBufferFree(output);
    if (text) xmlFree(text);
    rb_raise(g_syntax, "invalid or oversized document or unsupported XML DTD");
  }
  VALUE markup = rb_utf8_str_new(xmlBufferContent(output), n);
  VALUE content = rb_utf8_str_new((char *)text, xmlStrlen(text));
  xmlBufferFree(output);
  xmlFree(text);
  return rb_ary_new_from_args(2, markup, content);
}
#define xmlSetStructuredErrorFunc(ctx, fn) g_handler((VALUE)(ctx))
#define noko_xml_document_wrap g_snapshot
#define rb_iv_set(document, key, errors) rb_ary_push(document, errors)
static VALUE g_xml_funcall(VALUE obj, ID id, int n, VALUE *args) {
  if (obj == g_syntax && !strcmp(id, "aggregate"))
    return rb_ary_entry(args[0], 0);
  if (TYPE(obj) == T_STRING && !strcmp(id, "to_s"))
    return obj;
  g_fail();
}
#define rb_funcall(obj, id, n, ...) g_xml_funcall(obj, id, n, (VALUE[]){Qnil, ##__VA_ARGS__} + 1)
#include "readers.inc"

#undef rb_class_new_instance
#define rb_class_new_instance(n, args, klass)                                  \
  ((void)(klass), rb_ary_new_from_args(3, (args)[0], (args)[1], (args)[2]))
#define rb_const_get_at rb_const_get
#define NOKOGIRI_STR_NEW2(ptr) rb_utf8_str_new_cstr((const char *)(ptr))
static VALUE mNokogiriHtml4;
#include "entity.inc"
#include <gruby/xpath.h>

static VALUE g_read(VALUE owner, VALUE html, VALUE input, VALUE recover) {
  // Never accept arbitrary libxml flags or caller-supplied paths.
  // Reserve room for the error handler before libxml owns a document.
  if (gruby_sdk_state.count > 4060 || gruby_sdk_state.used > 4060 ||
      gruby_sdk_state.offset + sizeof(g_diagnostic) + 32 >= sizeof(gruby_sdk_state.strings))
    rb_raise(g_syntax, "document exceeds SDK limits");
  VALUE flags = INT2NUM(XML_PARSE_NONET | (RTEST(recover) ? XML_PARSE_RECOVER : 0));
  VALUE utf8 = rb_str_new_cstr("UTF-8");
  if (RTEST(html))
    return rb_html_document_s_read_memory(owner, input, Qnil, utf8, flags);
  return noko_xml_document_s_read_memory(owner, input, Qnil, utf8, flags);
}

void Init_gruby_nokogiri(void) {
  VALUE noko = rb_define_module("Nokogiri");
  mNokogiriHtml4 = rb_define_module_under(noko, "HTML4");
  noko_init_html_entity_lookup();
  VALUE xml = rb_define_module_under(noko, "XML");
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "xpath", g_xpath, 3);
  g_syntax = rb_define_class_under(xml, "SyntaxError", rb_cObject);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "read_memory", g_read, 3);
}
