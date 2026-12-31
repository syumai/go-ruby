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

// Probe the prolog with a separate push parser. It has no resource loader,
// document callbacks or entity resolver. Only libxml-recognized, parsed
// declarations are offered to the guest, even across partial writes.
typedef struct {
  int count, full;
  char paths[32][1024];
} g_sax_paths;

static void g_sax_discover(void *data, const xmlChar *name, int type,
                           const xmlChar *public_id, const xmlChar *system_id, xmlChar *value) {
  g_sax_paths *p = ((xmlParserCtxtPtr)data)->_private;
  if (!system_id || (type != XML_EXTERNAL_GENERAL_PARSED_ENTITY &&
                     type != XML_EXTERNAL_PARAMETER_ENTITY)) return;
  if (xmlStrlen(system_id) >= sizeof(p->paths[0])) return;
  for (int i = 0; i < p->count; ++i)
    if (!strcmp(p->paths[i], (const char *)system_id)) return;
  if (p->count == 32) { p->full = 1; return; }
  strcpy(p->paths[p->count++], (const char *)system_id);
}

static void g_sax_root(void *ctx, const xmlChar *name, const xmlChar **attrs) {
  xmlStopParser(ctx);
}

static VALUE g_sax_scan(g_sax_stream *stream, gr_sax_queue *q, xmlCharEncoding enc, int last) {
  if (!stream->bytes && !stream->probe) {
    xmlSAXHandler handler = {0};
    handler.entityDecl = g_sax_discover;
    handler.startElement = g_sax_root;
    stream->probe = xmlCreatePushParserCtxt(&handler, NULL, NULL, 0, NULL);
    if (!stream->probe) {
      g_sax_release(stream);
      rb_raise(g_syntax, "cannot allocate SAX prolog reader");
    }
    stream->probe->userData = stream->probe;
    xmlCtxtUseOptions(stream->probe, XML_PARSE_NONET | XML_PARSE_NOERROR | XML_PARSE_NOWARNING);
    if (enc != XML_CHAR_ENCODING_NONE) xmlSwitchEncoding(stream->probe, enc);
  }
  if (!stream->probe) return Qnil;
  g_sax_paths paths = {0};
  stream->probe->_private = &paths;
  int status = xmlParseChunk(stream->probe, (const char *)q->source, (int)q->size, last);
  stream->probe->_private = NULL;
  if (status || last) g_sax_end_probe(stream);
  if (paths.full) {
    g_sax_release(stream);
    rb_raise(g_syntax, "too many SAX resources");
  }
  if (!paths.count) return Qnil;
  VALUE files = rb_ary_new();
  for (int i = 0; i < paths.count; ++i)
    rb_ary_push(files, rb_utf8_str_new_cstr(paths.paths[i]));
  stream->waiting = 1;
  return rb_ary_new_from_args(3, UINT2NUM(stream->id), Qnil, files);
}

typedef struct {
  int count;
  size_t *used;
  g_sax_stream *stream;
  unsigned char counted[32];
  struct { const char *path, *data; size_t path_len, length; } files[32];
} g_sax_files;

// libxml's push parser splits a single CDATA section across callbacks.
// Apply the pull parser's per-section limit before forwarding each slice.
#include <libxml/parserInternals.h>
static void g_sax_cdata(void *opaque, const xmlChar *data, int length) {
  xmlParserCtxtPtr ctx = opaque;
  g_sax_files *files = ctx->_private;
  g_sax_stream *stream = files->stream;
  if (length < 0 || (size_t)length > XML_MAX_TEXT_LENGTH - stream->cdata_bytes) {
    ctx->sax->error(opaque, "%s", "CData section too big found\n");
    xmlStopParser(ctx);
    return;
  }
  stream->cdata_bytes += length;
  if (ctx->input->cur != data || (ctx->input->end - data >= length + 3 &&
                                !memcmp(data + length, "]]>", 3)))
    stream->cdata_bytes = 0;
  stream->cdata(opaque, data, length);
}

