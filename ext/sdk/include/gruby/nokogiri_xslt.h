extern xsltStylesheetPtr gr_xslt_parse(xmlDocPtr);
extern xmlDocPtr gr_xslt_transform(xsltStylesheetPtr, xmlDocPtr, long, const char **, void *, const char **);
extern word gr_xslt_serialize(xsltStylesheetPtr, xmlDocPtr);

// If an SDK allocation raises, retain the output for cleanup at the next
// call or VM close. On normal return the upstream serializer frees it.
word gr_xslt_bytes(const char *p, long n) {
  g_xpath_state *s = g_xpath_data();
  s->text = (xmlChar *)p;
  if (n < 0 || (!p && n)) rb_raise(rb_eRuntimeError, "XSLT serialization failed");
  VALUE bytes = rb_str_new(p, n);
  s->text = NULL;
  return (word)bytes;
}

// Includes and imports can run at compile time, before transform security
// preferences exist. Inspect namespace URIs rather than the chosen prefix.
static int g_local_stylesheet(xmlNodePtr node) {
  for (; node; node = node->next) {
    if (node->type != XML_ELEMENT_NODE) continue;
    if (node->ns && xmlStrEqual(node->ns->href, BAD_CAST "http://www.w3.org/1999/XSL/Transform") &&
        (xmlStrEqual(node->name, BAD_CAST "include") || xmlStrEqual(node->name, BAD_CAST "import")))
      return 0;
    if (!g_local_stylesheet(node->children)) return 0;
  }
  return 1;
}

static VALUE g_stylesheet(VALUE mod, VALUE source, VALUE input, VALUE args, VALUE mode) {
  Check_Type(source, T_STRING);
  Check_Type(args, T_ARRAY);
  g_xml_functions functions = {0};
  if (TYPE(mode) == T_ARRAY) {
    functions.receiver = rb_ary_entry(mode, 1);
    mode = rb_ary_entry(mode, 0);
  }
  int op = NUM2INT(mode);
  long count = RARRAY_LEN(args);
  if (count > 128 || count % 2 || op < 0 || op > 3)
    rb_raise(rb_eRuntimeError, "invalid stylesheet arguments");
  const char *params[128];
  for (long i = 0; i < count; i++) {
    VALUE value = rb_ary_entry(args, i);
    Check_Type(value, T_STRING);
    VALUE copy = rb_str_new(RSTRING_PTR(value), RSTRING_LEN(value));
    params[i] = StringValueCStr(copy);
  }
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  s->doc = xmlReadMemory(RSTRING_PTR(source), (int)RSTRING_LEN(source), NULL, "UTF-8",
                         XML_PARSE_NONET | XML_PARSE_NOCDATA | XML_PARSE_NOERROR | XML_PARSE_NOWARNING);
  if (!s->doc || s->doc->intSubset || s->doc->extSubset ||
      !g_local_stylesheet(s->doc->children))
    rb_raise(rb_eRuntimeError, "invalid stylesheet or external dependency");
  s->sheet = gr_xslt_parse(s->doc);
  xmlFreeDoc(s->doc);
  s->doc = NULL;
  if (!s->sheet) rb_raise(rb_eRuntimeError, "could not parse stylesheet");
  if (NIL_P(input)) {
    g_xpath_clear(s);
    return Qnil;
  }
  Check_Type(input, T_STRING);
  s->doc = g_reparse(RSTRING_PTR(input), (int)RSTRING_LEN(input), op & 1);
  if (!s->doc || s->doc->extSubset)
    rb_raise(rb_eRuntimeError, "invalid XSLT input");
  if (!(op & 1) && s->doc->intSubset) {
    size_t remaining = g_entity_limit(RSTRING_LEN(input));
    if (!g_inline_entities(xmlDocGetRootElement(s->doc), &remaining, 0, 0))
      rb_raise(rb_eRuntimeError, "invalid XSLT entities");
  }
  xmlDocPtr result = s->doc;
  VALUE changed = Qnil;
  if (op < 2) {
    const char *error = NULL;
    result = s->transformed = gr_xslt_transform(s->sheet, s->doc, count, params, &functions, &error);
    if (functions.failed) {
      g_xpath_clear(s);
      g_fail();
    }
    if (!result) rb_raise(rb_eRuntimeError, "%s", error && *error ? error : "could not perform xslt transform on document");
    if (s->sheet->stripSpaces && !(op & 1)) {
      xmlDocPtr doc = s->doc;
      s->doc = NULL;
      int discarded = 0;
      changed = g_snapshot(doc, &discarded);
    }
  }
  VALUE bytes = (VALUE)gr_xslt_serialize(s->sheet, result);
  VALUE encoding = rb_utf8_str_new_cstr(s->sheet->encoding ? (const char *)s->sheet->encoding : "UTF-8");
  VALUE html = result->type == XML_HTML_DOCUMENT_NODE ? Qtrue : Qfalse;
  VALUE markup = Qnil;
  if (op < 2 && xmlDocGetRootElement(result)) {
    s->transformed = NULL;
    int discarded = 0;
    markup = g_snapshot(result, &discarded);
  } else if (op < 2) {
    // Result trees may consist entirely of text, including text nodes
    // marked disable-output-escaping. Keep content and markup distinct.
    s->buffer = xmlBufferCreate();
    if (!s->buffer) rb_raise(rb_eRuntimeError, "XSLT buffer allocation failed");
    for (xmlNodePtr node = result->children; node; node = node->next)
      if (xmlNodeDump(s->buffer, result, node, 0, 0) < 0)
        rb_raise(rb_eRuntimeError, "XSLT text serialization failed");
    s->text = xmlNodeGetContent((xmlNodePtr)result);
    markup = rb_ary_new_from_args(3, rb_utf8_str_new_cstr((const char *)xmlBufferContent(s->buffer)),
        rb_utf8_str_new_cstr(s->text ? (const char *)s->text : ""), Qtrue);
  }
  g_xpath_clear(s);
  return rb_ary_new_from_args(5, bytes, encoding, html, markup, changed);
}
