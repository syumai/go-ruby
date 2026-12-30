// Signed hexadecimal strings are the wire format. Check every guest
// argument before acquiring native resources, and release all slots before
// allocating the Ruby result (which may raise).
extern int gr_bn_run(const char *, BIGNUM **, int, int, BN_CTX *);
static VALUE g_bn_call(VALUE self, VALUE operation, VALUE args, VALUE shift, VALUE flags) {
  const char *op = StringValueCStr(operation);
  long n = RARRAY_LEN(args);
  int bits = NUM2INT(shift), mask = NUM2INT(flags);
  if (n < 1 || n > 3 || bits < 0 || bits > 16384 || mask < 0 || mask > 7)
    rb_raise(rb_eArgError, "invalid BN arguments");
  const char *hex[3];
  for (int i = 0; i < n; i++) {
    hex[i] = StringValueCStr(rb_ary_entry(args, i));
    const char *digits = hex[i] + (*hex[i] == '-');
    if (!*digits || strlen(digits) > 4096 ||
        digits[strspn(digits, "0123456789abcdefABCDEF")])
      rb_raise(rb_eArgError, "invalid or oversized BN");
  }

  ERR_clear_error();
  BIGNUM *slots[5] = {0};
  BN_CTX *ctx = BN_CTX_new();
  int result = -1;
  char output[2][8195];
  if (!ctx) goto done;
  for (int i = 0; i < n; i++) {
    if (!BN_hex2bn(&slots[i], hex[i])) goto done;
    if (mask & (1 << i)) BN_set_flags(slots[i], BN_FLG_CONSTTIME);
  }
  if (!strcmp(op, "exp") && n == 2 &&
      (BN_num_bits(slots[1]) > 15 ||
       BN_get_word(slots[1]) * BN_num_bits(slots[0]) > 32768)) goto done;
  result = gr_bn_run(op, slots, (int)n, bits, ctx);
  if (result < 0 || result >= 5) goto done;
  for (int i = 0; i < (slots[4] ? 2 : 1); i++) {
    char *s = BN_bn2hex(slots[result + i]);
    if (!s || strlen(s) >= sizeof(output[i])) result = -1;
    else strcpy(output[i], s);
    OPENSSL_clear_free(s, s ? strlen(s) : 0);
    if (result < 0) break;
  }
done:
  BN_CTX_free(ctx);
  int pair = slots[4] != NULL;
  for (int i = 0; i < 5; i++) BN_clear_free(slots[i]);
  ERR_clear_error();
  if (result < 0) rb_raise(rb_eArgError, "BN operation failed");
  if (result >= 5) return result == 6 ? Qtrue : Qfalse;
  VALUE first = rb_str_new_cstr(output[0]);
  return pair ? rb_ary_new_from_args(2, first, rb_str_new_cstr(output[1])) : first;
}
