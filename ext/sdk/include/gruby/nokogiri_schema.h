#include <libxml/xmlschemas.h>
#include <libxml/relaxng.h>

static word (*g_schema_read[2])(int, word *, word);
static word (*g_schema_validate[2])(word, word);
void gr_schema_reader(int rng, word (*fn)(int, word *, word)) {
  g_schema_read[rng] = fn;
}
void gr_schema_validator(int rng, word (*fn)(word, word)) {
  g_schema_validate[rng] = fn;
}

// Collect diagnostics while libxml owns the documents. No SDK allocations
// or exception jumps are permitted until both documents have been released.
typedef struct {
  int domain, code, level, line, column;
  char message[512], path[384];
} g_schema_issue;
static _Thread_local g_schema_issue g_issues[32];
static _Thread_local int g_issue_count;
int gr_schema_count(void) { return g_issue_count; }
#if LIBXML_VERSION >= 21200
void gr_schema_error(void *ctx, const xmlError *err) {
#else
void gr_schema_error(void *ctx, xmlError *err) {
#endif
  if (!err || g_issue_count >= 32) return;
  g_schema_issue *item = &g_issues[g_issue_count++];
  *item = (g_schema_issue){err->domain, err->code, err->level, err->line, err->int2};
  snprintf(item->message, sizeof(item->message), "%s",
           err->message ? err->message : "XML schema validation failed");
  if (err->node) {
    xmlChar *path = xmlGetNodePath(err->node);
    if (path) {
      snprintf(item->path, sizeof(item->path), "%s", path);
      xmlFree(path);
    }
  }
}
void gr_schema_fallback(void) {
  if (!g_issue_count) {
    g_issues[0] = (g_schema_issue){.level = XML_ERR_ERROR, .message = "Could not validate document"};
    g_issue_count = 1;
  }
}

// Older libxml versions only have a process-wide resource loader. Reject
// directives that could make the schema compiler open another resource.
static int g_schema_local(xmlNodePtr node) {
  for (; node; node = node->next) {
    if (node->type != XML_ELEMENT_NODE) continue;
    if (xmlStrEqual(node->name, BAD_CAST "include") ||
        xmlStrEqual(node->name, BAD_CAST "externalRef") ||
        xmlStrEqual(node->name, BAD_CAST "redefine") ||
        xmlStrEqual(node->name, BAD_CAST "override")) return 0;
    for (xmlAttrPtr a = node->properties; a; a = a->next)
      if (xmlStrEqual(a->name, BAD_CAST "schemaLocation")) return 0;
    if (!g_schema_local(node->children)) return 0;
  }
  return 1;
}

static xmlDocPtr g_schema_doc(VALUE input) {
  if (!input->len || input->len > 65535 || memchr(input->ptr, 0, input->len))
    return NULL;
  for (size_t i = 0; i + 9 <= input->len; ++i)
    if (!memcmp(input->ptr + i, "<!DOCTYPE", 9)) return NULL;
  return xmlReadMemory(input->ptr, (int)input->len, NULL, "UTF-8",
                       XML_PARSE_NONET | XML_PARSE_NOERROR | XML_PARSE_NOWARNING);
}

// Assemble same-namespace includes on a disposable DOM before the upstream
// schema compiler runs. Do not install a process-global libxml file loader.
static int g_xsd_element(xmlNodePtr node, const char *name) {
  return node && node->type == XML_ELEMENT_NODE && node->ns &&
         xmlStrEqual(node->ns->href, BAD_CAST "http://www.w3.org/2001/XMLSchema") &&
         xmlStrEqual(node->name, BAD_CAST name);
}

static int g_xsd_merge(xmlDocPtr doc, xmlDocPtr included, const xmlChar *href) {
  xmlNodePtr root = xmlDocGetRootElement(doc), other = xmlDocGetRootElement(included);
  if (!g_xsd_element(root, "schema") || !g_xsd_element(other, "schema") ||
      !g_schema_local(other->children)) return 0;
  // Don't reinterpret declarations under different namespace or form defaults.
  const char *attrs[] = {"targetNamespace", "elementFormDefault", "attributeFormDefault",
                         "blockDefault", "finalDefault", NULL};
  for (int i = 0; attrs[i]; ++i) {
    xmlChar *a = xmlGetNoNsProp(root, BAD_CAST attrs[i]);
    xmlChar *b = xmlGetNoNsProp(other, BAD_CAST attrs[i]);
    int same = (!a && !b) || xmlStrEqual(a, b);
    xmlFree(a);
    xmlFree(b);
    if (!same) return 0;
  }
  for (xmlNodePtr node = root->children; node; node = node->next) {
    if (!g_xsd_element(node, "include")) continue;
    xmlChar *path = xmlGetNoNsProp(node, BAD_CAST "schemaLocation");
    int matches = xmlStrEqual(path, href);
    xmlFree(path);
    if (!matches) continue;
    for (xmlNodePtr item = other->children; item; item = item->next) {
      if (item->type != XML_ELEMENT_NODE) continue;
      xmlNodePtr copy = xmlDocCopyNode(item, doc, 1);
      if (!copy) return 0;
      if (!xmlAddPrevSibling(node, copy)) {
        xmlFreeNode(copy);
        return 0;
      }
      // Prefixes referenced only in QName-valued attributes are otherwise lost.
      for (xmlNsPtr ns = other->nsDef; ns; ns = ns->next) {
        xmlNsPtr local = xmlSearchNs(included, item, ns->prefix);
        xmlNsPtr existing = xmlSearchNs(doc, copy, ns->prefix);
        if (local == ns && (!existing || !xmlStrEqual(existing->href, ns->href)) &&
            !xmlNewNs(copy, ns->href, ns->prefix)) return 0;
      }
    }
    xmlUnlinkNode(node);
    xmlFreeNode(node);
    return 1;
  }
  return 0;
}

static VALUE g_schema_include(VALUE self, VALUE source, VALUE path, VALUE child) {
  Check_Type(source, T_STRING);
  Check_Type(child, T_STRING);
  const xmlChar *href = BAD_CAST StringValueCStr(path);
  xmlDocPtr doc = g_schema_doc(source), included = g_schema_doc(child);
  xmlBufferPtr out = xmlBufferCreate();
  int ok = doc && included && out && g_xsd_merge(doc, included, href) &&
           xmlNodeDump(out, doc, xmlDocGetRootElement(doc), 0, 0) >= 0;
  xmlFreeDoc(included);
  xmlFreeDoc(doc);
  if (!ok || xmlBufferLength(out) > 60000) {
    if (out) xmlBufferFree(out);
    rb_raise(g_syntax, "invalid or external schema include");
  }
  g_xpath_state *state = g_xpath_data();
  g_xpath_clear(state);
  state->buffer = out;
  VALUE result = rb_utf8_str_new((const char *)xmlBufferContent(out), xmlBufferLength(out));
  g_xpath_clear(state);
  return result;
}

static VALUE g_schema_check(VALUE self, VALUE kind, VALUE source, VALUE instance) {
  int rng = RTEST(kind);
  Check_Type(source, T_STRING);
  if (!NIL_P(instance)) Check_Type(instance, T_STRING);
  if (!g_schema_read[rng] || !g_schema_validate[rng])
    rb_raise(g_syntax, "missing native schema methods");
  g_issue_count = 0;
  xmlDocPtr doc = g_schema_doc(source);
  if (!doc || !g_schema_local(doc->children)) {
    if (doc) xmlFreeDoc(doc);
    rb_raise(g_syntax, "invalid or external schema");
  }
  word args[] = {(word)doc, 1};
  word schema = g_schema_read[rng](2, args, 0);
  if (schema && !NIL_P(instance)) {
    g_issue_count = 0;
    xmlDocPtr target = g_schema_doc(instance);
    if (target) {
      if (!g_schema_validate[rng](schema, (word)target)) gr_schema_fallback();
      xmlFreeDoc(target);
    } else gr_schema_fallback();
  }
  if (schema) {
    if (rng) xmlRelaxNGFree((xmlRelaxNGPtr)schema);
    else xmlSchemaFree((xmlSchemaPtr)schema);
  }
  xmlFreeDoc(doc);
  if (!schema)
    rb_raise(g_syntax, "%s", g_issue_count ? g_issues[0].message : "invalid schema");
  VALUE out = rb_ary_new();
  for (int i = 0; i < g_issue_count; i++) {
    g_schema_issue *issue = &g_issues[i];
    rb_ary_push(out, rb_ary_new_from_args(7, rb_utf8_str_new_cstr(issue->message),
      *issue->path ? rb_utf8_str_new_cstr(issue->path) : Qnil, INT2NUM(issue->domain),
      INT2NUM(issue->code), INT2NUM(issue->level), INT2NUM(issue->line), INT2NUM(issue->column)));
  }
  return out;
}
