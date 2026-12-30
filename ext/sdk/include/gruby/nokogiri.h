// Compile the upstream memory readers against libxml2. Keep the xmlDoc
// inside this call, then give the guest an owned UTF-8 snapshot.
#include <ruby.h>
#include <libxml/HTMLparser.h>
#include <libxml/HTMLtree.h>
#include <libxml/globals.h>
#include <libxml/tree.h>
#include <libxml/xmlerror.h>
#include <libxml/xmlsave.h>
#include <libxslt/xslt.h>
#include <libxslt/xsltconfig.h>

static VALUE g_syntax;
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
    if (output)
      xmlBufferFree(output);
    if (text)
      xmlFree(text);
    rb_raise(g_syntax, "invalid or oversized document or unsupported XML DTD");
  }
  VALUE markup = rb_utf8_str_new(xmlBufferContent(output), n);
  VALUE content = rb_utf8_str_new((char *)text, xmlStrlen(text));
  xmlBufferFree(output);
  xmlFree(text);
  return rb_ary_new_from_args(2, markup, content);
}
_Thread_local void *gr_doc;
typedef uintptr_t word;
typedef word (*reader)(word, word, word, word, word);
static reader read_doc[2];
static word (*entity)(word, word);
void gr_xml_reader(int html, reader fn) { read_doc[html] = fn; }
void gr_xml_entity(word (*fn)(word, word)) { entity = fn; }
word gr_xml_text(const char *p) { return (word)rb_utf8_str_new_cstr(p); }
word gr_xml_num(unsigned n) { return (word)UINT2NUM(n); }
word gr_xml_double(double d) { return (word)rb_float_new(d); }
word gr_xml_bool(int b) { return (word)(b ? Qtrue : Qfalse); }
char *gr_xml_ptr(word w, int cstr) {
  VALUE v = (VALUE)w;
  if (cstr)
    return StringValueCStr(v);
  return RSTRING_PTR(v);
}
long gr_xml_len(word w) { return ((VALUE)w)->len; }
int gr_xml_int(word w) { return NUM2INT((VALUE)w); }
word gr_xml_list(void) { return (word)rb_ary_new(); }
word gr_xml_first(word w) { return (word)rb_ary_entry((VALUE)w, 0); }
void gr_xml_handler(word w) { g_handler((VALUE)w); }
_Noreturn void gr_xml_fail(word msg) {
  rb_raise(g_syntax, "%s",
           msg ? RSTRING_PTR((VALUE)msg) : "Could not parse document");
}
word gr_xml_snapshot(xmlDocPtr doc, word errors) {
  gr_doc = NULL;
  doc->_private = NULL;
  VALUE out = g_snapshot(Qnil, doc);
  rb_ary_push(out, (VALUE)errors);
  return (word)out;
}
word gr_xml_description(word *args) {
  return (word)rb_ary_new_from_args(3, (VALUE)args[0], (VALUE)args[1],
                                    (VALUE)args[2]);
}
static VALUE g_entity(VALUE self, VALUE name) {
  return (VALUE)entity((word)self, (word)name);
}
#define NOKOGIRI_STR_NEW2(ptr) rb_utf8_str_new_cstr((const char *)(ptr))
#include <gruby/xpath.h>

