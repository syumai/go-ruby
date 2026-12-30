// The guest gets values, never pointers into the libxml tree. Keep pending
// allocations reachable until the next call or VM close if the SDK raises.
#include <assert.h>
#include <libxml/xpath.h>
#include <libxml/xmlreader.h>
typedef struct {
  xmlTextReaderPtr reader;
  char *source;
  xmlDocPtr doc;
  xmlXPathContextPtr ctx;
  xmlXPathObjectPtr result;
  xmlBufferPtr buffer;
  xmlChar *text;
} g_xpath_state;

static void g_xpath_clear(void *data) {
  g_xpath_state *s = data;
  if (s->reader)
    xmlFreeTextReader(s->reader);
  free(s->source);
  if (s->text)
    xmlFree(s->text);
  if (s->buffer)
    xmlBufferFree(s->buffer);
  if (s->result)
    xmlXPathFreeObject(s->result);
  if (s->ctx)
    xmlXPathFreeContext(s->ctx);
  if (s->doc)
    xmlFreeDoc(s->doc);
  memset(s, 0, sizeof(*s));
}
typedef struct {
  g_xpath_state xpath;
  int watch;
  unsigned errors;
} g_xml_session;
static void g_xml_cleanup(void *data) {
  g_xpath_clear(&((g_xml_session *)data)->xpath);
}
static g_xml_session *g_xml_data(void) {
  return gruby_vm_data(sizeof(g_xml_session), g_xml_cleanup);
}
static g_xpath_state *g_xpath_data(void) {
  return &g_xml_data()->xpath;
}
static VALUE g_xpath_text(xmlNodePtr node) {
  g_xpath_state *s = g_xpath_data();
  s->text = xmlNodeGetContent(node);
  VALUE value = NOKOGIRI_STR_NEW2(s->text ? s->text : BAD_CAST "");
  if (s->text)
    xmlFree(s->text);
  s->text = NULL;
  return value;
}
static VALUE g_xpath_namespace(xmlNsPtr ns) {
  if (!ns || !ns->href)
    return Qnil;
  return rb_ary_new_from_args(2, ns->prefix ? NOKOGIRI_STR_NEW2(ns->prefix) : Qnil,
                              NOKOGIRI_STR_NEW2(ns->href));
}
static VALUE g_xpath_nodes(xmlNodeSetPtr nodes, xmlDocPtr doc) {
  VALUE list = rb_ary_new();
  g_xpath_state *s = g_xpath_data();
  for (int i = 0; nodes && i < nodes->nodeNr; i++) {
    xmlNodePtr node = nodes->nodeTab[i];
    if (node->type != XML_ELEMENT_NODE && node->type != XML_ATTRIBUTE_NODE &&
        node->type != XML_TEXT_NODE && node->type != XML_COMMENT_NODE)
      rb_raise(g_syntax, "unsupported XPath node type");
    VALUE attrs = rb_ary_new(), definitions = rb_ary_new();
    if (node->type == XML_ELEMENT_NODE) {
      for (xmlAttrPtr a = node->properties; a; a = a->next)
        rb_ary_push(attrs, rb_ary_new_from_args(3, NOKOGIRI_STR_NEW2(a->name),
                                               g_xpath_text((xmlNodePtr)a),
                                               g_xpath_namespace(a->ns)));
      for (xmlNsPtr ns = node->nsDef; ns; ns = ns->next)
        if (ns->href)
          rb_ary_push(definitions, g_xpath_namespace(ns));
    }
    s->buffer = xmlBufferCreate();
    if (!s->buffer || xmlNodeDump(s->buffer, doc, node, 0, 0) < 0)
      rb_raise(g_syntax, "cannot serialize XPath node");
    VALUE markup = NOKOGIRI_STR_NEW2(xmlBufferContent(s->buffer));
    xmlBufferFree(s->buffer);
    s->buffer = NULL;
    rb_ary_push(list, rb_ary_new_from_args(
                          8, NOKOGIRI_STR_NEW2(node->name), g_xpath_text(node),
                          markup, attrs, g_xpath_namespace(node->ns), definitions,
                          LONG2NUM(xmlGetLineNo(node)), INT2NUM(node->type)));
  }
  return list;
}
word gr_xml_nodes(xmlNodeSetPtr nodes, xmlDocPtr doc) {
  return (word)g_xpath_nodes(nodes, doc);
}
word gr_xml_convert(xmlXPathObjectPtr, xmlXPathContextPtr);
static VALUE g_xpath(VALUE owner, VALUE html, VALUE input, VALUE path) {
  Check_Type(input, T_STRING);
  const xmlChar *expression = BAD_CAST StringValueCStr(path);
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  int flags = XML_PARSE_NONET | XML_PARSE_NOERROR | XML_PARSE_NOWARNING;
  s->doc = RTEST(html)
               ? htmlReadMemory(RSTRING_PTR(input), (int)RSTRING_LEN(input),
                                NULL, "UTF-8", flags)
               : xmlReadMemory(RSTRING_PTR(input), (int)RSTRING_LEN(input),
                               NULL, "UTF-8", flags);
  if (!s->doc || (!RTEST(html) && s->doc->intSubset))
    rb_raise(g_syntax, "invalid XPath input");
  s->ctx = xmlXPathNewContext(s->doc);
  if (!s->ctx)
    rb_raise(g_syntax, "XPath context creation failed");
  s->ctx->node = (xmlNodePtr)s->doc;
  s->ctx->error = g_xml_error;
  g_diagnostic[0] = 0;
  s->result = xmlXPathEvalExpression(expression, s->ctx);
  if (!s->result)
    rb_raise(g_syntax, "%s",
             g_diagnostic[0] ? g_diagnostic : "invalid XPath expression");
  VALUE result = (VALUE)gr_xml_convert(s->result, s->ctx);
  // Upstream takes ownership of stringval only on successful conversion.
  if (s->result->type == XPATH_STRING)
    s->result->stringval = NULL;
  g_xpath_clear(s);
  return result;
}
