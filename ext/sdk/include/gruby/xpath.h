// The guest gets values, never pointers into the libxml tree. Keep pending
// allocations reachable until the next call or VM close if the SDK raises.
#include <assert.h>
#include "nokogiri_sax.h"
#include <libxml/xpath.h>
#include <libxml/xpathInternals.h>
#include <libxml/xmlreader.h>
#include <libxslt/xsltInternals.h>
#include "html5_attributes.h"
typedef struct {
  const char *xpath_input;
  char *staged_input;
  unsigned page;
  int next_node, html5_names;
  xsltStylesheetPtr sheet;
  xmlDocPtr transformed;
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
  if (s->transformed) xmlFreeDoc(s->transformed);
  if (s->sheet) xsltFreeStylesheet(s->sheet);
  if (s->reader)
    xmlFreeTextReader(s->reader);
  free(s->source);
  free(s->staged_input);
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
  xmlParserCtxtPtr ctx, probe;
  int waiting;
  size_t resources, cdata_bytes;
  cdataBlockSAXFunc cdata;
  unsigned id;
  int html;
  size_t bytes;
} g_sax_stream;

static void g_sax_end_probe(g_sax_stream *stream) {
  if (!stream->probe) return;
  xmlDocPtr doc = stream->probe->myDoc;
  xmlFreeParserCtxt(stream->probe);
  xmlFreeDoc(doc);
  stream->probe = NULL;
}

static void g_sax_release(g_sax_stream *stream) {
  g_sax_end_probe(stream);
  if (stream->ctx) {
    xmlDocPtr doc = stream->ctx->myDoc;
    xmlFreeParserCtxt(stream->ctx);
    xmlFreeDoc(doc);
    memset(stream, 0, sizeof(*stream));
  }
}

