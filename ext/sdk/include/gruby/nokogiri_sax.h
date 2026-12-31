// A per-VM event queue shared by the MRI-compiled callbacks and SDK adapter.
// No SDK allocations or exceptions while libxml owns a parser context.
#pragma once
#include <stdint.h>

typedef struct {
  uint32_t first, last, next;
  int32_t length; // -2 array, -1 nil, otherwise a UTF-8 slice at first
} gr_sax_item;

typedef struct {
  unsigned char source[1024 * 1024];
  size_t size;
  // Callbacks may report both the characters and their enclosing
  // reference, with separate event names and location metadata.
  char text[4 * 1024 * 1024];
  uint32_t used, count, cursor, inspected;
  int overflow, replace;
  gr_sax_item items[131072];
} gr_sax_queue;

#ifdef GR_NOKO_SAX
#undef snprintf
#undef vsnprintf
// The C API values in this translation unit are local queue indices. Use a
// thread-local queue only for the synchronous libxml call, never across pages.
extern _Thread_local gr_sax_queue *gr_sax_current;
static VALUE gr_sax_new(const char *text, int length) {
  gr_sax_queue *q = gr_sax_current;
  if (q->overflow || q->count + 1 >= sizeof(q->items) / sizeof(*q->items) ||
      (length > 0 && (size_t)length > sizeof(q->text) - q->used)) {
    q->overflow = 1;
    return Qnil;
  }
  uint32_t i = ++q->count;
  q->items[i].length = length;
  if (length >= 0) {
    q->items[i].first = q->used;
    if (length)
      memcpy(q->text + q->used, text, length);
    q->used += length;
  }
  return i;
}

static void gr_sax_append(VALUE array, VALUE value) {
  gr_sax_queue *q = gr_sax_current;
  if (!value)
    value = gr_sax_new(NULL, -1);
  if (q->overflow)
    return;
  gr_sax_item *list = &q->items[array];
  if (list->last)
    q->items[list->last].next = value;
  else
    list->first = value;
  list->last = value;
}

static VALUE gr_sax_array(int n, const VALUE *args) {
  VALUE array = gr_sax_new(NULL, -2);
  for (int i = 0; i < n; ++i)
    gr_sax_append(array, args[i]);
  return array;
}

static VALUE gr_sax_message(const char *fmt, va_list args) {
  char message[1024];
  vsnprintf(message, sizeof(message), fmt, args);
  return gr_sax_new(message, (int)strlen(message));
}

// Expand plain internal general entities in SAX attributes only when
// requested. No recursive decoding, parameter entities or resource loader.
// Source and destination occupy disjoint slices of the bounded event arena.
static void gr_sax_attribute_text(xmlParserCtxtPtr ctx, gr_sax_item *item) {
  gr_sax_queue *q = gr_sax_current;
  if (item->length <= 0 || !memchr(q->text + item->first, '&', item->length)) return;
  const char *p = q->text + item->first, *end = p + item->length;
  uint32_t start = q->used;
  while (p < end) {
    const char *part = p;
    size_t len = 1;
    if (*p++ == '&') {
      const char *semi = memchr(p, ';', end - p < 256 ? end - p : 256);
      if (semi && semi > p && semi - p < 256 && *p != '#') {
        xmlChar name[256];
        memcpy(name, p, semi - p);
        name[semi - p] = 0;
        xmlEntityPtr e = xmlSAX2GetEntity(ctx, name);
        if (e && e->etype == XML_INTERNAL_GENERAL_ENTITY && e->content) {
          if (e->length < 0 || (size_t)e->length > sizeof(q->text) - q->inspected) {
            q->overflow = 1;
            return;
          }
          q->inspected += e->length;
        }
        if (e && e->etype == XML_INTERNAL_GENERAL_ENTITY && e->content &&
            !xmlStrchr(e->content, '&') && !xmlStrchr(e->content, '<')) {
          part = (const char *)e->content;
          len = xmlStrlen(e->content);
          p = semi + 1;
        }
      }
    }
    if (len > sizeof(q->text) - q->used) {
      q->overflow = 1;
      return;
    }
    memcpy(q->text + q->used, part, len);
    q->used += len;
  }
  item->first = start;
  item->length = q->used - start;
}

static void gr_sax_event(xmlParserCtxtPtr ctx, const char *name, int n, const VALUE *args) {
  gr_sax_queue *q = gr_sax_current;
  if (q->replace && !q->overflow && n == 5 && !strcmp(name, "start_element_namespace")) {
    for (uint32_t a = q->items[args[1]].first; a && !q->overflow; a = q->items[a].next)
      gr_sax_attribute_text(ctx, &q->items[q->items[a].last]);
  }
  VALUE event = gr_sax_new(NULL, -2);
  gr_sax_append(event, gr_sax_new(name, (int)strlen(name)));
  char location[48];
  int len = snprintf(location, sizeof(location), "%d:%d",
                     ctx->input ? ctx->input->line : 0, ctx->input ? ctx->input->col : 0);
  gr_sax_append(event, gr_sax_new(location, len));
  gr_sax_append(event, gr_sax_array(n, args));
  gr_sax_append(1, event);
  if (q->overflow)
    xmlStopParser(ctx);
}

#undef rb_iv_get
#undef rb_funcall
#undef rb_ary_new
#undef rb_ary_new2
#undef rb_ary_new3
#undef rb_ary_push
#undef rb_const_get_at
#undef rb_class_new_instance
#undef NOKOGIRI_STR_NEW
#undef NOKOGIRI_STR_NEW2
#undef rb_vsprintf
#define rb_iv_get(self, name) (self)
#define rb_funcall(doc, id, n, ...) \
  gr_sax_event(ctxt, #id + 3, n, ((VALUE[]){0, __VA_ARGS__}) + 1)
#define rb_ary_new() gr_sax_new(NULL, -2)
#define rb_ary_new2(n) rb_ary_new()
#define rb_ary_new3(n, ...) gr_sax_array(n, (VALUE[]){__VA_ARGS__})
#define rb_ary_push gr_sax_append
#define rb_const_get_at(...) Qnil
#define rb_class_new_instance(n, args, klass) gr_sax_array(n, args)
#define NOKOGIRI_STR_NEW(s, n) gr_sax_new((const char *)(s), (int)(n))
#define NOKOGIRI_STR_NEW2(s) NOKOGIRI_STR_NEW(s, strlen((const char *)(s)))
#define rb_vsprintf gr_sax_message

#ifdef GR_NOKO_HTML_SAX
#undef rb_call_super
#define rb_call_super(...) Qnil
static VALUE noko_html4_sax_parser_initialize(VALUE);
void gr_html_sax_init(xmlSAXHandlerPtr handler) {
  noko_html4_sax_parser_initialize((VALUE)(uintptr_t)handler);
}
#else
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(obj, type, data, ptr) ((ptr) = (type *)(uintptr_t)(obj))
static VALUE noko_xml_sax_parser__initialize_native(VALUE);
_Thread_local gr_sax_queue *gr_sax_current;
static void noko_xml_sax_parser_reference_callback(void *, const xmlChar *);
void gr_sax_reference(void *ctx, const xmlChar *name) {
  noko_xml_sax_parser_reference_callback(ctx, name);
}
void gr_xml_sax_init(xmlSAXHandlerPtr handler) {
  noko_xml_sax_parser__initialize_native((VALUE)(uintptr_t)handler);
}
#endif
#endif
