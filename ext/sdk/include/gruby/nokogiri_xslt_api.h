// This translation unit receives validated documents and a flat array of
// owned C strings. No MRI objects or guest handles enter libxslt.
#include "mri.h"
#include <nokogiri.h>
#include <libxslt/security.h>
#include <libxslt/transform.h>
#include <libxslt/xsltutils.h>

typedef struct {
  long count;
  const char **items;
  void *functions;
  const char *params[129];
} gr_xslt_args;
static _Thread_local char gr_xslt_error[1024];

#undef vsnprintf
static void gr_xslt_log(void *data, const char *fmt, ...) {
  size_t n = strlen(gr_xslt_error);
  va_list args;
  va_start(args, fmt);
  vsnprintf(gr_xslt_error + n, sizeof(gr_xslt_error) - n, fmt, args);
  va_end(args);
}

// Never install process-wide libxslt callbacks. Use a per-transform
// diagnostic buffer and restore libxml's per-thread handler before returning.
void gr_xml_install(xmlXPathContextPtr, void *);
static xmlDocPtr gr_xslt_apply(xsltStylesheetPtr sheet, xmlDocPtr doc, const char **params,
                               xsltTransformContextPtr ctx, void *functions) {
  gr_xml_install(ctx->xpathCtxt, functions);
  xsltSecurityPrefsPtr prefs = xsltNewSecurityPrefs();
  if (!prefs) return NULL;
  const xsltSecurityOption ops[] = {XSLT_SECPREF_READ_FILE, XSLT_SECPREF_WRITE_FILE,
    XSLT_SECPREF_CREATE_DIRECTORY, XSLT_SECPREF_READ_NETWORK, XSLT_SECPREF_WRITE_NETWORK};
  for (size_t i = 0; i < sizeof(ops) / sizeof(ops[0]); ++i) {
    if (xsltSetSecurityPrefs(prefs, ops[i], xsltSecurityForbid) != 0) {
      xsltFreeSecurityPrefs(prefs);
      return NULL;
    }
  }
  if (xsltSetCtxtSecurityPrefs(prefs, ctx) != 0) {
    xsltFreeSecurityPrefs(prefs);
    return NULL;
  }
  xsltSetTransformErrorFunc(ctx, NULL, gr_xslt_log);
  xmlGenericErrorFunc previous = xmlGenericError;
  void *context = xmlGenericErrorContext;
  // A foreign structured handler otherwise receives XPath diagnostics
  // instead of the generic per-thread logger installed for this transform.
  xmlStructuredErrorFunc structured = xmlStructuredError;
  void *structured_context = xmlStructuredErrorContext;
  xmlSetStructuredErrorFunc(NULL, NULL);
  xmlSetGenericErrorFunc(NULL, gr_xslt_log);
  xmlDocPtr out = xsltApplyStylesheetUser(sheet, doc, params, NULL, NULL, ctx);
  if (!out && ctx->xpathCtxt && ctx->xpathCtxt->lastError.message)
    gr_xslt_log(NULL, "%s", ctx->xpathCtxt->lastError.message);
  xmlSetGenericErrorFunc(context, previous);
  xmlSetStructuredErrorFunc(structured_context, structured);
  ctx->sec = NULL;
  xsltFreeSecurityPrefs(prefs);
  return out;
}

