// Compile the upstream memory readers against libxml2. Keep the xmlDoc
// inside this call, then give the guest an owned UTF-8 snapshot.
#include <ruby.h>
#include <libxml/HTMLparser.h>
#include <libxml/HTMLtree.h>
#include <libxml/globals.h>
#include <libxml/tree.h>
#include <libxml/xmlerror.h>
#include <libxml/xmlsave.h>
#include <libxml/xmlwriter.h>
#include <libxslt/xslt.h>
#include <libxslt/xsltconfig.h>
#include <libxslt/extensions.h>
#include <libexslt/exslt.h>
#include <pthread.h>

static VALUE g_syntax;
// libxml can invoke this callback while it owns buffers. Never longjmp
// out of its error handler. Collect the first diagnostic in bounded storage.
static _Thread_local char g_diagnostic[512];
static _Thread_local int g_entity_loop, g_error_code, g_error_line, g_error_column, g_error_level;
#if LIBXML_VERSION >= 21200
static void g_xml_error(void *context, const xmlError *error) {
#else
static void g_xml_error(void *context, xmlError *error) {
#endif
  (void)context;
  if (error && !g_diagnostic[0]) g_error_code = error->code;
  if (error && error->code == XML_ERR_ENTITY_LOOP)
    g_entity_loop = 1;
  if (!g_diagnostic[0] && error && error->message &&
      error->code == XML_WAR_UNDECLARED_ENTITY) {
    snprintf(g_diagnostic, sizeof(g_diagnostic), "%d:%d: %s: %s",
             error->line, error->int2,
             error->level == XML_ERR_WARNING ? "WARNING" : "ERROR", error->message);
    g_diagnostic[strcspn(g_diagnostic, "\n")] = 0;
  }
  if (!g_diagnostic[0] && error && error->message) {
    g_error_line = error->line;
    g_error_column = error->int2;
    g_error_level = error->level;
    snprintf(g_diagnostic, sizeof(g_diagnostic), "%s", error->message);
  }
}
static _Thread_local xmlStructuredErrorFunc g_previous;
static _Thread_local void *g_context;
static _Thread_local VALUE g_errors;
static void g_handler(VALUE errors) {
  if (errors) {
    g_diagnostic[0] = g_entity_loop = 0;
    g_error_line = g_error_column = g_error_level = 0;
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

// Validate references before serializing the root. Only copy nodes
// already parsed by libxml. Never request DTD loading
// or XML_PARSE_NOENT, which could open files outside the guest. Bound the
// sum of replacements and reject nested references, including in attributes.
static _Thread_local int g_keep_references, g_can_recover, g_default_attrs;
static _Thread_local size_t g_replacement_limit;

// Bound both the absolute output and amplification from short inputs.
static size_t g_entity_limit(size_t input) {
  if (input < 32768) return 65536;
  return input > 524288 ? 1048576 : 2 * input;
}
static int g_inline_entities(xmlNodePtr first, size_t *remaining, int nested, int keep) {
  for (xmlNodePtr node = first, next; node; node = next) {
    next = node->next;
    if (node->type == XML_ENTITY_REF_NODE) {
      if (nested)
        return 0;
      xmlEntityPtr ent = xmlGetDocEntity(node->doc, node->name);
      // An unloaded external subset may leave an unresolved reference.
      // Keep the reference inert. Never ask libxml to open the system ID.
      if ((!ent && node->doc->intSubset && node->doc->intSubset->SystemID) ||
          (ent && ent->etype == XML_EXTERNAL_GENERAL_PARSED_ENTITY && ent->SystemID &&
           (!xmlStrncmp(ent->SystemID, BAD_CAST "http://", 7) ||
            !xmlStrncmp(ent->SystemID, BAD_CAST "https://", 8)))) {
        if (!keep) {
          xmlUnlinkNode(node);
          xmlFreeNode(node);
        }
        continue;
      }
      if (!ent || ent->etype != XML_INTERNAL_GENERAL_ENTITY || !ent->content ||
          (!ent->children && ent->content[0]))
        return 0;
      size_t cost = (size_t)xmlStrlen(ent->content) + 1;
      if (cost > *remaining || !g_inline_entities(ent->children, remaining, 1, keep))
        return 0;
      *remaining -= cost;
      if (keep) continue;
      for (xmlNodePtr part = ent->children; part; part = part->next) {
        xmlNodePtr copy = xmlDocCopyNode(part, node->doc, 1);
        if (!copy)
          return 0;
        if (!xmlAddPrevSibling(node, copy)) {
          xmlFreeNode(copy);
          return 0;
        }
      }
      xmlUnlinkNode(node);
      xmlFreeNode(node);
    } else if (node->type == XML_ELEMENT_NODE) {
      for (xmlAttrPtr a = node->properties; a; a = a->next)
        if (!g_inline_entities(a->children, remaining, nested, keep))
          return 0;
      if (!g_inline_entities(node->children, remaining, nested, keep))
        return 0;
    }
  }
  return 1;
}

// htmlNodeDump enables indentation, which would add text nodes on
// reparsing the snapshot and change the positions of fragment children.
static int g_html_dump(xmlBufferPtr out, xmlDocPtr doc, xmlNodePtr node) {
  xmlOutputBufferPtr writer = xmlOutputBufferCreateBuffer(out, NULL);
  if (!writer)
    return -1;
  htmlNodeDumpFormatOutput(writer, doc, node, "UTF-8", 0);
  return xmlOutputBufferClose(writer) < 0 ? -1 : (int)xmlBufferLength(out);
}

// Large snapshots cannot fit in a single 64 KiB result. The caller
// lends a mutable guest string for this synchronous parse only.
static _Thread_local VALUE g_snapshot_buffer;
// In recovery mode libxml can return a partial tree after stopping a
// recursive expansion. Never ask xmlNodeGetContent to follow those links.
static void g_discard_entity_refs(xmlNodePtr first) {
  for (xmlNodePtr p = first, next; p; p = next) {
    next = p->next;
    if (p->type == XML_ENTITY_REF_NODE) {
      xmlUnlinkNode(p);
      xmlFreeNode(p);
    } else if (p->type == XML_ELEMENT_NODE) {
      for (xmlAttrPtr attr = p->properties; attr; attr = attr->next)
        g_discard_entity_refs(attr->children);
      g_discard_entity_refs(p->children);
    }
  }
}

// Apply plain defaults from declarations libxml has already parsed.
// XML_PARSE_DTDATTR would also enable loading external subsets. Keep
// those loaders disabled and charge every copy to the expansion budget.
static int g_apply_defaults(xmlNodePtr node, xmlDtdPtr dtd, size_t *budget) {
  for (; node; node = node->next) {
    if (node->type != XML_ELEMENT_NODE) continue;
    xmlElementPtr decl = node->ns && node->ns->prefix ? NULL : xmlGetDtdElementDesc(dtd, node->name);
    for (xmlAttributePtr a = decl ? decl->attributes : NULL; a; a = a->nexth) {
      if (!a->defaultValue || a->prefix || xmlStrEqual(a->name, BAD_CAST "xmlns")) continue;
      xmlAttrPtr prop = node->properties;
      while (prop && (prop->ns || !xmlStrEqual(prop->name, a->name))) prop = prop->next;
      if (prop) continue;
      size_t cost = (size_t)xmlStrlen(a->name) + xmlStrlen(a->defaultValue) + 4;
      if (cost > *budget || xmlStrchr(a->defaultValue, '&')) return 0;
      *budget -= cost;
      if (!xmlNewProp(node, a->name, a->defaultValue)) return 0;
    }
    if (!g_apply_defaults(node->children, dtd, budget)) return 0;
  }
  return 1;
}

static VALUE g_snapshot_limit(xmlDocPtr doc, int *discarded, int markup_limit) {
  xmlNodePtr root = xmlDocGetRootElement(doc);
  if (!root && (doc->intSubset || doc->type == XML_DOCUMENT_NODE)) {
    xmlFreeDoc(doc);
    return rb_ary_new_from_args(2, rb_utf8_str_new_cstr(""), rb_utf8_str_new_cstr(""));
  }
  xmlBufferPtr output = xmlBufferCreate();
  int html = doc->type == XML_HTML_DOCUMENT_NODE;
  int n = -1;
  // libxml 2.13 retains unresolved references even without a DTD.
  // Under NOENT a recovered document must omit them without loading files.
  if (!html && !doc->intSubset && g_can_recover && !g_keep_references)
    g_discard_entity_refs(root);
  if (!html && doc->intSubset && g_can_recover) {
    // Check the complete expansion before mutating the DOM. In recovery
    // mode a rejected NOENT request must not leave half-expanded data.
    size_t budget = g_replacement_limit;
    if (g_entity_loop || (!g_keep_references && !g_inline_entities(root, &budget, 0, 1))) {
      g_discard_entity_refs(root);
      *discarded = 1;
    }
  }
  size_t remaining = g_replacement_limit;
  if (root && output && (html || !doc->intSubset ||
                         (!doc->extSubset && g_inline_entities(root, &remaining, 0, g_keep_references)))) {
    if (html) {
      n = g_html_dump(output, doc, root);
    } else {
      // Comments and processing instructions may be siblings of the
      // document element. Keep those nodes without copying the DTD.
      n = 0;
      for (xmlNodePtr node = doc->children; node; node = node->next) {
        if (node != root && node->type != XML_COMMENT_NODE && node->type != XML_PI_NODE)
          continue;
        // In recovery mode a misplaced XML declaration is a PI. Keep it
        // away from byte zero so a reparse does not consume it as a prolog.
        if (!n && node->type == XML_PI_NODE && xmlStrEqual(node->name, BAD_CAST "xml")) {
          if (xmlBufferCat(output, BAD_CAST " ")) { n = -1; break; }
          n++;
        }
        int bytes = xmlNodeDump(output, doc, node, 0, 0);
        if (bytes < 0 || bytes > INT_MAX - n) { n = -1; break; }
        n += bytes;
      }
    }
  }
  xmlChar *text = n >= 0 ? xmlNodeGetContent(root) : NULL;
  xmlFreeDoc(doc);
  size_t len = text ? (size_t)xmlStrlen(text) : 0;
  size_t total = (n < 0 ? 0 : (size_t)n) + len;
  if (!text || n > markup_limit || len > 1048576 || gruby_sdk_state.count > 4080 ||
      gruby_sdk_state.used > 4080) {
    if (output)
      xmlBufferFree(output);
    if (text)
      xmlFree(text);
    rb_raise(g_syntax, "invalid or oversized document or unsupported XML DTD");
  }
  VALUE markup, content;
  if (total + gruby_sdk_state.offset + 2048 >= sizeof(gruby_sdk_state.strings)) {
    // Return lengths even if the buffer is too small so the guest can
    // retry with the exact size. No host pointers survive the call.
    VALUE buf = g_snapshot_buffer;
    if (buf && total <= buf->len) {
      memcpy(buf->ptr, xmlBufferContent(output), n);
      memcpy(buf->ptr + n, text, len);
    }
    markup = INT2NUM(n);
    content = INT2NUM((int)len);
  } else {
    markup = rb_utf8_str_new(xmlBufferContent(output), n);
    content = rb_utf8_str_new((char *)text, len);
  }
  xmlBufferFree(output);
  xmlFree(text);
  return rb_ary_new_from_args(2, markup, content);
}
static VALUE g_snapshot(xmlDocPtr doc, int *discarded) {
  return g_snapshot_limit(doc, discarded, 2097152);
}
_Thread_local void *gr_doc;
typedef uintptr_t word;
typedef word (*reader)(word, word, word, word, word);
static reader read_doc[2];
static word (*entity)(word, word);
void gr_xml_reader(int html, reader fn) { read_doc[html] = fn; }
void gr_xml_entity(word (*fn)(word, word)) { entity = fn; }
word gr_xml_text(const char *p) { return (word)rb_utf8_str_new_cstr(p); }
word gr_xml_signed(int n) { return (word)INT2NUM(n); }
extern word gr_node_encode(word);
static VALUE g_node_encode(VALUE mod, VALUE text) {
  Check_Type(text, T_STRING);
  return (VALUE)gr_node_encode((word)rb_str_new(RSTRING_PTR(text), RSTRING_LEN(text)));
}
word gr_xml_concat(word first, word second) {
  VALUE a = (VALUE)first, b = (VALUE)second;
  long n = RSTRING_LEN(a), m = RSTRING_LEN(b);
  if (n > LONG_MAX - m) g_fail();
  VALUE joined = rb_str_new(NULL, n + m);
  memcpy(RSTRING_PTR(joined), RSTRING_PTR(a), n);
  memcpy(RSTRING_PTR(joined) + n, RSTRING_PTR(b), m);
  return (word)joined;
}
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
  int discarded = 0;
  // The normalized markup omits the declaration. Keep the parser's
  // metadata before g_snapshot releases the libxml document.
  char version[32] = {0}, encoding[128] = {0};
  if (doc->version && xmlStrlen(doc->version) < (int)sizeof(version))
    memcpy(version, doc->version, xmlStrlen(doc->version));
  if (doc->encoding && xmlStrlen(doc->encoding) < (int)sizeof(encoding))
    memcpy(encoding, doc->encoding, xmlStrlen(doc->encoding));
  if (g_default_attrs && doc->intSubset && doc->type == XML_DOCUMENT_NODE) {
    size_t budget = g_replacement_limit;
    if (!g_apply_defaults(xmlDocGetRootElement(doc), doc->intSubset, &budget)) {
      if (!g_can_recover) {
        xmlFreeDoc(doc);
        rb_raise(g_syntax, "unsupported or excessive default attributes");
      }
      discarded = 1;
    }
  }
  VALUE out = g_snapshot(doc, &discarded);
  if (discarded && !RARRAY_LEN((VALUE)errors))
    rb_ary_push((VALUE)errors, rb_utf8_str_new_cstr("Unsupported or excessive XML entity expansion"));
  rb_ary_push(out, (VALUE)errors);
  rb_ary_push(out, *version ? rb_utf8_str_new_cstr(version) : Qnil);
  rb_ary_push(out, *encoding ? rb_utf8_str_new_cstr(encoding) : Qnil);
  if (g_error_level && RARRAY_LEN((VALUE)errors))
    rb_ary_push(out, rb_ary_new_from_args(3, INT2NUM(g_error_line),
                                        INT2NUM(g_error_column), INT2NUM(g_error_level)));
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
#include <gruby/nokogiri_xslt.h>
#include <gruby/nokogiri_dtd.h>
#include <gruby/nokogiri_schema.h>
#include <gruby/nokogiri_sax_adapter.h>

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

  xmlStructuredErrorFunc previous = xmlStructuredError;
  void *context = xmlStructuredErrorContext;
  if (session && session->watch)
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

// Use libxml's HTML serializer for XML elements too. Its rules for
// void elements and raw text differ from xmlNodeDump.
static VALUE g_element_html(VALUE owner, VALUE input) {
  (void)owner;
  Check_Type(input, T_STRING);
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  s->doc = g_reparse(RSTRING_PTR(input), (int)RSTRING_LEN(input), 0);
  if (!s->doc || s->doc->intSubset || s->doc->extSubset || !xmlDocGetRootElement(s->doc)) {
    g_xpath_clear(s);
    return Qnil;
  }
  s->buffer = xmlBufferCreate();
  if (!s->buffer || g_html_dump(s->buffer, s->doc, xmlDocGetRootElement(s->doc)) < 0)
    rb_raise(g_syntax, "cannot serialize HTML element");
  VALUE data = rb_utf8_str_new((const char *)xmlBufferContent(s->buffer), xmlBufferLength(s->buffer));
  g_xpath_clear(s);
  return data;
}

size_t gr_document_size(xmlDocPtr);
static VALUE g_document_size(VALUE owner, VALUE input, VALUE html) {
  (void)owner;
  Check_Type(input, T_STRING);
  long length = RSTRING_LEN(input);
  if (!length || length > 8 * 1024 * 1024) return Qnil;
  // Upstream recursively follows children. Never walk through shared
  // entity declarations, and retain libxml's normal depth limits.
  xmlDocPtr doc = g_reparse(RSTRING_PTR(input), (int)length, RTEST(html));
  if (!doc) return Qnil;
  size_t bytes = 0;
  if (!doc->extSubset && (!doc->intSubset || !doc->intSubset->children))
    bytes = gr_document_size(doc);
  xmlFreeDoc(doc);
  return bytes ? ULL2NUM(bytes) : Qnil;
}

void gr_remove_namespaces(xmlDocPtr);
static VALUE g_strip_namespaces(VALUE owner, VALUE input) {
  (void)owner;
  Check_Type(input, T_STRING);
  xmlDocPtr doc = g_reparse(RSTRING_PTR(input), (int)RSTRING_LEN(input), 0);
  if (!doc || doc->intSubset || doc->extSubset) {
    if (doc) xmlFreeDoc(doc);
    rb_raise(g_syntax, "expected XML without a DTD");
  }
  gr_remove_namespaces(doc);
  int discarded = 0;
  return g_snapshot(doc, &discarded);
}

static VALUE g_output_string(g_xpath_state *s, VALUE buffer) {
  size_t length = xmlBufferLength(s->buffer);
  VALUE data;
  if (length > 1048576)
    rb_raise(g_syntax, "formatted document exceeds 1 MiB");
  if (length + gruby_sdk_state.offset + 2048 >= sizeof(gruby_sdk_state.strings)) {
    if (!NIL_P(buffer) && length <= buffer->len)
      memcpy(buffer->ptr, xmlBufferContent(s->buffer), length);
    data = LONG2NUM((long)length);
  } else {
    data = rb_utf8_str_new((const char *)xmlBufferContent(s->buffer), length);
  }
  g_xpath_clear(s);
  return data;
}

static VALUE g_format_tree(VALUE input, VALUE indentation, VALUE options, int html, int whole, VALUE buffer) {
  Check_Type(input, T_STRING);
  const char *indent = StringValueCStr(indentation);
  int flags = NUM2INT(options) & (XML_SAVE_FORMAT | XML_SAVE_NO_DECL | XML_SAVE_NO_EMPTY);
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  xmlNodePtr node = NULL;
  if (html) {
    flags |= (NUM2INT(options) & XML_SAVE_XHTML) ? XML_SAVE_XHTML : XML_SAVE_AS_XML;
    // Do not insert implicit html/body elements around a single element.
    int parse = HTML_PARSE_NONET | HTML_PARSE_NODEFDTD | HTML_PARSE_NOERROR | HTML_PARSE_NOWARNING;
    if (!whole) parse |= HTML_PARSE_NOIMPLIED;
    const char *bytes = RSTRING_PTR(input);
    int length = (int)RSTRING_LEN(input);
    xmlStructuredErrorFunc previous_error = xmlStructuredError;
    void *previous_context = xmlStructuredErrorContext;
    xmlSetStructuredErrorFunc(NULL, g_xml_error);
    s->doc = htmlReadMemory(bytes, length, NULL, "UTF-8", parse);
    xmlSetStructuredErrorFunc(previous_context, previous_error);
    if (s->doc) node = xmlDocGetRootElement(s->doc);
  } else {
    s->doc = g_reparse(RSTRING_PTR(input), (int)RSTRING_LEN(input), 0);
  }
  if (!s->doc || (!whole && !node) || s->doc->intSubset || s->doc->extSubset || strlen(indent) > 128) {
    g_xpath_clear(s);
    return Qnil;
  }
  // g_reparse reads a UTF-8 snapshot. The original document had no
  // encoding declaration. Remove the synthetic encoding before saving.
  const xmlChar *encoding = s->doc->encoding;
  s->buffer = xmlBufferCreate();
  if (!s->buffer) rb_raise(g_syntax, "cannot allocate XML output");
  // Older libxml2 versions expose indentation only through thread-local
  // settings. Restore both before any SDK operation can raise.
  const char *previous = xmlTreeIndentString;
  int enabled = xmlIndentTreeOutput;
  s->doc->encoding = NULL;
  xmlTreeIndentString = indent;
  xmlIndentTreeOutput = *indent != 0;
  xmlSaveCtxtPtr save = xmlSaveToBuffer(s->buffer, NULL, flags);
  long written = !save ? -1 : whole ? xmlSaveDoc(save, s->doc) : xmlSaveTree(save, node);
  int status = save ? xmlSaveClose(save) : -1;
  s->doc->encoding = encoding;
  xmlTreeIndentString = previous;
  xmlIndentTreeOutput = enabled;
  if (written < 0 || status < 0)
    rb_raise(g_syntax, "failed to format XML");
  return g_output_string(s, buffer);
}

static VALUE g_format_xml(VALUE owner, VALUE input, VALUE indentation, VALUE options) {
  return g_format_tree(input, indentation, options, 0, 1, Qnil);
}
static VALUE g_format_html(VALUE owner, VALUE input, VALUE indentation, VALUE options, VALUE target) {
  VALUE buffer = rb_ary_entry(target, 1);
  if (!NIL_P(buffer)) {
    rb_str_modify(buffer);
    if (!buffer->borrowed || buffer == input || buffer == indentation)
      rb_raise(rb_eArgError, "expected a separate guest output buffer");
  }
  return g_format_tree(input, indentation, options, 1, RTEST(rb_ary_entry(target, 0)), buffer);
}

static VALUE g_xml_save_options(VALUE owner, VALUE input, VALUE encoding, VALUE options) {
  int flags = NUM2INT(options) & (XML_SAVE_FORMAT | XML_SAVE_NO_DECL | XML_SAVE_NO_EMPTY);
  (void)owner;
  Check_Type(input, T_STRING);
  const char *name = StringValueCStr(encoding);
  if (!*name || strlen(name) > 100 ||
      name[strspn(name, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._:-")])
    rb_raise(g_syntax, "invalid encoding");
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  s->doc = g_reparse(RSTRING_PTR(input), (int)RSTRING_LEN(input), 0);
  size_t remaining = g_entity_limit(RSTRING_LEN(input));
  if (!s->doc || (s->doc->intSubset &&
                  (s->doc->extSubset ||
                   !g_inline_entities(xmlDocGetRootElement(s->doc), &remaining, 0, 1))) ||
      !(s->buffer = xmlBufferCreate()))
    rb_raise(g_syntax, "invalid XML input");
  xmlSaveCtxtPtr save = xmlSaveToBuffer(s->buffer, name, flags);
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

static VALUE g_xml_save(VALUE owner, VALUE input, VALUE encoding) {
  return g_xml_save_options(owner, input, encoding, INT2NUM(0));
}

static VALUE g_attribute_xml(VALUE self, VALUE name, VALUE value, VALUE html, VALUE empty) {
  const xmlChar *key = BAD_CAST StringValueCStr(name);
  const xmlChar *text = BAD_CAST StringValueCStr(value);
  if (xmlValidateQName(key, 0))
    rb_raise(rb_eArgError, "invalid XML attribute name");
  if (RTEST(html) && (RTEST(empty) || htmlIsBooleanAttr(key)))
    return name;
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  s->buffer = xmlBufferCreate();
  if (!s->buffer)
    rb_raise(g_syntax, "cannot allocate attribute buffer");
  xmlBufferCat(s->buffer, key);
  xmlBufferCat(s->buffer, BAD_CAST "=\"");
  xmlAttrSerializeTxtContent(s->buffer, NULL, NULL, text);
  xmlBufferCat(s->buffer, BAD_CAST "\"");
  VALUE data = NOKOGIRI_STR_NEW2(xmlBufferContent(s->buffer));
  g_xpath_clear(s);
  return data;
}

// Mirror xml_node.c's reparenting operation on the adjacent text pair.
// libxml2 may consume the inserted node. Only the returned pointer tells
// us whether the two guest wrappers now refer to the same text.
static VALUE g_insert_text(VALUE self, VALUE pivot, VALUE incoming, VALUE where, VALUE buffer) {
  if (!NIL_P(buffer)) {
    rb_str_modify(buffer);
    if (!buffer->borrowed || buffer == pivot || buffer == incoming)
      rb_raise(rb_eArgError, "expected a separate guest output buffer");
  }
  const xmlChar *a = BAD_CAST StringValueCStr(pivot);
  const xmlChar *b = BAD_CAST StringValueCStr(incoming);
  int op = NUM2INT(where);
  if (op < -1 || op > 1) rb_raise(rb_eArgError, "invalid text insertion");
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  s->doc = xmlNewDoc(BAD_CAST "1.0");
  if (!s->doc) g_fail();
  xmlNodePtr parent = xmlNewDocNode(s->doc, NULL, BAD_CAST "parent", NULL);
  if (!parent) g_fail();
  xmlDocSetRootElement(s->doc, parent);
  xmlNodePtr old = xmlNewDocText(s->doc, a);
  if (!old) g_fail();
  if (!xmlAddChild(parent, old)) {
    xmlFreeNode(old);
    g_fail();
  }
  xmlNodePtr node = xmlNewDocText(s->doc, b);
  if (!node) g_fail();
  xmlNodePtr result = op < 0 ? xmlAddPrevSibling(old, node) :
                      op > 0 ? xmlAddNextSibling(old, node) : xmlAddChild(parent, node);
  if (!result) {
    xmlFreeNode(node);
    g_fail();
  }
  if (result != old) {
    g_xpath_clear(s);
    return Qnil;
  }
  s->buffer = xmlBufferCreate();
  if (!s->buffer || xmlBufferCat(s->buffer, result->content)) g_fail();
  return g_output_string(s, buffer);
}

// Update the HTTP Content-Type declaration on a disposable UTF-8 tree.
// Transcoding the serialized text remains the guest IO layer's job.
static VALUE g_html_charset(VALUE self, VALUE input, VALUE encoding, VALUE buffer) {
  if (!NIL_P(buffer)) {
    rb_str_modify(buffer);
    if (!buffer->borrowed || buffer == input || buffer == encoding)
      rb_raise(rb_eArgError, "expected a separate guest output buffer");
  }
  const char *name = StringValueCStr(encoding);
  if (!*name || strlen(name) > 100 ||
      name[strspn(name, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._:-")])
    rb_raise(g_syntax, "invalid encoding");
  Check_Type(input, T_STRING);
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  s->doc = g_reparse(RSTRING_PTR(input), (int)RSTRING_LEN(input), 1);
  xmlNodePtr root = s->doc ? xmlDocGetRootElement(s->doc) : NULL;
  if (!root || !htmlGetMetaEncoding(s->doc)) {
    g_xpath_clear(s);
    return Qnil;
  }
  s->buffer = xmlBufferCreate();
  if (!s->buffer || htmlSetMetaEncoding(s->doc, BAD_CAST name) < 0 ||
      g_html_dump(s->buffer, s->doc, root) < 0)
    rb_raise(g_syntax, "cannot update HTML encoding");
  return g_output_string(s, buffer);
}

// Rebuild a changed element using libxml's attribute escaping. Validate SDK
// values before opening the writer since the Ruby bridge may longjmp.
static VALUE g_element_xml_into(VALUE self, VALUE name, VALUE attrs, VALUE children, VALUE buffer) {
  if (!NIL_P(buffer)) {
    rb_str_modify(buffer);
    if (!buffer->borrowed || buffer == children || buffer == name)
      rb_raise(rb_eArgError, "expected a separate guest output buffer");
  }
  const xmlChar *tag = BAD_CAST StringValueCStr(name);
  const xmlChar *content = BAD_CAST StringValueCStr(children);
  if (xmlValidateQName(tag, 0))
    rb_raise(rb_eArgError, "invalid XML element name");
  Check_Type(attrs, T_ARRAY);
  long count = RARRAY_LEN(attrs);
  for (long i = 0; i < count; i++) {
    VALUE pair = rb_ary_entry(attrs, i);
    Check_Type(pair, T_ARRAY);
    VALUE key = rb_ary_entry(pair, 0), value = rb_ary_entry(pair, 1);
    const char *attr = StringValueCStr(key);
    if (strncmp(attr, "xmlns:", 6) && xmlValidateQName(BAD_CAST attr, 0))
      rb_raise(rb_eArgError, "invalid XML attribute name");
    (void)StringValueCStr(value);
  }
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  s->buffer = xmlBufferCreate();
  xmlTextWriterPtr writer = s->buffer ? xmlNewTextWriterMemory(s->buffer, 0) : NULL;
  if (!writer)
    rb_raise(g_syntax, "cannot create XML writer");
  int status = xmlTextWriterStartElement(writer, tag);
  for (long i = 0; i < count && status >= 0; i++) {
    VALUE pair = rb_ary_entry(attrs, i);
    VALUE key = rb_ary_entry(pair, 0), value = rb_ary_entry(pair, 1);
    // create_element preserves malformed xmlns names as ordinary attributes
    // on the Ruby node. Never emit them as declarations in the XPath snapshot.
    const char *attr = RSTRING_PTR(key);
    if (!strncmp(attr, "xmlns:", 6) && xmlValidateQName(BAD_CAST attr, 0))
      continue;
    status = xmlTextWriterWriteAttribute(writer, BAD_CAST attr,
                                         BAD_CAST RSTRING_PTR(value));
  }
  if (status >= 0 && *content)
    status = xmlTextWriterWriteRaw(writer, content);
  if (status >= 0)
    status = xmlTextWriterEndElement(writer);
  if (status >= 0)
    status = xmlTextWriterFlush(writer);
  xmlFreeTextWriter(writer);
  if (status < 0)
    rb_raise(g_syntax, "cannot serialize XML element");
  return g_output_string(s, buffer);
}

static VALUE g_element_xml(VALUE self, VALUE name, VALUE attrs, VALUE children) {
  return g_element_xml_into(self, name, attrs, children, Qnil);
}

static const char *g_input_encoding(VALUE value) {
  if (NIL_P(value)) return NULL;
  const char *name = StringValueCStr(value);
  if (!*name || strlen(name) > 100 ||
      name[strspn(name, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._:-")])
    rb_raise(rb_eArgError, "invalid input encoding");
  return name;
}
static VALUE g_read(VALUE owner, VALUE html, VALUE input, VALUE recover, VALUE options) {
  VALUE encoding = rb_ary_entry(options, 0);
  VALUE buffer = rb_ary_entry(options, 1);
  if (!NIL_P(buffer)) {
    rb_str_modify(buffer);
    if (!buffer->borrowed || buffer == input || buffer == encoding)
      rb_raise(rb_eArgError, "expected a separate guest output buffer");
  }
  // Never accept arbitrary libxml flags or caller-supplied paths.
  // Reserve room for the error handler before libxml owns a document.
  if (gruby_sdk_state.count > 4060 || gruby_sdk_state.used > 4060 ||
      gruby_sdk_state.offset + sizeof(g_diagnostic) + 32 >=
          sizeof(gruby_sdk_state.strings))
    rb_raise(g_syntax, "document exceeds SDK limits");
  VALUE flags =
      INT2NUM(XML_PARSE_NONET | (RTEST(recover) ? XML_PARSE_RECOVER : 0));
  // Let xmlReadMemory detect a declaration. The upstream translation
  // unit represents nil as a zero word, unlike the SDK's Qnil handle.
  if (!g_input_encoding(encoding))
    encoding = RTEST(html) ? rb_str_new_cstr("UTF-8") : (VALUE)0;
  Check_Type(input, T_STRING);
  g_replacement_limit = g_entity_limit(RSTRING_LEN(input));
  g_can_recover = RTEST(recover);
  g_keep_references = RTEST(rb_ary_entry(options, 2));
  g_default_attrs = RTEST(rb_ary_entry(options, 3));
  g_snapshot_buffer = buffer;
  VALUE result = (VALUE)read_doc[!!RTEST(html)]((word)owner, (word)input, 0, (word)encoding,
                                        (word)flags);
  g_snapshot_buffer = Qnil;
  return result;
}
// Register only the system EXSLT functions used for computation. Never
// put guest callback pointers or classes in the process-wide registry.
static void g_register_exslt(void) {
  exsltFuncRegister();
  exsltMathRegister();
  exsltDateRegister();
}
static VALUE g_xml_versions(VALUE owner) {
  static pthread_once_t once = PTHREAD_ONCE_INIT;
  pthread_once(&once, g_register_exslt);
  (void)owner;
  return rb_ary_new_from_args(
      8, rb_utf8_str_new_cstr(LIBXML_DOTTED_VERSION),
      rb_utf8_str_new_cstr(xmlParserVersion),
      rb_utf8_str_new_cstr(LIBXSLT_DOTTED_VERSION),
      rb_utf8_str_new_cstr(xsltEngineVersion),
      xmlHasFeature(XML_WITH_ICONV) == 1 ? Qtrue : Qfalse,
      xmlHasFeature(XML_WITH_ZLIB) == 1 ? Qtrue : Qfalse,
      xmlHasFeature(XML_WITH_HTTP) == 1 ? Qtrue : Qfalse,
      xsltExtModuleFunctionLookup(BAD_CAST "date-time", EXSLT_DATE_NAMESPACE) ? Qtrue : Qfalse);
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

// Let the upstream getter free its xmlChar* before reporting overflow.
static _Thread_local int g_reader_overflow;
word gr_reader_text(const char *p) {
  if (gruby_sdk_state.count >= 4096 ||
      strlen(p) + gruby_sdk_state.offset + 32 >= sizeof(gruby_sdk_state.strings)) {
    g_reader_overflow = 1;
    return (word)Qnil;
  }
  return gr_xml_text(p);
}
extern word gr_xml_fragment(xmlTextReaderPtr, int);
// Fetch fragments on demand. Materializing inner and outer markup for
// every cursor position would duplicate subtrees in the same SDK frame.
static VALUE g_reader_rows(VALUE owner, VALUE input, VALUE encoding, VALUE fragment) {
  const char *charset = g_input_encoding(encoding);
  g_reader_overflow = 0;
  int page = RB_TYPE_P(fragment, T_ARRAY);
  int requested = page ? 0 : NUM2INT(fragment);
  int offset = page ? NUM2INT(rb_ary_entry(fragment, 0)) : 0;
  if (requested < -1048576 || requested > 1048576 || offset < 0 || offset > 1048576)
    rb_raise(rb_eArgError, "invalid reader position");
  (void)owner;
  Check_Type(input, T_STRING);
  long n = RSTRING_LEN(input);
  if (n <= 0 || n > 1048576)
    rb_raise(g_syntax, "unsupported XML input");
  const char *source = RSTRING_PTR(input);
  if (memchr(source, 0, n))
    rb_raise(g_syntax, "unsupported XML input");
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  s->source = malloc(n + 1);
  if (!s->source)
    rb_raise(g_syntax, "failed to allocate XML input");
  memcpy(s->source, source, n);
  s->source[n] = 0;
  // Parse declarations as events only. Only the guest can supply an
  // external subset. Never forward guest flags or a base URI to libxml.
  int flags = XML_PARSE_NONET | XML_PARSE_NOERROR | XML_PARSE_NOWARNING;
#if LIBXML_VERSION >= 21300
  flags |= XML_PARSE_NO_XXE;
#endif
  // libxml 2.13 also reports reader diagnostics to the thread handler.
  // The scoped dispatcher restores it even on SDK exceptions.
  g_diagnostic[0] = 0;
  xmlSetStructuredErrorFunc(NULL, g_xml_error);
  s->reader = xmlReaderForMemory(s->source, (int)n, NULL, charset, flags);
  if (s->reader && (xmlTextReaderGetParserProp(s->reader, XML_PARSER_LOADDTD) ||
                    xmlTextReaderGetParserProp(s->reader, XML_PARSER_SUBST_ENTITIES) ||
                    xmlTextReaderGetParserProp(s->reader, XML_PARSER_VALIDATE)))
    rb_raise(g_syntax, "external resources disabled");
  if (s->reader)
    xmlTextReaderSetStructuredErrorHandler(s->reader, g_xml_error, NULL);
  VALUE rows = rb_ary_new();
  int status = -1;
  unsigned count = 0;
  while (s->reader && (status = xmlTextReaderRead(s->reader)) == 1) {
    if (++count <= (unsigned)offset) continue;
    if (!page && !requested && count > 128) break;
    if (requested) {
      if ((unsigned)abs(requested) != count) continue;
      if (!xmlTextReaderExpand(s->reader))
        rb_raise(g_syntax, "FATAL: %s", g_diagnostic[0] ? g_diagnostic : "invalid XML fragment");
      VALUE data = (VALUE)gr_xml_fragment(s->reader, requested > 0);
      g_xpath_clear(s);
      if (g_reader_overflow) rb_raise(g_syntax, "oversized reader fragment");
      return data;
    }
    // Preallocate all 18 fields. Geometric growth would consume 60
    // slots per row in the fixed-size SDK arena before returning a page.
    VALUE row = rb_ary_new2(18);
    gr_xml_fields(s->reader, gr_xml_push, (word)row);
    if (g_reader_overflow) break;
    const xmlChar *base = xmlTextReaderConstBaseUri(s->reader);
    rb_ary_push(row, base ? NOKOGIRI_STR_NEW2(base) : Qnil);
    VALUE attrs = rb_ary_new();
    if (xmlTextReaderMoveToFirstAttribute(s->reader) == 1) {
      do {
        const xmlChar *key = xmlTextReaderConstName(s->reader);
        const xmlChar *val = xmlTextReaderConstValue(s->reader);
        if (key && val)
          rb_ary_push(attrs, rb_ary_new_from_args(2, NOKOGIRI_STR_NEW2(key),
                                                   NOKOGIRI_STR_NEW2(val)));
      } while (xmlTextReaderMoveToNextAttribute(s->reader) == 1);
      xmlTextReaderMoveToElement(s->reader);
    }
    rb_ary_push(row, attrs);
    const xmlChar *enc = xmlTextReaderConstEncoding(s->reader);
    rb_ary_push(row, enc ? NOKOGIRI_STR_NEW2(enc) : Qnil);
    rb_ary_push(rows, row);
    // Replay the immutable source on the next page instead of retaining
    // a cursor or a guest memory pointer between native calls.
    if (page && (count - offset == 96 || gruby_sdk_state.used > 3400 ||
                 gruby_sdk_state.count > 3400 || gruby_sdk_state.offset > 32000)) {
      g_xpath_clear(s);
      return rb_ary_new_from_args(3, rows, Qtrue, Qnil);
    }
  }
  g_xpath_clear(s);
  if (page && !g_reader_overflow) {
    VALUE error = status ? NOKOGIRI_STR_NEW2(g_diagnostic[0] ? g_diagnostic : "invalid XML input") : Qnil;
    VALUE warning = !status && g_diagnostic[0] ? NOKOGIRI_STR_NEW2(g_diagnostic) : Qnil;
    return rb_ary_new_from_args(4, rows, Qfalse, error, warning);
  }
  if (status)
    rb_raise(g_syntax, "%s", g_diagnostic[0] ? g_diagnostic : "invalid or oversized XML reader input");
  return requested ? Qnil : rows;
}

static word (*g_pi_new)(int, word *, word);
void gr_register_pi(word (*fn)(int, word *, word)) { g_pi_new = fn; }
static VALUE g_pi_markup(VALUE self, VALUE name, VALUE content) {
  const char *target = StringValueCStr(name);
  const char *text = StringValueCStr(content);
  if (xmlValidateName(BAD_CAST target, 0) || !xmlStrcasecmp(BAD_CAST target, BAD_CAST "xml") ||
      strstr(text, "?>"))
    rb_raise(rb_eArgError, "invalid processing instruction");
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  s->doc = xmlNewDoc(BAD_CAST "1.0");
  if (!g_pi_new || !s->doc) rb_raise(g_syntax, "missing processing instruction constructor");
  word args[] = {(word)s->doc, (word)name, (word)content};
  xmlNodePtr pi = (xmlNodePtr)g_pi_new(3, args, 0);
  if (!pi) rb_raise(g_syntax, "invalid processing instruction");
  xmlAddChild((xmlNodePtr)s->doc, pi);
  s->buffer = xmlBufferCreate();
  if (!s->buffer || xmlNodeDump(s->buffer, s->doc, pi, 0, 0) < 0)
    rb_raise(g_syntax, "cannot serialize processing instruction");
  VALUE result = NOKOGIRI_STR_NEW2(xmlBufferContent(s->buffer));
  g_xpath_clear(s);
  return result;
}
#include "html5_result.h"
static VALUE g_gumbo_doc(VALUE mod, VALUE input, VALUE limits, VALUE options, VALUE buffer) {
  Check_Type(input, T_STRING);
  int max_depth = NUM2INT(rb_ary_entry(limits, 1)), max_attrs = NUM2INT(rb_ary_entry(limits, 0));
  VALUE tag = rb_ary_entry(options, 1);
  int ns = NUM2INT(rb_ary_entry(options, 2));
  if (max_depth < -1 || max_depth > 512 || max_attrs < 0 || max_attrs > 4096 || ns < 0 || ns > 2)
    rb_raise(rb_eArgError, "unsupported HTML5 parse limit");
  if (!NIL_P(buffer)) {
    rb_str_modify(buffer);
    if (!buffer->borrowed || buffer == input) rb_raise(rb_eArgError, "expected a separate output buffer");
  }
  int discarded = 0;
  gr_html_result info = {0};
  int errors = NUM2INT(rb_ary_entry(limits, 2));
  if (errors < 0 || errors > 32) errors = 32;
  info.quirks = NUM2INT(rb_ary_entry(options, 3));
  info.form = RTEST(rb_ary_entry(options, 4));
  VALUE encoding = rb_ary_entry(options, 5);
  info.encoding = NIL_P(encoding) ? NULL : StringValueCStr(encoding);
  if (info.quirks < 0 || info.quirks > 2) rb_raise(rb_eArgError, "invalid quirks mode");
  xmlDocPtr doc = gr_gumbo_doc(RSTRING_PTR(input), RSTRING_LEN(input), max_attrs, max_depth,
      RTEST(rb_ary_entry(options, 0)), NIL_P(tag) ? NULL : StringValueCStr(tag), ns, errors, &info);
  if (!doc) rb_raise(rb_eArgError, "%s", info.failure[0] ? info.failure : "HTML5 parse failed");
  if (!g_html5_attributes(xmlDocGetRootElement(doc), 1)) {
    xmlFreeDoc(doc);
    rb_raise(g_syntax, "cannot encode HTML5 attributes");
  }
  // Preserve Gumbo source positions that disappear during normalization.
  // Keep paths bounded and avoid any bridge allocation while owning the doc.
  char paths[8192];
  size_t used = 0;
  int lines[128], count = 0;
  if (NIL_P(tag)) {
    for (xmlNodePtr n = doc->children; n && count < 128;) {
      if (n->line > 1) {
        xmlChar *path = xmlGetNodePath(n);
        size_t len = path ? (size_t)xmlStrlen(path) + 1 : 0;
        if (len && len <= sizeof(paths) - used) {
          memcpy(paths + used, path, len);
          used += len;
          lines[count++] = n->line;
        }
        xmlFree(path);
      }
      if (n->children) n = n->children;
      else {
        while (n && !n->next && n->parent != (xmlNodePtr)doc) n = n->parent;
        n = n ? n->next : NULL;
      }
    }
  }
  g_snapshot_buffer = buffer;
  VALUE out = g_snapshot_limit(doc, &discarded, max_depth == -1 ? 64 << 20 : 2097152);
  g_snapshot_buffer = Qnil;
  rb_ary_push(out, INT2NUM(info.quirks));
  rb_ary_push(out, info.doctype[0] ? rb_utf8_str_new_cstr(info.doctype) : Qnil);
  VALUE issues = rb_ary_new();
  for (int i = 0; i < info.count; ++i) {
    const gr_html_issue *e = &info.issues[i];
    rb_ary_push(issues, rb_ary_new_from_args(4, INT2NUM(e->line), INT2NUM(e->column),
        rb_utf8_str_new_cstr(e->code), rb_utf8_str_new(info.messages + e->offset, e->length)));
  }
  rb_ary_push(out, issues);
  VALUE positions = rb_ary_new();
  const char *path = paths;
  for (int i = 0; i < count; ++i) {
    rb_ary_push(positions, rb_ary_new_from_args(2, rb_utf8_str_new_cstr(path), INT2NUM(lines[i])));
    path += strlen(path) + 1;
  }
  rb_ary_push(out, positions);
  return out;
}
extern int gr_gumbo_output(xmlBufferPtr, xmlNodePtr, int, int);
static VALUE g_gumbo_save(VALUE mod, VALUE input, VALUE flags, VALUE buffer) {
  Check_Type(input, T_STRING);
  int options = NUM2INT(flags);
  if (!NIL_P(buffer)) {
    rb_str_modify(buffer);
    if (!buffer->borrowed || buffer == input) rb_raise(rb_eArgError, "expected a separate output buffer");
  }
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  s->doc = g_reparse(RSTRING_PTR(input), (int)RSTRING_LEN(input), 0);
  if (!s->doc || s->doc->intSubset || s->doc->extSubset)
    rb_raise(g_syntax, "invalid HTML5 snapshot");
  if (!g_html5_attributes(xmlDocGetRootElement(s->doc), 0))
    rb_raise(g_syntax, "invalid HTML5 attribute snapshot");
  xmlNodePtr node = options & 4 ? (xmlNodePtr)s->doc : xmlDocGetRootElement(s->doc);
  if (options & 8) node = node ? node->children : NULL;
  if (!node) rb_raise(g_syntax, "missing HTML5 node");
  if (options & 16) {
    int prepend = gr_gumbo_output(NULL, node, 0, 0);
    g_xpath_clear(s);
    return prepend ? Qtrue : Qfalse;
  }
  s->buffer = xmlBufferCreate();
  if (!s->buffer) rb_raise(g_syntax, "cannot allocate HTML5 output");
  gr_gumbo_output(s->buffer, node, options & 1, options & 2);
  return g_output_string(s, buffer);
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
  VALUE native = rb_define_module_under(noko, "Native");
  rb_define_singleton_method(native, "canonicalize", g_canonicalize, 3);
  rb_define_singleton_method(native, "html5_document", g_gumbo_doc, 4);
  rb_define_singleton_method(native, "html5_output", g_gumbo_save, 3);
  rb_define_singleton_method(native, "pi_markup", g_pi_markup, 2);
  rb_define_singleton_method(native, "schema_import", g_schema_import, 3);
  rb_define_singleton_method(native, "schema_include", g_schema_include, 3);
  rb_define_singleton_method(native, "schema_check", g_schema_check, 3);
  rb_define_singleton_method(native, "new_dtd", g_new_dtd, 4);
  rb_define_singleton_method(native, "validate_subset", g_validate_subset, 2);
  rb_define_singleton_method(native, "subset", g_subset, 2);
  rb_define_singleton_method(native, "insert_text", g_insert_text, 4);
  rb_define_singleton_method(native, "html_charset", g_html_charset, 3);
  rb_define_singleton_method(native, "sax_feed", g_sax_feed, 2);
  rb_define_singleton_method(native, "sax_parse", g_sax_parse, 4);
  rb_define_singleton_method(native, "sax_close", g_sax_close, 1);
  rb_define_singleton_method(native, "sax_read", g_sax_read, 0);
  rb_define_singleton_method(native, "sax_text", g_sax_text, 2);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "attribute_xml",
                             g_attribute_xml, 4);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "element_xml",
                             g_element_xml, 3);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "encode_special_chars", g_node_encode, 1);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "compare_nodes", g_compare_nodes, 3);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "xpath",
                             g_xpath, 3);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "reader_rows",
                             g_reader_rows, 3);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "encoding_name",
                             g_encoding, 1);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "versions",
                             g_xml_versions, 0);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "watch_errors",
                             g_watch, 1);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "document_size",
                             g_document_size, 2);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "strip_namespaces",
                             g_strip_namespaces, 1);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "format_html",
                             g_format_html, 4);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "format_xml",
                             g_format_xml, 3);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "element_html",
                             g_element_html, 1);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "save_xml",
                             g_xml_save, 2);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "save_xml_options",
                             g_xml_save_options, 3);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "html_element",
                             g_html_element, 1);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "stylesheet", g_stylesheet, 4);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "element_xml_into", g_element_xml_into, 4);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "stage_input", g_stage_input, 1);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "xpath_next", g_xpath_next, 2);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"), "stage_xpath", g_stage_xpath, 1);
  gruby_define_callback_method(rb_define_module_under(noko, "Native"), "xpath_functions", g_xpath, 3);
  gruby_define_callback_method(rb_define_module_under(noko, "Native"), "stylesheet_functions", g_stylesheet, 4);
  g_syntax = rb_define_class_under(xml, "SyntaxError", rb_cObject);
  rb_define_singleton_method(rb_define_module_under(noko, "Native"),
                             "read_memory", g_read, 4);
}
