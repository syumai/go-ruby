// Storage adapter for the upstream Puma 8.2.1 HTTP parser. The callbacks
// are fixed at allocation. Never export their addresses to the guest or
// invoke callbacks obtained from guest bytes.
#include "http11_parser.h"
#include <ruby/encoding.h>
#undef HAVE_PRCTL
#define RUBY_FUNC_EXPORTED
#define rb_eStandardError rb_define_class("StandardError", rb_cObject)
#define SIZET2NUM ULONG2NUM
#define rb_str_cat2(v, s) rb_str_cat(v, s, strlen(s))
#define rb_enc_interned_str(s, n, enc) rb_utf8_str_new(s, n)
#define rb_enc_interned_str_cstr(s, enc) rb_utf8_str_new_cstr(s)
// Global strings live in the SDK initialization arena. The guest marks
// request and body through declared slots instead of CRuby GC callbacks.
#define rb_global_variable(addr) ((void)(addr))
#define rb_gc_mark_movable(v) ((void)(v))
#define rb_gc_location(v) (v)
static const size_t g_puma_refs[] = {offsetof(puma_parser, request),
                                     offsetof(puma_parser, body), RUBY_REF_END};
static const rb_data_type_t g_puma_type = {
    .wrap_struct_name = "Puma::HttpParser",
    .function = {.dmark = RUBY_REFS_LIST_PTR(g_puma_refs)},
    .flags = RUBY_TYPED_DECL_MARKING};
static puma_parser g_puma_callbacks;

static inline VALUE g_puma_wrap(VALUE klass, puma_parser *parser) {
  VALUE v = g_make_data(klass, &g_puma_type, sizeof(*parser));
  const size_t off = offsetof(puma_parser, http_field);
  memcpy((char *)&g_puma_callbacks + off, (char *)parser + off,
         offsetof(puma_parser, buf) - off);
  // Do not serialize uninitialized fields or padding from ALLOC_N.
  puma_parser_init((puma_parser *)v->ptr);
  free(parser);
  return v;
}

static inline size_t g_puma_execute(puma_parser *parser, const char *buf,
                                    size_t len, size_t start) {
  if (start > len || start != parser->nread)
    rb_raise(rb_eArgError, "invalid parser offset");
  puma_parser local = g_puma_callbacks;
  memcpy(&local, parser, offsetof(puma_parser, http_field));
  memcpy(local.buf, parser->buf, sizeof(local.buf));
  size_t result = puma_parser_execute(&local, buf, len, start);
  memcpy(parser, &local, offsetof(puma_parser, http_field));
  memcpy(parser->buf, local.buf, sizeof(local.buf));
  return result;
}
#define puma_parser_execute g_puma_execute
#define TypedData_Wrap_Struct(klass, type, ptr) g_puma_wrap(klass, ptr)
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(v, type, t, var)                                  \
  ((var) = (type *)g_get_data(v, &g_puma_type, sizeof(type)))
