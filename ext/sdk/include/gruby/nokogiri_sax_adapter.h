#include <libxml/parserInternals.h>

void gr_xml_sax_init(xmlSAXHandlerPtr);
void gr_html_sax_init(xmlSAXHandlerPtr);
extern _Thread_local gr_sax_queue *gr_sax_current;

static VALUE g_sax_feed(VALUE self, VALUE input, VALUE reset) {
  Check_Type(input, T_STRING);
  g_xml_session *s = g_xml_data();
  if (RTEST(reset)) {
    free(s->sax);
    s->sax = calloc(1, sizeof(*s->sax));
  }
  gr_sax_queue *q = s->sax;
  if (!q || q->count || (size_t)RSTRING_LEN(input) > sizeof(q->source) - q->size)
    rb_raise(g_syntax, "invalid or oversized SAX input");
  memcpy(q->source + q->size, RSTRING_PTR(input), RSTRING_LEN(input));
  q->size += RSTRING_LEN(input);
  return Qnil;
}

static xmlEntityPtr g_sax_entity(void *ctx, const xmlChar *name) {
  xmlEntityPtr e = xmlSAX2GetEntity(ctx, name);
  if (e && (e->etype == XML_INTERNAL_GENERAL_ENTITY ||
            e->etype == XML_INTERNAL_PREDEFINED_ENTITY))
    return e;
  return NULL;
}

static xmlParserCtxtPtr g_sax_create(int is_html, xmlCharEncoding enc) {
  xmlSAXHandler sax = {0};
  gr_xml_sax_init(&sax);
  if (is_html)
    gr_html_sax_init(&sax);
  // No external resources, DTD loading, parameter entity resolution or
  // XML_PARSE_NOENT. Native library paths are outside the guest filesystem.
  sax.externalSubset = NULL;
  sax.resolveEntity = NULL;
  sax.getParameterEntity = NULL;
  sax.getEntity = g_sax_entity;
  xmlParserCtxtPtr ctx = is_html
      ? htmlCreatePushParserCtxt(&sax, NULL, NULL, 0, NULL, enc)
      : xmlCreatePushParserCtxt(&sax, NULL, NULL, 0, NULL);
  if (ctx)
    ctx->userData = ctx;
  return ctx;
}

static VALUE g_sax_close(VALUE self, VALUE token) {
  unsigned id = NUM2INT(token);
  g_xml_session *s = g_xml_data();
  for (size_t i = 0; id && i < sizeof(s->streams) / sizeof(*s->streams); ++i) {
    if (s->streams[i].id == id) {
      g_sax_release(&s->streams[i]);
      break;
    }
  }
  return Qnil;
}

