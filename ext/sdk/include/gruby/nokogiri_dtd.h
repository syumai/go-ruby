// Bind the unchanged xml_{attribute,element,entity}_decl.c getters. No
// libxml node address is serialized into the Ruby object graph.
typedef word (*gr_getter)(word);
static struct {
  gr_getter attribute_type, default_value, enumeration;
  gr_getter prefix, element_type, content;
  gr_getter get_content, original_content, entity_type, external_id, system_id;
} gr_decl;

void gr_xml_getter(const char *name, gr_getter fn) {
#define BIND(field) if (!strcmp(name, #field)) gr_decl.field = fn
  BIND(attribute_type);
  BIND(default_value);
  BIND(enumeration);
  BIND(prefix);
  BIND(element_type);
  BIND(content);
  BIND(get_content);
  BIND(original_content);
  BIND(entity_type);
  BIND(external_id);
  BIND(system_id);
#undef BIND
}

word gr_xml_bytes(const char *bytes, long length) {
  return (word)rb_utf8_str_new(bytes, length);
}

static VALUE g_dtd_text(const xmlChar *text) {
  return text ? NOKOGIRI_STR_NEW2(text) : Qnil;
}

// Flatten binary content trees to avoid nesting an SDK array per level.
word gr_xml_content(xmlElementContentPtr root) {
  VALUE rows = rb_ary_new();
  xmlElementContentPtr stack[256];
  int n = 0;
  stack[n++] = root;
  while (n) {
    xmlElementContentPtr p = stack[--n];
    if (!p) {
      rb_ary_push(rows, Qnil);
      continue;
    }
    rb_ary_push(rows, rb_ary_new_from_args(4, g_dtd_text(p->name),
        g_dtd_text(p->prefix), INT2NUM(p->type), INT2NUM(p->ocur)));
    if (n > 254)
      rb_raise(g_syntax, "DTD content model too deep");
    stack[n++] = p->c2;
    stack[n++] = p->c1;
  }
  return (word)rows;
}

static void g_notation(void *payload, void *rows, const xmlChar *key) {
  xmlNotationPtr p = payload;
  rb_ary_push((VALUE)rows, rb_ary_new_from_args(3, g_dtd_text(key),
      g_dtd_text(p->PublicID), g_dtd_text(p->SystemID)));
}

static VALUE g_dtd_snapshot(g_xpath_state *s, xmlDtdPtr d) {
  if (!d) {
    g_xpath_clear(s);
    return Qnil;
  }
  VALUE rows = rb_ary_new(), notes = rb_ary_new();
  if (d->notations)
    xmlHashScan(d->notations, g_notation, notes);
  s->buffer = xmlBufferCreate();
  if (!s->buffer)
    rb_raise(g_syntax, "cannot allocate DTD buffer");
  for (xmlNodePtr p = d->children; p; p = p->next) {
    xmlBufferEmpty(s->buffer);
    if (xmlNodeDump(s->buffer, s->doc, p, 0, 0) < 0)
      rb_raise(g_syntax, "cannot serialize declaration");
    VALUE fields;
#define GET(field) ((VALUE)gr_decl.field((word)p))
    switch (p->type) {
    case XML_ATTRIBUTE_DECL:
      fields = rb_ary_new_from_args(4, GET(attribute_type), GET(default_value),
          GET(enumeration), g_dtd_text(((xmlAttributePtr)p)->elem));
      break;
    case XML_ELEMENT_DECL:
      fields = rb_ary_new_from_args(3, GET(element_type), GET(prefix), GET(content));
      break;
    case XML_ENTITY_DECL:
      fields = rb_ary_new_from_args(5, GET(entity_type), GET(external_id),
          GET(system_id), GET(original_content), GET(get_content));
      break;
    default:
      continue;
    }
#undef GET
    rb_ary_push(rows, rb_ary_new_from_args(4, INT2NUM(p->type),
        g_dtd_text(p->name), g_dtd_text(xmlBufferContent(s->buffer)), fields));
  }
  xmlBufferEmpty(s->buffer);
  if (xmlNodeDump(s->buffer, s->doc, (xmlNodePtr)d, 0, 0) < 0)
    rb_raise(g_syntax, "cannot serialize DTD");
  // The DTD is absent from XPath /node(). Preserve the positions of
  // preceding processing instructions and comments when merging it back.
  int position = 0;
  for (xmlNodePtr prev = d->prev; prev; prev = prev->prev)
    if (prev->type == XML_PI_NODE || prev->type == XML_COMMENT_NODE) ++position;
  VALUE result = rb_ary_new_from_args(7, g_dtd_text(d->name),
      g_dtd_text(d->ExternalID), g_dtd_text(d->SystemID), rows, notes, INT2NUM(position),
      g_dtd_text(xmlBufferContent(s->buffer)));
  g_xpath_clear(s);
  return result;
}

