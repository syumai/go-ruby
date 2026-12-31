// Compiled with the source gem's private libxml2 and upstream schema
// objects. No libxml symbols from this module are visible to the host.
#include <stdint.h>
#include <stdio.h>
#include <string.h>
#include <libxml/parser.h>
#include <libxml/xmlschemas.h>
#include <libxml/relaxng.h>
#include "nokogiri_schema_wire.h"

typedef uintptr_t word;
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
static _Thread_local g_schema_issue *g_issues;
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

static _Thread_local const gr_schema_part *g_resources;
static _Thread_local int g_resource_count, g_denied;

static int g_safe_xml(const gr_schema_part *input) {
  if (!input->size || input->size > 65535 || memchr(input->data, 0, input->size))
    return 0;
  for (size_t i = 0; i + 9 <= input->size; ++i)
    if (!memcmp(input->data + i, "<!DOCTYPE", 9)) return 0;
  return 1;
}
#define GR_SCHEMA_FLAGS (XML_PARSE_NONET | XML_PARSE_NO_XXE | XML_PARSE_NOERROR | XML_PARSE_NOWARNING)
static xmlDocPtr g_parse_part(const gr_schema_part *input) {
  if (!g_safe_xml(input)) return NULL;
  return xmlReadMemory(input->data, (int)input->size, NULL, "UTF-8", GR_SCHEMA_FLAGS);
}

// xmlschemas.c and relaxng.c call this instead of opening a path. Only
// single-component XSD imports from the immutable guest snapshot qualify.
xmlDocPtr gr_schema_input(xmlParserCtxtPtr ctxt, const char *url, const char *encoding, int options) {
  (void)encoding;
  (void)options;
  for (int i = 0; url && i < g_resource_count; i++) {
    const gr_schema_part *part = g_resources + i;
    if (strcmp(part->name, url) || !g_safe_xml(part)) continue;
    xmlDocPtr doc = xmlCtxtReadMemory(ctxt, part->data, (int)part->size, url, "UTF-8", GR_SCHEMA_FLAGS);
    if (doc && g_schema_local(doc->children, 1)) return doc;
    if (doc) xmlFreeDoc(doc);
    break;
  }
  g_denied = 1;
  return NULL;
}

int gr_schema_run(int rng, const gr_schema_part *parts, int count,
                  const gr_schema_part *instance, g_schema_issue *issues) {
  if (!g_schema_read[rng] || !g_schema_validate[rng]) return -1;
  xmlDocPtr doc = g_parse_part(parts);
  if (!doc || !g_schema_local(doc->children, !rng && count > 1)) {
    if (doc) xmlFreeDoc(doc);
    return -1;
  }
  g_resources = parts + 1;
  g_resource_count = rng ? 0 : count - 1;
  g_issues = issues;
  g_issue_count = g_denied = 0;
  word args[] = {(word)doc, 1};
  word schema = g_schema_read[rng](2, args, 0);
  if (schema && instance && !g_denied) {
    g_issue_count = 0;
    xmlDocPtr target = g_parse_part(instance);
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
  g_resources = NULL;
  g_resource_count = 0;
  g_issues = NULL;
  return (!schema || g_denied) ? -1 : g_issue_count;
}