// libxml installs handlers per OS thread. A guest may resume on another
// thread, so install its observer only for the duration of a native call.
// dispatch catches SDK longjmps. Never enter Ruby from a libxml callback.
#if LIBXML_VERSION >= 21200
static void g_foreign_error(void *ctx, const xmlError *error) {
#else
static void g_foreign_error(void *ctx, xmlError *error) {
#endif
  (void)error;
  g_xml_session *session = ctx;
  if (session->errors < 65535)
    ++session->errors;
}
#define GRUBY_SCOPED_DISPATCH g_xml_dispatch
static int g_xml_dispatch(int (*call)(int, unsigned char *, int, unsigned char *, int),
                          int i, unsigned char *in, int n, unsigned char *out, int size) {
  g_xml_session *session = gruby_sdk_state.vm->data;
  if (!session || !session->watch)
    return call(i, in, n, out, size);
  xmlStructuredErrorFunc previous = xmlStructuredError;
  void *context = xmlStructuredErrorContext;
  xmlSetStructuredErrorFunc(session, g_foreign_error);
  int result = call(i, in, n, out, size);
  xmlSetStructuredErrorFunc(context, previous);
  return result;
}
static VALUE g_watch(VALUE owner, VALUE enabled) {
  (void)owner;
  g_xml_session *session = g_xml_data();
  session->watch = RTEST(enabled);
  unsigned count = session->errors;
  session->errors = 0;
  return UINT2NUM(count);
}

static VALUE g_xml_save(VALUE owner, VALUE input, VALUE encoding) {
  (void)owner;
  Check_Type(input, T_STRING);
  const char *name = StringValueCStr(encoding);
  if (!*name || strlen(name) > 100 ||
      name[strspn(name, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._:-")])
    rb_raise(g_syntax, "invalid encoding");
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  s->doc = xmlReadMemory(RSTRING_PTR(input), (int)RSTRING_LEN(input), NULL, "UTF-8",
                         XML_PARSE_NONET | XML_PARSE_NOERROR | XML_PARSE_NOWARNING);
  if (!s->doc || s->doc->intSubset || !(s->buffer = xmlBufferCreate()))
    rb_raise(g_syntax, "invalid XML input");
  xmlSaveCtxtPtr save = xmlSaveToBuffer(s->buffer, name, 0);
  if (!save) {
    g_xpath_clear(s);
    return Qnil;
  }
  long written = xmlSaveDoc(save, s->doc);
  int status = xmlSaveClose(save);
  if (written < 0 || status < 0)
    rb_raise(g_syntax, "failed to serialize XML");
  VALUE data = rb_str_new((const char *)xmlBufferContent(s->buffer), xmlBufferLength(s->buffer));
  g_xpath_clear(s);
  return data;
}

static VALUE g_read(VALUE owner, VALUE html, VALUE input, VALUE recover) {
  // Never accept arbitrary libxml flags or caller-supplied paths.
  // Reserve room for the error handler before libxml owns a document.
  if (gruby_sdk_state.count > 4060 || gruby_sdk_state.used > 4060 ||
      gruby_sdk_state.offset + sizeof(g_diagnostic) + 32 >=
          sizeof(gruby_sdk_state.strings))
    rb_raise(g_syntax, "document exceeds SDK limits");
  VALUE flags =
      INT2NUM(XML_PARSE_NONET | (RTEST(recover) ? XML_PARSE_RECOVER : 0));
  VALUE utf8 = rb_str_new_cstr("UTF-8");
  return (VALUE)read_doc[!!RTEST(html)]((word)owner, (word)input, 0, (word)utf8,
                                        (word)flags);
}
static VALUE g_xml_versions(VALUE owner) {
  (void)owner;
  return rb_ary_new_from_args(
      7, rb_utf8_str_new_cstr(LIBXML_DOTTED_VERSION),
      rb_utf8_str_new_cstr(xmlParserVersion),
      rb_utf8_str_new_cstr(LIBXSLT_DOTTED_VERSION),
      rb_utf8_str_new_cstr(xsltEngineVersion),
      xmlHasFeature(XML_WITH_ICONV) == 1 ? Qtrue : Qfalse,
      xmlHasFeature(XML_WITH_ZLIB) == 1 ? Qtrue : Qfalse,
      xmlHasFeature(XML_WITH_HTTP) == 1 ? Qtrue : Qfalse);
}

extern word gr_html_element(word);
static VALUE g_html_element(VALUE owner, VALUE key) {
  (void)owner;
  return (VALUE)gr_html_element((word)key);
}

extern word gr_encoding_lookup(word);
static VALUE g_encoding(VALUE owner, VALUE key) {
  (void)owner;
  return (VALUE)gr_encoding_lookup((word)key);
}

extern void gr_xml_fields(xmlTextReaderPtr, void (*)(word, word), word);
void gr_xml_push(word row, word field) {
  rb_ary_push((VALUE)row, (VALUE)field);
}

static VALUE g_reader_rows(VALUE owner, VALUE input) {
  (void)owner;
  const char *source = StringValueCStr(input);
  long n = RSTRING_LEN(input);
  if (n <= 0 || n > 64000 || strstr(source, "<!DOCTYPE"))
    rb_raise(g_syntax, "unsupported XML input");
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  s->source = malloc(n + 1);
  if (!s->source)
    rb_raise(g_syntax, "failed to allocate XML input");
  memcpy(s->source, source, n + 1);
  s->reader = xmlReaderForMemory(s->source, (int)n, NULL, "UTF-8",
                                XML_PARSE_NONET | XML_PARSE_NOERROR | XML_PARSE_NOWARNING);
  VALUE rows = rb_ary_new();
  int status = -1;
  unsigned count = 0;
  while (s->reader && (status = xmlTextReaderRead(s->reader)) == 1) {
    if (++count > 128 || xmlTextReaderNodeType(s->reader) == XML_READER_TYPE_DOCUMENT_TYPE)
      break;
    VALUE row = rb_ary_new();
    gr_xml_fields(s->reader, gr_xml_push, (word)row);
    rb_ary_push(rows, row);
  }
  g_xpath_clear(s);
  if (status)
    rb_raise(g_syntax, "invalid or oversized XML reader input");
  return rows;
}

extern void Init_nokogiri(void);
#undef GRUBY_INIT
#define GRUBY_INIT Init_gruby_nokogiri
void Init_gruby_nokogiri(void) {
  Init_nokogiri();
  VALUE noko = rb_define_module("Nokogiri");
  VALUE html = rb_define_module_under(noko, "HTML4");
  rb_define_method(rb_define_class_under(html, "EntityLookup", rb_cObject),
                   "get", g_entity, 1);
  VALUE xml = rb_define_module_under(noko, "XML");
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "xpath",
                             g_xpath, 3);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "reader_rows",
                             g_reader_rows, 1);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "encoding_name",
                             g_encoding, 1);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "versions",
                             g_xml_versions, 0);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "watch_errors",
                             g_watch, 1);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "save_xml",
                             g_xml_save, 2);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "html_element",
                             g_html_element, 1);
  g_syntax = rb_define_class_under(xml, "SyntaxError", rb_cObject);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"),
                             "read_memory", g_read, 3);
}
