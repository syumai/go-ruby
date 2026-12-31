#include "nokogiri_schema_wire.h"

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
      !g_schema_local(other->children, 0)) return 0;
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

// An xs:import location is a hint. Resolve it in the guest and pass the
// compiler only a local snapshot key, or omit the hint if unavailable.
static VALUE g_schema_import(VALUE self, VALUE source, VALUE path, VALUE key) {
  Check_Type(source, T_STRING);
  const xmlChar *href = BAD_CAST StringValueCStr(path);
  const xmlChar *alias = NIL_P(key) ? NULL : BAD_CAST StringValueCStr(key);
  xmlDocPtr doc = g_schema_doc(source);
  xmlNodePtr root = doc ? xmlDocGetRootElement(doc) : NULL;
  int changed = 0;
  if (g_xsd_element(root, "schema")) {
    for (xmlNodePtr node = root->children; node; node = node->next) {
      if (!g_xsd_element(node, "import")) continue;
      xmlChar *url = xmlGetNoNsProp(node, BAD_CAST "schemaLocation");
      int match = xmlStrEqual(url, href);
      xmlFree(url);
      if (!match) continue;
      if (alias)
        changed = xmlSetProp(node, BAD_CAST "schemaLocation", alias) != NULL;
      else
        changed = xmlUnsetProp(node, BAD_CAST "schemaLocation") == 0;
      break;
    }
  }
  xmlBufferPtr out = xmlBufferCreate();
  int ok = changed && out && xmlNodeDump(out, doc, root, 0, 0) >= 0;
  xmlFreeDoc(doc);
  if (!ok || xmlBufferLength(out) > 65535) {
    if (out) xmlBufferFree(out);
    rb_raise(g_syntax, "invalid schema import");
  }
  g_xpath_state *state = g_xpath_data();
  g_xpath_clear(state);
  state->buffer = out;
  VALUE result = rb_utf8_str_new((const char *)xmlBufferContent(out), xmlBufferLength(out));
  g_xpath_clear(state);
  return result;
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

static void g_schema_bytes(gr_schema_part *part, VALUE data) {
  Check_Type(data, T_STRING);
  part->data = RSTRING_PTR(data);
  part->size = RSTRING_LEN(data);
}

static VALUE g_schema_check(VALUE self, VALUE kind, VALUE source, VALUE instance) {
  gr_schema_part parts[17] = {0}, target = {0};
  int count = 1;
  if (RB_TYPE_P(source, T_ARRAY)) {
    long n = RARRAY_LEN(source);
    if (RTEST(kind) || n < 3 || n > 33 || !(n & 1))
      rb_raise(g_syntax, "invalid schema imports");
    for (int i = 1; i < n; i += 2) {
      VALUE key = rb_ary_entry(source, i);
      Check_Type(key, T_STRING);
      size_t size = RSTRING_LEN(key);
      if (!size || size >= sizeof(parts[count].name))
        rb_raise(g_syntax, "invalid schema import name");
      memcpy(parts[count].name, RSTRING_PTR(key), size);
      const char *name = parts[count].name;
      if (name[0] == '.' || strspn(name, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_.-") != size)
        rb_raise(g_syntax, "invalid schema import name");
      g_schema_bytes(&parts[count++], rb_ary_entry(source, i + 1));
    }
    source = rb_ary_entry(source, 0);
  }
  g_schema_bytes(parts, source);
  if (!NIL_P(instance)) g_schema_bytes(&target, instance);
  static _Thread_local g_schema_issue issues[32];
  issues[0].message[0] = 0;
  int n = gr_schema_run(RTEST(kind) ? 1 : 0, parts, count, NIL_P(instance) ? NULL : &target, issues);
  if (n < 0)
    rb_raise(g_syntax, "%s", issues[0].message[0] ? issues[0].message : "invalid or external schema");
  VALUE out = rb_ary_new();
  for (int i = 0; i < n; i++) {
    g_schema_issue *issue = &issues[i];
    rb_ary_push(out, rb_ary_new_from_args(7, rb_utf8_str_new_cstr(issue->message),
      *issue->path ? rb_utf8_str_new_cstr(issue->path) : Qnil, INT2NUM(issue->domain),
      INT2NUM(issue->code), INT2NUM(issue->level), INT2NUM(issue->line), INT2NUM(issue->column)));
  }
  return out;
}
