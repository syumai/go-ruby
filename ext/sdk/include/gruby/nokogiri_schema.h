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
