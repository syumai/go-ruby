_Noreturn void gr_config_error(const char *format, ...) {
  char message[128];
  va_list args;
  va_start(args, format);
  vsnprintf(message, sizeof(message), format, args);
  va_end(args);
  const char *reason = ERR_reason_error_string(ERR_peek_last_error());
  char detail[256];
  snprintf(detail, sizeof(detail), "%s", reason ? reason : "invalid configuration");
  ERR_clear_error();
  gr_ssl_reset();
  rb_raise(rb_eArgError, "%s: %s", message, detail);
}
extern void gr_config_load(CONF *, BIO *);

// Validate the bytes again on the host side, even for direct calls to the
// SDK entry point. Only ordinary section headers, comments and assignments
// are accepted. Never pass includes, pragmas, line continuations, or
// environment substitutions to the native parser.
static CONF *g_config_load(VALUE input) {
  Check_Type(input, T_STRING);
  const unsigned char *bytes = g_cert_bytes(input);
  int start = 1;
  for (long i = 0; i < RSTRING_LEN(input); i++) {
    unsigned char c = bytes[i];
    if (!c || c == '$' || (c == '\\' && (i + 1 == RSTRING_LEN(input) ||
        bytes[i + 1] == '\n' || bytes[i + 1] == '\r')))
      gr_ssl_fail(0);
    if (c == '\n' || c == '\r') {
      start = 1;
      continue;
    }
    if (start && c != ' ' && c != '\t') {
      if (!(c == '[' || c == '#' || c == '=' || c == '_' || (c >= '0' && c <= '9') ||
            (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')))
        gr_ssl_fail(0);
      start = 0;
    }
  }
  CONF *config = g_crypto_state()->config = NCONF_new(NULL);
  if (!config)
    gr_ssl_fail(0);
  BIO *bio = BIO_new_mem_buf(bytes, RSTRING_LEN(input));
  if (!bio)
    gr_ssl_fail(0);
  gr_config_load(config, bio);
  return config;
}

static VALUE g_config_parse(VALUE mod, VALUE bytes) {
  gr_ssl_reset();
  ERR_clear_error();
  CONF *config = g_config_load(bytes);
  STACK_OF(OPENSSL_CSTRING) *names = g_crypto_state()->sections = NCONF_get_section_names(config);
  if (!names)
    gr_ssl_fail(0);
  VALUE rows = rb_ary_new();
  for (int i = 0; i < sk_OPENSSL_CSTRING_num(names); i++) {
    const char *name = sk_OPENSSL_CSTRING_value(names, i);
    VALUE pairs = rb_ary_new();
    STACK_OF(CONF_VALUE) *section = NCONF_get_section(config, name);
    for (int j = 0; j < sk_CONF_VALUE_num(section); j++) {
      CONF_VALUE *item = sk_CONF_VALUE_value(section, j);
      rb_ary_push(pairs, rb_ary_new_from_args(2, rb_str_new_cstr(item->name),
                                              rb_str_new_cstr(item->value)));
    }
    rb_ary_push(rows, rb_ary_new_from_args(2, rb_str_new_cstr(name), pairs));
  }
  gr_ssl_reset();
  ERR_clear_error();
  return rows;
}