static void g_sax_decl(void *ctx, const xmlChar *name, int type,
                       const xmlChar *public_id, const xmlChar *system_id, xmlChar *value) {
  g_sax_files *files = ((xmlParserCtxtPtr)ctx)->_private;
  if (files && system_id && (type == XML_EXTERNAL_GENERAL_PARSED_ENTITY ||
                             type == XML_EXTERNAL_PARAMETER_ENTITY)) {
    for (int i = 0; i < files->count; ++i) {
      if (files->files[i].path_len != (size_t)xmlStrlen(system_id) ||
          memcmp(files->files[i].path, system_id, files->files[i].path_len)) continue;
      int parameter = type == XML_EXTERNAL_PARAMETER_ENTITY;
      size_t n = files->files[i].length;
      // Count every declaration, including aliases of the same file.
      xmlChar *bytes = n <= 4194304 - *files->used ?
          xmlStrndup(BAD_CAST files->files[i].data, (int)n) : NULL;
      if (!bytes) {
        gr_sax_current->overflow = 1;
        xmlStopParser(ctx);
        return;
      }
      *files->used += n;
      // Only a single level of declarations is accepted from a guest file.
      if (parameter && (xmlStrchr(bytes, '%') || xmlStrstr(bytes, BAD_CAST "SYSTEM") ||
                        xmlStrstr(bytes, BAD_CAST "PUBLIC"))) {
        xmlFree(bytes);
        return;
      }
      // The guest already read these bytes. Include each supplied file
      // once in libxml's input accounting, never once per reference.
      if (!files->counted[i]) {
        ((xmlParserCtxtPtr)ctx)->sizeentities += n;
        files->counted[i] = 1;
      }
      // xmlSAX2EntityDecl copies the replacement text into the document.
      xmlSAX2EntityDecl(ctx, name, parameter ? XML_INTERNAL_PARAMETER_ENTITY :
                        XML_INTERNAL_GENERAL_ENTITY, NULL, NULL, bytes);
      xmlFree(bytes);
      return;
    }
  }
  xmlSAX2EntityDecl(ctx, name, type, public_id, system_id, value);
}

static xmlEntityPtr g_sax_parameter(void *ctx, const xmlChar *name) {
  if (!gr_sax_current->replace) return NULL;
  xmlEntityPtr e = xmlGetParameterEntity(((xmlParserCtxtPtr)ctx)->myDoc, name);
  return e && e->etype == XML_INTERNAL_PARAMETER_ENTITY ? e : NULL;
}

void gr_sax_reference(void *, const xmlChar *);
static void g_sax_reference(void *ctx, const xmlChar *name) {
  // In substitution mode only the character callbacks are delivered.
  if (!gr_sax_current->replace) gr_sax_reference(ctx, name);
}

static xmlParserCtxtPtr g_sax_create(int is_html, xmlCharEncoding enc) {
  xmlSAXHandler sax = {0};
  gr_xml_sax_init(&sax);
  if (is_html)
    gr_html_sax_init(&sax);
  // No external loader or XML_PARSE_NOENT. Only guest bytes enter the DTD.
  sax.externalSubset = NULL;
  sax.resolveEntity = NULL;
  if (!is_html) {
    sax.entityDecl = g_sax_decl;
    sax.reference = g_sax_reference;
    sax.getParameterEntity = g_sax_parameter;
  } else sax.getParameterEntity = NULL;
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
  if (id || !last || q->replace) {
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
    if (!is_html && stream->ctx->sax->cdataBlock) {
      stream->cdata = stream->ctx->sax->cdataBlock;
      stream->ctx->sax->cdataBlock = g_sax_cdata;
    }
    stream->html = is_html;
    if (!last || q->replace)
      stream->id = ++s->next_stream;
  }
  // Bound cumulative streaming input separately from the per-page arena.
  if (q->size > (16U << 20) - stream->bytes) {
    g_sax_release(stream);
    rb_raise(g_syntax, "SAX stream exceeds 16 MiB");
  }
  g_sax_files files = {.stream = stream};
  int resume = RARRAY_LEN(state) == 4;
  if (resume != stream->waiting || (resume && !q->replace)) {
    g_sax_release(stream);
    rb_raise(g_syntax, "unexpected SAX resource response");
  }
  if (q->replace && !resume) {
    VALUE request = g_sax_scan(stream, q, enc, last);
    if (!NIL_P(request)) return request;
  } else if (resume) {
    VALUE pairs = rb_ary_entry(state, 3);
    Check_Type(pairs, T_ARRAY);
    if (RARRAY_LEN(pairs) > 32) rb_raise(g_syntax, "too many SAX resources");
    size_t remaining = 4194304 - stream->resources;
    files.used = &stream->resources;
    for (long i = 0; i < RARRAY_LEN(pairs); ++i) {
      VALUE pair = rb_ary_entry(pairs, i);
      Check_Type(pair, T_ARRAY);
      VALUE path = rb_ary_entry(pair, 0), data = rb_ary_entry(pair, 1);
      files.files[i].path = StringValueCStr(path);
      files.files[i].data = StringValueCStr(data);
      files.files[i].path_len = path->len;
      files.files[i].length = data->len;
      if (data->len > 1048576 || data->len > remaining)
        rb_raise(g_syntax, "SAX resource limit exceeded");
      remaining -= data->len;
      files.count++;
    }
    stream->waiting = 0;
  }
  if (!stream->bytes && !is_html && enc != XML_CHAR_ENCODING_NONE)
    xmlSwitchEncoding(stream->ctx, enc);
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
    ctx->_private = &files;
    status = xmlParseChunk(ctx, (const char *)q->source, (int)q->size, last);
    ctx->_private = NULL;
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