#undef Qnil
#define Qnil ((VALUE)0)
#undef NIL_P
#define NIL_P(o) ((o) == Qnil)
#undef rb_scan_args
#define rb_scan_args(n, argv, f, a, b) (*(a) = (argv)[0], *(b) = (argv)[1])
#undef rb_obj_is_kind_of
#define rb_obj_is_kind_of(o, k) 1
#undef TYPE
#define TYPE(o) T_ARRAY
#undef Check_Type
#define Check_Type(o, t) ((void)0)
#undef rb_funcall
#define rb_funcall(...) Qnil
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(o, t, d, p) ((p) = (t *)(o))
#define noko_xml_document_unwrap(o) ((xmlDocPtr)(o))
#define noko_xml_document_wrap(c, doc) ((VALUE)(doc))
#define noko_xml_document_has_wrapped_blank_nodes_p(doc) 0
#undef RARRAY_LEN
#define RARRAY_LEN(o) (((gr_xslt_args *)(o))->count)
#undef rb_ary_entry
#define rb_ary_entry(o, i) ((VALUE)((gr_xslt_args *)(o))->items[i])
#undef StringValueCStr
#define StringValueCStr(o) ((char *)(o))
#undef ruby_xcalloc
#undef ruby_xfree
#undef ruby_strdup
// The dispatcher already copied the strings and validated the size.
#define ruby_xcalloc(n,size) (((gr_xslt_args *)rb_param)->params)
#define ruby_xfree(p) ((void)0)
#define ruby_strdup(p) (p)
#undef rb_protect
#define rb_protect(fn, arg, state) fn(arg)
#undef rb_jump_tag
#define rb_jump_tag(...) return Qnil
#undef rb_raise
#define rb_raise(...) return Qnil
#undef rb_exc_raise
#define rb_exc_raise(...) return Qnil
#undef rb_exc_new3
#define rb_exc_new3(...) Qnil
#undef rb_str_new
#define rb_str_new(...) ((VALUE)gr_xslt_error)
#undef RSTRING_LEN
#define RSTRING_LEN(o) strlen((const char *)(o))
#define xsltSetGenericErrorFunc(...) ((void)0)
#define xmlSetGenericErrorFunc(...) ((void)0)
#define xsltApplyStylesheetUser(s,d,p,o,f,c) gr_xslt_apply(s,d,p,c,((gr_xslt_args *)rb_param)->functions)
#define xsltNeedElemSpaceHandling(c) 0
#undef NOKOGIRI_STR_NEW
VALUE gr_xslt_bytes(const char *, long);
#define NOKOGIRI_STR_NEW(p,n) gr_xslt_bytes((const char *)(p),n)

// The parser copies its input. Return ownership of the resulting
// stylesheet directly to the SDK instead of allocating an MRI wrapper.
static _Thread_local nokogiriXsltStylesheetTuple gr_parsed;
#undef TypedData_Make_Struct
#define TypedData_Make_Struct(k,t,d,p) ((p) = &gr_parsed, (VALUE)ss)
#undef rb_ary_new
#define rb_ary_new() Qnil
static VALUE parse_stylesheet_doc(VALUE, VALUE);
xsltStylesheetPtr gr_xslt_parse(xmlDocPtr source) {
  xsltStylesheetPtr sheet = (xsltStylesheetPtr)parse_stylesheet_doc(Qnil, (VALUE)source);
  if (sheet) sheet->_private = NULL;
  gr_parsed.ss = NULL;
  return sheet;
}

static VALUE rb_xslt_stylesheet_transform(int, VALUE *, VALUE);
static VALUE rb_xslt_stylesheet_serialize(VALUE, VALUE);
xmlDocPtr gr_xslt_transform(xsltStylesheetPtr sheet, xmlDocPtr doc, long n,
                            const char **params, void *functions, const char **error) {
  gr_xslt_args args = {n, params, functions};
  VALUE argv[] = {(VALUE)doc, (VALUE)&args};
  nokogiriXsltStylesheetTuple view = {0};
  view.ss = sheet;
  gr_xslt_error[0] = 0;
  xmlDocPtr result = (xmlDocPtr)rb_xslt_stylesheet_transform(2, argv, (VALUE)&view);
  *error = gr_xslt_error;
  return result;
}
VALUE gr_xslt_serialize(xsltStylesheetPtr sheet, xmlDocPtr doc) {
  nokogiriXsltStylesheetTuple view = {0};
  view.ss = sheet;
  return rb_xslt_stylesheet_serialize((VALUE)&view, (VALUE)doc);
}
