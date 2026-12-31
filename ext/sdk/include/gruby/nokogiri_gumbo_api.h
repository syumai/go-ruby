// Reuse the upstream HTML5 tree builder from gumbo.c.
#include "mri.h"
#include <nokogiri.h>
#include <nokogiri_gumbo.h>
#include "html5_result.h"
#undef snprintf
static void build_tree(xmlDocPtr, xmlNodePtr, const GumboNode *);
static xmlDocPtr new_html_doc(const char *, const char *, const char *);
xmlDocPtr gr_gumbo_doc(const char *bytes, size_t size, int attributes, int depth, int noscript, const char *tag, int ns, int errors, gr_html_result *result) {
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
    opts.max_tree_depth++;
  }
  GumboOutput *out = gumbo_parse_with_options(&opts, bytes, size);
  if (!out) return NULL;
  xmlDocPtr doc = NULL;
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
        free(message);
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
      free(message);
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