typedef struct {
  g_sax_stream streams[32];
  unsigned next_stream;
  g_xpath_state xpath;
  char *pending_expression;
  unsigned expression_id, input_id, page_id;
  char *pending_input;
  gr_sax_queue *sax;
  int watch;
  unsigned errors;
} g_xml_session;
static void g_xml_cleanup(void *data) {
  g_xml_session *s = data;
  for (size_t i = 0; i < sizeof(s->streams) / sizeof(*s->streams); ++i)
    g_sax_release(&s->streams[i]);
  free(s->sax);
  free(s->pending_expression);
  free(s->pending_input);
  g_xpath_clear(&((g_xml_session *)data)->xpath);
}
static g_xml_session *g_xml_data(void) {
  return gruby_vm_data(sizeof(g_xml_session), g_xml_cleanup);
}
static g_xpath_state *g_xpath_data(void) {
  return &g_xml_data()->xpath;
}
static VALUE g_xpath_text(xmlNodePtr node, int attribute_value) {
  g_xpath_state *s = g_xpath_data();
  s->text = xmlNodeGetContent(node);
  VALUE value = Qnil;
  if (s->text && s->xpath_input && s->doc &&
      ((node->type == XML_ELEMENT_NODE && node == xmlDocGetRootElement(s->doc) && xmlStrlen(s->text) >= 16384) ||
       (attribute_value && xmlStrlen(s->text) >= 2048))) {
    const char *input = s->xpath_input;
    const char *match = strstr(input, (const char *)s->text);
    if (match)
      value = rb_ary_new_from_args(2, LONG2NUM(match - input), INT2NUM(xmlStrlen(s->text)));
  }
  if (NIL_P(value))
    value = NOKOGIRI_STR_NEW2(s->text ? s->text : BAD_CAST "");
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
// xmlGetNodePath is intended for display. A prefix may be undeclared in
// the query, or a default namespace may make the path ambiguous.
static VALUE g_element_path(xmlNodePtr node) {
  char path[4096], *p = path + sizeof(path);
  *--p = 0;
  for (; node && node->type == XML_ELEMENT_NODE; node = node->parent) {
    unsigned index = 1;
    for (xmlNodePtr prev = node->prev; prev; prev = prev->prev)
      if (prev->type == XML_ELEMENT_NODE)
        index++;
    char step[24];
    int n = snprintf(step, sizeof(step), "/*[%u]", index);
    if (n <= 0 || n > p - path)
      rb_raise(g_syntax, "element path too deep");
    p -= n;
    memcpy(p, step, n);
  }
  return NOKOGIRI_STR_NEW2(p);
}
// Preserve libxml's attribute child boundaries when the value contains
// entity references. Never descend through an entity into its declaration.
static VALUE g_attribute_parts(xmlAttrPtr attr) {
  xmlNodePtr first = attr->children;
  if (!first || (first->type == XML_TEXT_NODE && !first->next))
    return Qnil;
  VALUE parts = rb_ary_new();
  for (xmlNodePtr part = first; part; part = part->next) {
    if (part->type == XML_ENTITY_REF_NODE)
      rb_ary_push(parts, rb_ary_new_from_args(1, NOKOGIRI_STR_NEW2(part->name)));
    else if (part->type == XML_TEXT_NODE)
      rb_ary_push(parts, g_xpath_text(part, 0));
  }
  return parts;
}
static VALUE g_xpath_nodes(xmlNodeSetPtr nodes, xmlDocPtr doc) {
  VALUE list = rb_ary_new();
  g_xpath_state *s = g_xpath_data();
  int start = s->next_node;
  s->page = 0;
  for (int i = start; nodes && i < nodes->nodeNr; i++) {
    // Only the final XPath result may outlive the call. Function
    // arguments belong to libxml's evaluation stack and cannot be paged.
    if (s->result && i > start && (i - start >= 48 || gruby_sdk_state.offset > 24000 ||
                                   gruby_sdk_state.count > 2600 || gruby_sdk_state.used > 2600)) {
      g_xml_session *vm = g_xml_data();
      if (++vm->page_id == 0) ++vm->page_id;
      s->page = vm->page_id;
      s->next_node = i;
      return rb_ary_new_from_args(2, UINT2NUM(s->page), list);
    }
    xmlNodePtr node = nodes->nodeTab[i];
    // Namespace entries are xmlNs, not xmlNode. Copy their values before
    // releasing the XPath result. Document entries reuse the guest wrapper.
    if (node->type == XML_NAMESPACE_DECL || node->type == XML_DOCUMENT_NODE ||
        node->type == XML_HTML_DOCUMENT_NODE) {
      VALUE ns = node->type == XML_NAMESPACE_DECL ? g_xpath_namespace((xmlNsPtr)node) : Qnil;
      rb_ary_push(list, rb_ary_new_from_args(10, Qnil, Qnil, Qnil, Qnil, ns,
                                             Qnil, Qnil, INT2NUM(node->type), Qnil, Qnil));
      continue;
    }
    if (node->type == XML_ENTITY_REF_NODE) {
      rb_ary_push(list, rb_ary_new_from_args(10, NOKOGIRI_STR_NEW2(node->name), Qnil,
                                             Qnil, Qnil, Qnil, Qnil, Qnil,
                                             INT2NUM(node->type), Qnil, Qnil));
      continue;
    }
    if (node->type != XML_ELEMENT_NODE && node->type != XML_ATTRIBUTE_NODE &&
        node->type != XML_TEXT_NODE && node->type != XML_CDATA_SECTION_NODE &&
        node->type != XML_COMMENT_NODE && node->type != XML_PI_NODE)
      rb_raise(g_syntax, "unsupported XPath node type");
    // Each response uses a fixed slot arena. Reserve the attribute list
    // once so geometric growth cannot exhaust it on wide HTML elements.
    int attribute_count = 0;
    if (node->type == XML_ELEMENT_NODE)
      for (xmlAttrPtr a = node->properties; a; a = a->next) attribute_count++;
    VALUE attrs = rb_ary_new2(attribute_count), definitions = rb_ary_new();
    if (node->type == XML_ELEMENT_NODE) {
      for (xmlAttrPtr a = node->properties; a; a = a->next)
        rb_ary_push(attrs, rb_ary_new_from_args(4, NOKOGIRI_STR_NEW2(a->name),
                                               g_xpath_text((xmlNodePtr)a, 1),
                                               g_xpath_namespace(a->ns), g_attribute_parts(a)));
      for (xmlNsPtr ns = node->nsDef; ns; ns = ns->next)
        if (ns->href)
          rb_ary_push(definitions, g_xpath_namespace(ns));
    }
    s->buffer = xmlBufferCreate();
    // The cached subtree must itself be a valid snapshot. Restore the
    // names before returning the attributes of later XPath results.
    if (s->html5_names && !g_html5_attributes(node, 1))
      rb_raise(g_syntax, "cannot encode HTML5 attributes");
    if (!s->buffer ||
        (doc->type == XML_HTML_DOCUMENT_NODE && node->type == XML_ELEMENT_NODE
             ? g_html_dump(s->buffer, doc, node)
             : xmlNodeDump(s->buffer, doc, node, 0, 0)) < 0)
      rb_raise(g_syntax, "cannot serialize XPath node");
    if (s->html5_names && !g_html5_attributes(node, 0))
      rb_raise(g_syntax, "cannot restore HTML5 attributes");
    // Large subtrees can contain the same bytes twice (markup plus text,
    // attributes or namespace declarations). Reuse the guest input when
    // its bytes exactly match, keeping the response within the ABI limit.
    VALUE markup = Qnil;
    const xmlChar *bytes = xmlBufferContent(s->buffer);
    int length = xmlBufferLength(s->buffer);
    if (length >= 2048 && s->xpath_input) {
      const char *input = s->xpath_input;
      const char *match = strstr(input, (const char *)bytes);
      if (match)
        markup = rb_ary_new_from_args(2, LONG2NUM(match - input), INT2NUM(length));
    }
    if (NIL_P(markup))
      markup = NOKOGIRI_STR_NEW2(bytes);
    xmlBufferFree(s->buffer);
    s->buffer = NULL;
    s->text = xmlGetNodePath(node);
    VALUE path = s->text ? NOKOGIRI_STR_NEW2(s->text) : Qnil;
    xmlFree(s->text);
    s->text = NULL;
    rb_ary_push(list, rb_ary_new_from_args(
                          10, node->name ? NOKOGIRI_STR_NEW2(node->name) : Qnil, g_xpath_text(node, 0),
                          markup, attrs, g_xpath_namespace(node->ns), definitions,
                          LONG2NUM(xmlGetLineNo(node)), INT2NUM(node->type), path,
                          node->type == XML_ELEMENT_NODE ? g_element_path(node) : Qnil));
  }
  return list;
}
word gr_xml_nodes(xmlNodeSetPtr nodes, xmlDocPtr doc) {
  return (word)g_xpath_nodes(nodes, doc);
}
#include <gruby/nokogiri_functions.h>
word gr_xml_convert(xmlXPathObjectPtr, xmlXPathContextPtr);
int gr_xml_builtins(xmlXPathContextPtr);
static void g_xpath_bind(xmlXPathContextPtr ctx, VALUE bindings, int variables) {
  if (NIL_P(bindings))
    return;
  Check_Type(bindings, T_ARRAY);
  for (long i = 0; i < RARRAY_LEN(bindings); i++) {
    VALUE pair = rb_ary_entry(bindings, i);
    Check_Type(pair, T_ARRAY);
    VALUE k = rb_ary_entry(pair, 0), v = rb_ary_entry(pair, 1);
    const xmlChar *name = BAD_CAST StringValueCStr(k);
    const xmlChar *value = BAD_CAST StringValueCStr(v);
    if (variables) {
      xmlXPathObjectPtr obj = xmlXPathNewString(value);
      if (!obj || xmlXPathRegisterVariable(ctx, name, obj)) {
        xmlXPathFreeObject(obj);
        rb_raise(g_syntax, "cannot bind XPath variable");
      }
    } else if (xmlXPathRegisterNs(ctx, name, value)) {
      rb_raise(g_syntax, "cannot bind XPath namespace");
    }
  }
}
// Older libxml versions report unresolved functions through the generic
// thread-local handler instead of the structured XPath error callback.
static void g_xpath_diagnostic(void *ctx, const char *format, ...) {
  size_t n = strlen(g_diagnostic);
  va_list args;
  va_start(args, format);
  vsnprintf(g_diagnostic + n, sizeof(g_diagnostic) - n, format, args);
  va_end(args);
}

// Stream large snapshots so libxml need not buffer the entire unread
// suffix. Keep its normal depth, entity, and token limits in force.
typedef struct {
  const char *bytes;
  int remaining;
} g_xml_input;
static int g_xml_read_chunk(void *ctx, char *buffer, int count) {
  g_xml_input *input = ctx;
  if (count > input->remaining) count = input->remaining;
  if (count <= 0) return 0;
  memcpy(buffer, input->bytes, count);
  input->bytes += count;
  input->remaining -= count;
  return count;
}

// Keep parser diagnostics local to this reparse. No SDK calls are allowed
// between installing and restoring the thread's structured error handler.
static xmlDocPtr g_parse_memory(const char *bytes, int n, int html, int recover) {
  xmlStructuredErrorFunc previous = xmlStructuredError;
  void *context = xmlStructuredErrorContext;
  g_error_code = g_entity_loop = g_diagnostic[0] = 0;
  xmlSetStructuredErrorFunc(NULL, g_xml_error);
  int flags = XML_PARSE_NONET | XML_PARSE_NOERROR | XML_PARSE_NOWARNING;
  if (recover)
    flags |= XML_PARSE_RECOVER;
  g_xml_input input = {bytes, n};
  xmlDocPtr doc;
  if (html)
    doc = htmlReadMemory(bytes, n, NULL, "UTF-8", flags);
  else if (n > 2 << 20)
    doc = xmlReadIO(g_xml_read_chunk, NULL, &input, NULL, "UTF-8", flags | XML_PARSE_BIG_LINES);
  else
    doc = xmlReadMemory(bytes, n, NULL, "UTF-8", flags | XML_PARSE_BIG_LINES);
  xmlSetStructuredErrorFunc(context, previous);
  return doc;
}

static xmlDocPtr g_reparse(const char *bytes, int n, int html) {
  // A leading xml PI in a recovered snapshot remains a syntax error
  // to a strict parser. Keep strict parsing for ordinary snapshots.
  int misplaced = !html && n > 6 && !memcmp(bytes, " <?xml", 6) &&
                  (bytes[6] == ' ' || bytes[6] == '?');
  // Recovered documents can retain undeclared entity references.
  xmlDocPtr doc = g_parse_memory(bytes, n, html, misplaced);
  if (!doc && !html && !misplaced && !g_entity_loop &&
      g_error_code == XML_ERR_UNDECLARED_ENTITY)
    doc = g_parse_memory(bytes, n, html, 1);
  return doc;
}

// The callback protocol copies strings because guest memory may move
// during a callback. Stage long expressions with an ordinary borrowed
// argument, then consume the owned copy once in this VM.
static VALUE g_stage_string(VALUE value, char **slot, unsigned *id) {
  Check_Type(value, T_STRING);
  size_t len = RSTRING_LEN(value);
  if (len > 1048576) rb_raise(rb_eArgError, "XPath argument exceeds 1 MiB");
  const char *expr = StringValueCStr(value);
  char *copy = malloc(len + 1);
  if (!copy) g_fail();
  memcpy(copy, expr, len);
  copy[len] = 0;
  free(*slot);
  *slot = copy;
  return UINT2NUM(++*id);
}
static VALUE g_stage_xpath(VALUE owner, VALUE value) {
  g_xml_session *vm = g_xml_data();
  return g_stage_string(value, &vm->pending_expression, &vm->expression_id);
}
static VALUE g_stage_input(VALUE owner, VALUE value) {
  g_xml_session *vm = g_xml_data();
  return g_stage_string(value, &vm->pending_input, &vm->input_id);
}

extern word gr_node_compare(xmlNodePtr, xmlNodePtr);
static VALUE g_xpath_query(VALUE html, VALUE input, VALUE path, int compare) {
  g_xml_functions functions = {0};
  VALUE context = Qnil, namespaces = Qnil, variables = Qnil;
  if (RB_TYPE_P(path, T_ARRAY)) {
    context = rb_ary_entry(path, 1);
    namespaces = rb_ary_entry(path, 2);
    variables = rb_ary_entry(path, 3);
    functions.receiver = rb_ary_entry(path, 4);
    path = rb_ary_entry(path, 0);
  }
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  const xmlChar *expression;
  if (functions.receiver && RB_INTEGER_TYPE_P(path)) {
    g_xml_session *vm = g_xml_data();
    if (!vm->pending_expression || NUM2ULONG(path) != vm->expression_id)
      rb_raise(rb_eArgError, "expired XPath expression");
    s->source = vm->pending_expression;
    vm->pending_expression = NULL;
    expression = BAD_CAST s->source;
  } else {
    expression = BAD_CAST StringValueCStr(path);
  }
  const char *bytes;
  size_t size;
  if (functions.receiver && RB_INTEGER_TYPE_P(input)) {
    g_xml_session *vm = g_xml_data();
    if (!vm->pending_input || NUM2ULONG(input) != vm->input_id)
      rb_raise(rb_eArgError, "expired XPath input");
    bytes = s->staged_input = vm->pending_input;
    vm->pending_input = NULL;
    size = strlen(bytes);
    s->xpath_input = bytes;
  } else {
    Check_Type(input, T_STRING);
    bytes = StringValueCStr(input);
    size = RSTRING_LEN(input);
  }
  int html5 = RB_INTEGER_TYPE_P(html) && NUM2INT(html) == 5;
  int html4 = !html5 && RTEST(html);
  s->doc = g_reparse(bytes, (int)size, html4);
  size_t remaining = g_entity_limit(size);
  if (!s->doc || (!html4 && s->doc->intSubset &&
                  (s->doc->extSubset ||
                   !g_inline_entities(xmlDocGetRootElement(s->doc), &remaining, 0, 1))))
    rb_raise(g_syntax, "%s", g_diagnostic[0] ? g_diagnostic : "invalid XPath input");
  if (html5 && strstr(bytes, GR_HTML5_ESCAPE)) {
    s->html5_names = 1;
    if (!g_html5_attributes(xmlDocGetRootElement(s->doc), 0))
      rb_raise(g_syntax, "invalid HTML5 attribute snapshot");
  }
  s->ctx = xmlXPathNewContext(s->doc);
  if (!s->ctx)
    rb_raise(g_syntax, "XPath context creation failed");
  s->ctx->node = (xmlNodePtr)s->doc;
  s->ctx->error = g_xml_error;
  g_diagnostic[0] = 0;
  if (gr_xml_builtins(s->ctx))
    rb_raise(g_syntax, "cannot register Nokogiri XPath functions");
  g_xpath_bind(s->ctx, namespaces, 0);
  g_xpath_bind(s->ctx, variables, 1);
  if (!NIL_P(context)) {
    s->result = xmlXPathEvalExpression(BAD_CAST StringValueCStr(context), s->ctx);
    if (!s->result || s->result->type != XPATH_NODESET ||
        xmlXPathNodeSetGetLength(s->result->nodesetval) != 1 ||
        s->result->nodesetval->nodeTab[0]->type == XML_NAMESPACE_DECL)
      rb_raise(g_syntax, "invalid XPath context");
    s->ctx->node = s->result->nodesetval->nodeTab[0];
    xmlXPathFreeObject(s->result);
    s->result = NULL;
  }
  if (functions.receiver) {
    if (xmlXPathRegisterNs(s->ctx, BAD_CAST "nokogiri", BAD_CAST G_NOKO_URI))
      rb_raise(g_syntax, "cannot bind XPath function namespace");
    gr_xml_install(s->ctx, &functions);
  }
  // XPath has no entity-reference axis. The DOM child list does.
  if (s->doc->intSubset && s->ctx->node->type == XML_ELEMENT_NODE &&
      xmlStrEqual(expression, BAD_CAST "./node()")) {
    s->result = xmlXPathNewNodeSet(NULL);
    for (xmlNodePtr child = s->ctx->node->children; child; child = child->next)
      if (!s->result || xmlXPathNodeSetAddUnique(s->result->nodesetval, child) < 0)
        rb_raise(g_syntax, "cannot collect child nodes");
  } else if (functions.receiver) {
    s->result = xmlXPathEvalExpression(expression, s->ctx);
  } else {
    xmlGenericErrorFunc previous = xmlGenericError;
    void *data = xmlGenericErrorContext;
    xmlSetGenericErrorFunc(NULL, g_xpath_diagnostic);
    s->result = xmlXPathEvalExpression(expression, s->ctx);
    xmlSetGenericErrorFunc(data, previous);
  }
  // Function lookup data belongs to this stack frame, even for paged results.
  if (functions.receiver) xmlXPathRegisterFuncLookup(s->ctx, functions.lookup, functions.data);
  if (functions.failed) {
    g_xpath_clear(s);
    g_fail();
  }
  if (!s->result)
    rb_raise(g_syntax, "%s",
             g_diagnostic[0] ? g_diagnostic : "invalid XPath expression");
  if (compare) {
    if (s->result->type != XPATH_NODESET ||
        xmlXPathNodeSetGetLength(s->result->nodesetval) != 1 ||
        s->result->nodesetval->nodeTab[0]->type == XML_NAMESPACE_DECL)
      rb_raise(g_syntax, "invalid comparison node");
    VALUE order = (VALUE)gr_node_compare(s->ctx->node, s->result->nodesetval->nodeTab[0]);
    g_xpath_clear(s);
    return order;
  }
  s->xpath_input = functions.receiver ? s->staged_input : bytes;
  VALUE result = (VALUE)gr_xml_convert(s->result, s->ctx);
  // Upstream takes ownership of stringval only on successful conversion.
  if (s->result->type == XPATH_STRING)
    s->result->stringval = NULL;
  s->xpath_input = NULL;
  if (!s->page) g_xpath_clear(s);
  return result;
}

// Keep the parsed tree and ordered result in this VM only. Reacquire the
// source for each call so that no pointer into guest memory is retained.
static VALUE g_xpath_next(VALUE owner, VALUE id, VALUE input) {
  g_xpath_state *s = g_xpath_data();
  if (!s->page || NUM2ULONG(id) != s->page || !s->result ||
      s->result->type != XPATH_NODESET)
    rb_raise(rb_eArgError, "expired XPath result");
  s->page = 0;
  s->xpath_input = StringValueCStr(input);
  VALUE result = (VALUE)gr_xml_convert(s->result, s->ctx);
  s->xpath_input = NULL;
  if (!s->page) g_xpath_clear(s);
  return result;
}

static VALUE g_xpath(VALUE owner, VALUE html, VALUE input, VALUE path) {
  return g_xpath_query(html, input, path, 0);
}
static VALUE g_compare_nodes(VALUE owner, VALUE html, VALUE input, VALUE path) {
  return g_xpath_query(html, input, path, 1);
}

// Canonicalize a memory snapshot. The optional XPath selects visible nodes
// after the guest has finished running its filter. Never enter Ruby from
// libxml's visibility callback, which may run with live native allocations.
#include <libxml/c14n.h>
static VALUE g_canonicalize(VALUE self, VALUE input, VALUE options, VALUE filter) {
  Check_Type(input, T_STRING);
  Check_Type(options, T_ARRAY);
  int mode = NUM2INT(rb_ary_entry(options, 0));
  VALUE prefixes = rb_ary_entry(options, 1);
  int comments = RTEST(rb_ary_entry(options, 2));
  Check_Type(prefixes, T_ARRAY);
  long count = RARRAY_LEN(prefixes);
  if (mode < 0 || mode > 2 || count > 256 || (count && mode != 1))
    rb_raise(rb_eArgError, "unsupported canonicalization options");
  xmlChar *names[257] = {0};
  for (long i = 0; i < count; i++) {
    VALUE name = rb_ary_entry(prefixes, i);
    Check_Type(name, T_STRING);
    names[i] = BAD_CAST StringValueCStr(name);
  }
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  s->doc = g_reparse(RSTRING_PTR(input), (int)RSTRING_LEN(input), 0);
  if (!s->doc || s->doc->intSubset)
    rb_raise(rb_eRuntimeError, "expected XML without DTD");
  xmlNodeSetPtr nodes = NULL;
  if (!NIL_P(filter)) {
    Check_Type(filter, T_STRING);
    s->ctx = xmlXPathNewContext(s->doc);
    if (!s->ctx ||
        !(s->result = xmlXPathEvalExpression(BAD_CAST StringValueCStr(filter), s->ctx)) ||
        s->result->type != XPATH_NODESET || !(nodes = s->result->nodesetval))
      rb_raise(rb_eRuntimeError, "invalid canonicalization filter");
  }
  int len = xmlC14NDocDumpMemory(s->doc, nodes, mode, count ? names : NULL,
                                 comments, &s->text);
  if (len < 0)
    rb_raise(rb_eRuntimeError, "XML canonicalization failed");
  VALUE out = NOKOGIRI_STR_NEW2(len ? s->text : BAD_CAST "");
  g_xpath_clear(s);
  return out;
}