static VALUE g_subset(VALUE owner, VALUE input, VALUE html) {
  Check_Type(input, T_STRING);
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  s->doc = g_parse_memory(RSTRING_PTR(input), (int)RSTRING_LEN(input), RTEST(html), 1);
  xmlDtdPtr d = s->doc ? s->doc->intSubset : NULL;
  return g_dtd_snapshot(s, d);
}

static const xmlChar *g_dtd_string(VALUE v) {
  return NIL_P(v) ? NULL : BAD_CAST StringValueCStr(v);
}

static VALUE g_new_dtd(VALUE owner, VALUE name, VALUE pub, VALUE sys, VALUE args) {
  const xmlChar *key = BAD_CAST StringValueCStr(name);
  if (xmlValidateName(key, 0))
    rb_raise(rb_eArgError, "invalid DTD name");
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  s->doc = xmlNewDoc(BAD_CAST "1.0");
  if (!s->doc)
    rb_raise(g_syntax, "cannot allocate document");
  xmlDtdPtr d = xmlCreateIntSubset(s->doc, key, g_dtd_string(pub), g_dtd_string(sys));
  if (!d)
    rb_raise(g_syntax, "cannot create DTD");
  if (RTEST(args)) {
    Check_Type(args, T_ARRAY);
    const xmlChar *entry = BAD_CAST StringValueCStr(rb_ary_entry(args, 0));
    int type = NUM2INT(rb_ary_entry(args, 1));
    if (xmlValidateName(entry, 0) || type < XML_INTERNAL_GENERAL_ENTITY ||
        type > XML_EXTERNAL_PARAMETER_ENTITY ||
        !xmlAddDocEntity(s->doc, entry, type, g_dtd_string(rb_ary_entry(args, 2)),
                         g_dtd_string(rb_ary_entry(args, 3)), g_dtd_string(rb_ary_entry(args, 4))))
      rb_raise(g_syntax, "cannot create entity");
  }
  return g_dtd_snapshot(s, d);
}

// Do not allocate SDK values or raise through a libxml validation callback.
typedef struct {
  char messages[32768];
  size_t used;
  int overflow;
} g_validation;

#if LIBXML_VERSION >= 21200
static void g_valid_message(void *data, const xmlError *error) {
#else
static void g_valid_message(void *data, xmlError *error) {
#endif
  g_validation *log = data;
  if (log->overflow || !error || !error->message)
    return;
  size_t len = strlen(error->message) + 1;
  if (len > sizeof(log->messages) - log->used) {
    log->overflow = 1;
    return;
  }
  memcpy(log->messages + log->used, error->message, len);
  log->used += len;
}

static VALUE g_validate_subset(VALUE owner, VALUE subset, VALUE input) {
  Check_Type(subset, T_STRING);
  if (!NIL_P(input)) {
    Check_Type(input, T_STRING);
  }
  g_xpath_state *s = g_xpath_data();
  g_xpath_clear(s);
  s->doc = g_reparse(RSTRING_PTR(subset), (int)RSTRING_LEN(subset), 0);
  if (!s->doc || !s->doc->intSubset)
    rb_raise(g_syntax, "invalid DTD");
  xmlDocPtr doc = s->doc;
  if (!NIL_P(input)) {
    doc = g_reparse(RSTRING_PTR(input), (int)RSTRING_LEN(input), 0);
    if (!doc || doc->intSubset) {
      xmlFreeDoc(doc);
      rb_raise(g_syntax, "expected XML root without DTD");
    }
  }
  xmlValidCtxtPtr ctx = xmlNewValidCtxt();
  if (!ctx) {
    if (doc != s->doc)
      xmlFreeDoc(doc);
    rb_raise(g_syntax, "cannot allocate validation context");
  }
  g_validation log = {0};
  xmlStructuredErrorFunc previous = xmlStructuredError;
  void *context = xmlStructuredErrorContext;
  xmlSetStructuredErrorFunc(&log, g_valid_message);
  // Validate only against the supplied in-memory subset. Never use
  // xmlValidateDocument, which may fetch an external DTD.
  int valid = xmlValidateDtd(ctx, doc, s->doc->intSubset);
  xmlSetStructuredErrorFunc(context, previous);
  xmlFreeValidCtxt(ctx);
  if (doc != s->doc)
    xmlFreeDoc(doc);
  g_xpath_clear(s);
  if (log.overflow || (!valid && !log.used))
    rb_raise(g_syntax, "DTD validation failed or exceeded SDK limits");
  VALUE errors = rb_ary_new();
  for (size_t pos = 0; pos < log.used; pos += strlen(log.messages + pos) + 1)
    rb_ary_push(errors, rb_utf8_str_new_cstr(log.messages + pos));
  return errors;
}
