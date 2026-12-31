// Reuse the upstream HTML5 tree builder from gumbo.c.
#include "mri.h"
#include <nokogiri.h>
#include <nokogiri_gumbo.h>
#include "html5_result.h"
#undef snprintf
#include <setjmp.h>
#include <limits.h>

// Gumbo disables both its depth and clone limits for UINT_MAX. Bound all
// allocations in that mode, including intermediate nodes lost on failure.
// Gumbo's own allocator aborts on NULL, so unwind before returning to it.
#define GR_GUMBO_CAP (96u << 20)
typedef struct {
  jmp_buf escape;
  unsigned char *base;
  size_t used;
} gr_gumbo_arena;
static _Thread_local gr_gumbo_arena *gr_arena;

void *gr_gumbo_malloc(size_t size) {
  if (!gr_arena) return malloc(size);
  size_t align = _Alignof(max_align_t);
  size_t start = (gr_arena->used + sizeof(size_t) + align - 1) / align * align;
  if (start >= GR_GUMBO_CAP || size > GR_GUMBO_CAP - start)
    longjmp(gr_arena->escape, 1);
  size_t *ptr = (size_t *)(gr_arena->base + start);
  ptr[-1] = size;
  gr_arena->used = start + size;
  return ptr;
}
void *gr_gumbo_realloc(void *old, size_t size) {
  if (!gr_arena) return realloc(old, size);
  void *ptr = gr_gumbo_malloc(size);
  if (old) {
    size_t length = ((size_t *)old)[-1];
    memcpy(ptr, old, length < size ? length : size);
  }
  return ptr;
}
void gr_gumbo_free(void *ptr) {
  if (!gr_arena) free(ptr);
}

// Keep a separate bound for conversion into libxml's tree.
static int gr_gumbo_fits(const GumboNode *node, unsigned depth) {
  const GumboVector *children;
  if (node->type == GUMBO_NODE_DOCUMENT) children = &node->v.document.children;
  else if (node->type == GUMBO_NODE_ELEMENT || node->type == GUMBO_NODE_TEMPLATE)
    children = &node->v.element.children;
  else return 1;
  if (!depth) return 0;
  for (unsigned i = 0; i < children->length; i++)
    if (!gr_gumbo_fits(children->data[i], depth - 1)) return 0;
  return 1;
}

static void build_tree(xmlDocPtr, xmlNodePtr, const GumboNode *);
static xmlDocPtr new_html_doc(const char *, const char *, const char *);
static xmlDocPtr gr_gumbo_parse(const char *bytes, size_t size, int attributes, int depth, int noscript, const char *tag, int ns, int errors, gr_html_result *result) {
  GumboOptions opts = kGumboDefaultOptions;
  opts.max_attributes = attributes;
  opts.max_tree_depth = depth;
  opts.max_errors = errors;
  opts.parse_noscript_content_as_text = noscript;
  if (tag) {
    opts.fragment_context = tag;
    opts.quirks_mode = result->quirks;
    opts.fragment_context_has_form_ancestor = result->form;
    opts.fragment_encoding = result->encoding;
    opts.fragment_namespace = ns;
    if (depth >= 0) opts.max_tree_depth++;
  }
  GumboOutput *out = gumbo_parse_with_options(&opts, bytes, size);
  if (!out) return NULL;
  xmlDocPtr doc = NULL;
  if (depth < 0 && out->status == GUMBO_STATUS_OK && !gr_gumbo_fits(out->document, tag ? 514 : 513))
    out->status = GUMBO_STATUS_TREE_TOO_DEEP;
  if (out->status == GUMBO_STATUS_OK) {
    const GumboDocument *root = &out->document->v.document;
    if (root->has_doctype && strlen(root->name) < sizeof(result->doctype))
      strcpy(result->doctype, root->name);
    result->quirks = root->doc_type_quirks_mode;
    size_t used = 0;
    for (unsigned i = 0; i < out->errors.length && i < 32; i++) {
      GumboError *err = out->errors.data[i];
      GumboSourcePosition pos = gumbo_error_position(err);
      const char *code = gumbo_error_code(err);
      char *message = NULL;
      size_t len = gumbo_caret_diagnostic_to_string(err, bytes, size, &message);
      if (!message || len > sizeof(result->messages) - used) {
        gr_gumbo_free(message);
        break;
      }
      gr_html_issue *issue = &result->issues[result->count++];
      issue->line = pos.line;
      issue->column = pos.column;
      issue->offset = used;
      issue->length = len;
      if (code) snprintf(issue->code, sizeof(issue->code), "%s", code);
      memcpy(result->messages + used, message, len);
      used += len;
      gr_gumbo_free(message);
    }
    doc = new_html_doc(NULL, NULL, NULL);
    build_tree(doc, (xmlNodePtr)doc, out->document);
    // Store a namespace-aware UTF-8 snapshot. Reapplying HTML4 parsing
    // here would discard the foreign element namespaces built by Gumbo.
    doc->type = XML_DOCUMENT_NODE;
    doc->encoding = xmlStrdup(BAD_CAST "UTF-8");
  } else {
    snprintf(result->failure, sizeof(result->failure), "%s", gumbo_status_to_string(out->status));
  }
  gumbo_destroy_output(out);
  return doc;
}

xmlDocPtr gr_gumbo_doc(const char *bytes, size_t size, int attributes, int depth, int noscript, const char *tag, int ns, int errors, gr_html_result *result) {
  if (depth >= 0)
    return gr_gumbo_parse(bytes, size, attributes, depth, noscript, tag, ns, errors, result);
  unsigned char *base = malloc(GR_GUMBO_CAP);
  if (!base) return NULL;
  gr_gumbo_arena arena = {.base = base};
  gr_arena = &arena;
  xmlDocPtr doc = NULL;
  if (setjmp(arena.escape) == 0)
    doc = gr_gumbo_parse(bytes, size, attributes, depth, noscript, tag, ns, errors, result);
  else
    snprintf(result->failure, sizeof(result->failure), "HTML5 parser allocation limit exceeded");
  gr_arena = NULL;
  free(base);
  return doc;
}