static VALUE g_sax_parse(VALUE self, VALUE html, VALUE encoding, VALUE recover, VALUE state) {
  g_xml_session *s = g_xml_data();
  gr_sax_queue *q = s->sax;
  if (!q || q->count)
    rb_raise(g_syntax, "missing SAX input");
  Check_Type(state, T_ARRAY);
  unsigned id = NUM2INT(rb_ary_entry(state, 0));
  int last = RTEST(rb_ary_entry(state, 1));
  int is_html = RTEST(html);
  q->replace = !is_html && RTEST(rb_ary_entry(state, 2));
  xmlCharEncoding enc = XML_CHAR_ENCODING_NONE;
  if (!NIL_P(encoding)) {
    const char *name = StringValueCStr(encoding);
    enc = !strcmp(name, "US-ASCII") ? XML_CHAR_ENCODING_ASCII : xmlParseCharEncoding(name);
    if (enc == XML_CHAR_ENCODING_ERROR)
      rb_raise(rb_eArgError, "unsupported SAX encoding");
  }
  g_sax_stream single = {0}, *stream = &single;
  if (id || !last) {
    stream = NULL;
    for (size_t i = 0; i < sizeof(s->streams) / sizeof(*s->streams); ++i) {
      if (s->streams[i].id == id) {
        stream = &s->streams[i];
        break;
      }
    }
    if (!stream || (id && stream->html != is_html) || (!id && s->next_stream >= 0x3fffffff))
      rb_raise(g_syntax, "invalid or unavailable SAX stream");
  }
  if (!id) {
    stream->ctx = g_sax_create(is_html, enc);
    if (!stream->ctx)
      rb_raise(g_syntax, "cannot allocate SAX parser");
    stream->html = is_html;
    if (!last)
      stream->id = ++s->next_stream;
  }
  if (q->size > sizeof(q->source) - stream->bytes) {
    g_sax_release(stream);
    rb_raise(g_syntax, "SAX input exceeds 1 MiB");
  }
  stream->bytes += q->size;
  xmlParserCtxtPtr ctx = stream->ctx;
  q->items[1].length = -2;
  q->count = 1;
  gr_sax_current = q;
  xmlStructuredErrorFunc previous = xmlStructuredError;
  void *context = xmlStructuredErrorContext;
  xmlSetStructuredErrorFunc(NULL, NULL);
  int status;
  if (is_html) {
    htmlCtxtUseOptions(ctx, HTML_PARSE_NONET |
        (enc != XML_CHAR_ENCODING_NONE ? HTML_PARSE_IGNORE_ENC : 0) |
        (RTEST(recover) ? HTML_PARSE_RECOVER : 0));
    status = htmlParseChunk(ctx, (const char *)q->source, (int)q->size, last);
  } else {
    xmlCtxtUseOptions(ctx, XML_PARSE_NONET | (RTEST(recover) ? XML_PARSE_RECOVER : 0));
    if (!id && enc != XML_CHAR_ENCODING_NONE)
      xmlSwitchEncoding(ctx, enc);
    status = xmlParseChunk(ctx, (const char *)q->source, (int)q->size, last);
  }
  char error[1024] = {0};
  if (status && !is_html && !RTEST(recover)) {
    const xmlError *detail = xmlCtxtGetLastError(ctx);
    snprintf(error, sizeof(error), "%s", detail && detail->message ? detail->message : "XML parse error");
  }
  if (last || error[0] || q->overflow)
    g_sax_release(stream);
  xmlSetStructuredErrorFunc(context, previous);
  gr_sax_current = NULL;
  if (q->overflow)
    rb_raise(g_syntax, "SAX event buffer exhausted");
  q->cursor = q->items[1].first;
  VALUE result = rb_ary_new();
  rb_ary_push(result, INT2NUM(stream->id));
  rb_ary_push(result, error[0] ? rb_utf8_str_new_cstr(error) : Qnil);
  return result;
}

// Only internally constructed lists are traversed here. The guest never
// supplies indices or pointers into the native event queue.
static VALUE g_sax_decode(gr_sax_queue *q, uint32_t i) {
  gr_sax_item *item = &q->items[i];
  // All ordinary event values are strings, arrays or nil. An integer
  // identifies a large string in this page, never a native address.
  if (item->length >= 16384) return UINT2NUM(i);
  if (item->length >= 0)
    return rb_utf8_str_new(q->text + item->first, item->length);
  if (item->length == -1)
    return Qnil;
  VALUE array = rb_ary_new();
  for (uint32_t j = item->first; j; j = q->items[j].next)
    rb_ary_push(array, g_sax_decode(q, j));
  return array;
}

static VALUE g_sax_text(VALUE self, VALUE index, VALUE offset) {
  gr_sax_queue *q = g_xml_data()->sax;
  int i = NUM2INT(index), start = NUM2INT(offset);
  if (!q || i <= 0 || (unsigned)i > q->count || start < 0 ||
      q->items[i].length < 16384 || start > q->items[i].length)
    rb_raise(g_syntax, "invalid SAX text slice");
  gr_sax_item *item = &q->items[i];
  int length = item->length - start;
  if (!length) return Qnil;
  return rb_str_new(q->text + item->first + start, length < 32768 ? length : 32768);
}

static VALUE g_sax_read(VALUE self) {
  g_xml_session *s = g_xml_data();
  gr_sax_queue *q = s->sax;
  if (!q || !q->cursor) {
    free(q);
    s->sax = NULL;
    return Qnil;
  }
  VALUE page = rb_ary_new();
  while (q->cursor && gruby_sdk_state.used < 512 && gruby_sdk_state.count < 512 &&
         gruby_sdk_state.offset < 16000) {
    rb_ary_push(page, g_sax_decode(q, q->cursor));
    q->cursor = q->items[q->cursor].next;
  }
  return page;
}
