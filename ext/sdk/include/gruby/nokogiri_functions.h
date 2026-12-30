// Call only methods registered by this guest for this evaluation. XPath
// values remain owned by the XPath stack until the callback has returned.
#define G_NOKO_URI "http://www.nokogiri.org/default_ns/ruby/extensions_functions"
typedef struct {
  VALUE receiver;
  xmlXPathFuncLookupFunc lookup;
  void *data;
  int failed;
} g_xml_functions;

static xmlXPathObjectPtr g_xml_function_dispatch(g_xml_functions *f, xmlXPathContextPtr ctx,
                                        int count, xmlXPathObjectPtr *args) {
  if (count < 0) {
    VALUE uri = ctx->functionURI ? NOKOGIRI_STR_NEW2(ctx->functionURI) : Qnil;
    VALUE found = rb_funcall(f->receiver, "__xml_lookup", 2, uri, NOKOGIRI_STR_NEW2(ctx->function));
    return xmlXPathNewBoolean(RTEST(found));
  }
  // Split large argument lists before exhausting the SDK string arena.
  // Acknowledgements are nil and never refer to these temporary values.
  gruby_state *frame = &gruby_sdk_state;
  size_t start = frame->offset, slots = frame->count;
  int used = frame->used;
  int batching = 0;
  VALUE list = rb_ary_new2(count);
  for (int i = 0; i < count; i++) {
    xmlXPathObjectPtr arg = args[i];
    VALUE item;
    if (arg->type == XPATH_STRING) item = NOKOGIRI_STR_NEW2(arg->stringval);
    else if (arg->type == XPATH_BOOLEAN) item = arg->boolval ? Qtrue : Qfalse;
    else if (arg->type == XPATH_NUMBER) item = rb_float_new(arg->floatval);
    else if (arg->type == XPATH_NODESET) item = g_xpath_nodes(arg->nodesetval, ctx->doc);
    else rb_raise(rb_eArgError, "unsupported XML function argument");
    rb_ary_push(list, item);
    // Predicates may send a subtree for every match in a single evaluation.
    // Flush node arguments so each call can reuse the same scratch space.
    if (arg->type == XPATH_NODESET || frame->offset - start >= 16384 ||
        frame->count - slots >= 512 ||
        (batching && i + 1 == count)) {
      batching = 1;
      if (!NIL_P(rb_funcall(f->receiver, "__xml_args", 1, list))) g_fail();
      frame->count = slots;
      frame->offset = start;
      frame->used = used;
      list = rb_ary_new2(count - i - 1);
    }
  }
  VALUE uri = ctx->functionURI ? NOKOGIRI_STR_NEW2(ctx->functionURI) : Qnil;
  VALUE response = rb_funcall(f->receiver, "__xml_call", 3, uri,
                              NOKOGIRI_STR_NEW2(ctx->function), list);
  Check_Type(response, T_ARRAY);
  int kind = NUM2INT(rb_ary_entry(response, 0));
  VALUE value = rb_ary_entry(response, 1);
  if (kind == 1) return xmlXPathNewBoolean(RTEST(value));
  if (kind == 2) return xmlXPathNewFloat(NUM2DBL(value));
  if (kind == 3) return xmlXPathNewString(BAD_CAST StringValueCStr(value));
  if (kind != 4) rb_raise(rb_eArgError, "unsupported XML function result");
  // Only indices into input node sets may cross back into native code.
  Check_Type(value, T_ARRAY);
  xmlNodePtr nodes[512];
  long n = RARRAY_LEN(value);
  if (n > 512) rb_raise(rb_eArgError, "oversized XML function result");
  for (long i = 0; i < n; i++) {
    VALUE ref = rb_ary_entry(value, i);
    Check_Type(ref, T_ARRAY);
    int a = NUM2INT(rb_ary_entry(ref, 0)), b = NUM2INT(rb_ary_entry(ref, 1));
    if (a < 0 || a >= count || args[a]->type != XPATH_NODESET ||
        b < 0 || b >= xmlXPathNodeSetGetLength(args[a]->nodesetval))
      rb_raise(rb_eArgError, "invalid XML function node");
    nodes[i] = args[a]->nodesetval->nodeTab[b];
    if (nodes[i]->type == XML_NAMESPACE_DECL) rb_raise(rb_eArgError, "unsupported namespace result");
  }
  xmlXPathObjectPtr out = xmlXPathNewNodeSet(NULL);
  for (long i = 0; out && i < n; i++) {
    if (xmlXPathNodeSetAdd(out->nodesetval, nodes[i]) < 0) {
      xmlXPathFreeObject(out);
      return NULL;
    }
  }
  return out;
}

// Guest exceptions must unwind through libxml first. A nested query or
// transform can use the VM scratch state while the outer tree stays live.
static xmlXPathObjectPtr g_xml_protected(g_xml_functions *f, xmlXPathContextPtr ctx,
                                         int count, xmlXPathObjectPtr *args) {
  g_xpath_state *s = g_xpath_data();
  g_xpath_state saved = *s;
  memset(s, 0, sizeof(*s));
  s->xpath_input = saved.staged_input;
  jmp_buf guard;
  jmp_buf *previous = gruby_sdk_state.guard;
  gruby_sdk_state.guard = &guard;
  xmlXPathObjectPtr result;
  if (setjmp(guard)) {
    result = NULL;
    f->failed = 1;
  } else {
    result = g_xml_function_dispatch(f, ctx, count, args);
  }
  gruby_sdk_state.guard = previous;
  g_xpath_clear(s);
  *s = saved;
  return result;
}

static void g_xml_function(xmlXPathParserContextPtr parser, int argc) {
  xmlXPathContextPtr ctx = parser->context;
  g_xml_functions *f = ctx->funcLookupData;
  if (!f || f->failed || argc < 0 || argc > 512 || argc > parser->valueNr) {
    xmlXPathSetArityError(parser);
    return;
  }
  xmlXPathObjectPtr args[512];
  for (int i = argc; i > 0; i--) args[i - 1] = valuePop(parser);
  xmlXPathObjectPtr out = g_xml_protected(f, ctx, argc, args);
  for (int i = 0; i < argc; i++) xmlXPathFreeObject(args[i]);
  if (!out || valuePush(parser, out) < 0) {
    if (out) xmlXPathFreeObject(out);
    xmlXPathSetTypeError(parser);
  }
}

// libxslt already uses funcLookupData for its own lookup hook. Delegate
// non-guest names to that hook without interposing on the global registry.
static xmlXPathFunction g_xml_lookup(void *data, const xmlChar *name, const xmlChar *uri) {
  g_xml_functions *f = data;
  if (f->failed) return g_xml_function;
  xmlXPathContext query = {0};
  query.function = name;
  query.functionURI = uri;
  xmlXPathObjectPtr reply = g_xml_protected(f, &query, -1, NULL);
  int found = reply && reply->boolval;
  xmlXPathFreeObject(reply);
  if (found || f->failed) return g_xml_function;
  return f->lookup ? f->lookup(f->data, name, uri) : NULL;
}

void gr_xml_install(xmlXPathContextPtr ctx, void *data) {
  g_xml_functions *f = data;
  if (!f || !f->receiver) return;
  f->lookup = ctx->funcLookupFunc;
  f->data = ctx->funcLookupData;
  xmlXPathRegisterFuncLookup(ctx, g_xml_lookup, f);
}
