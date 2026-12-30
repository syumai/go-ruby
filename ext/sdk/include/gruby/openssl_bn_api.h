// Compile the original ossl_bn.c methods against call-local BIGNUM slots.
// Only the dispatcher below supplies VALUEs. Nothing points into the guest.
#define GR_OSSL
#include "openssl_api.h"
#include <setjmp.h>

struct gr_bn_call {
  BIGNUM **result;
  BN_CTX *ctx;
  jmp_buf error;
};
static _Thread_local struct gr_bn_call *gr_bn_current;

#undef ossl_raise
#undef ossl_bn_ctx
#undef GetBNPtr
#undef RTYPEDDATA_DATA
#undef TypedData_Wrap_Struct
#undef TypedData_Get_Struct
#undef NUM2INT
#undef rb_obj_class
#define rb_obj_class(obj) Qnil
#undef rb_scan_args
static int gr_bn_scan(int argc, VALUE *argv, VALUE **targets) {
  for (int i = 0; i < argc; i++) *targets[i] = argv[i];
  return argc;
}
#define rb_scan_args(argc, argv, format, ...) gr_bn_scan(argc, argv, (VALUE *[]){__VA_ARGS__})
#undef rb_check_frozen
#undef rb_check_arity
#undef rb_ary_new3
#define ossl_raise(...) longjmp(gr_bn_current->error, 1)
#define ossl_bn_ctx (gr_bn_current->ctx)
#define RTYPEDDATA_DATA(obj) (*(BIGNUM **)(obj))
#define GetBNPtr(obj) RTYPEDDATA_DATA(obj)
#define TypedData_Get_Struct(obj, type, desc, ptr) ((ptr) = GetBNPtr(obj))
#define TypedData_Wrap_Struct(...) ((VALUE)gr_bn_current->result++)
#define NUM2INT(v) ((int)(v))
#define rb_check_frozen(obj) ((void)0)
#define rb_check_arity(...) ((void)0)
// Both results of division are already in the two output slots.
#define rb_ary_new3(...) Qnil

#define GR_UNARY(f) static VALUE ossl_bn_##f(VALUE);
#define GR_BINARY(f) static VALUE ossl_bn_##f(VALUE, VALUE);
#define GR_TERNARY(f) static VALUE ossl_bn_##f(VALUE, VALUE, VALUE);
#define GR_BN_UNARY(F) F(sqr) F(uplus) F(uminus) F(abs)
#define GR_BN_BINARY(F) F(add) F(sub) F(mul) F(div) F(mod) F(exp) F(gcd) \
  F(mod_sqr) F(mod_sqrt) F(mod_inverse)
#define GR_BN_TERNARY(F) F(mod_add) F(mod_sub) F(mod_mul) F(mod_exp)
#define GR_BN_BITS(F) F(set_bit) F(clear_bit) F(mask_bits) F(lshift) F(rshift)
GR_BN_UNARY(GR_UNARY)
GR_BN_BINARY(GR_BINARY)
GR_BN_BITS(GR_BINARY)
GR_BN_TERNARY(GR_TERNARY)
static VALUE ossl_bn_s_generate_prime(int, VALUE *, VALUE);
static VALUE ossl_bn_s_rand(int, VALUE *, VALUE);
static VALUE ossl_bn_s_rand_range(VALUE, VALUE);
static VALUE ossl_bn_is_prime(int, VALUE *, VALUE);
#undef GR_UNARY
#undef GR_BINARY
#undef GR_TERNARY

static int gr_bn_dispatch(const char *op, BIGNUM **slots, int n, int bits) {
  VALUE a = (VALUE)&slots[0], b = (VALUE)&slots[1], c = (VALUE)&slots[2];
#define GR_UNARY(f) if (n == 1 && !strcmp(op, #f)) { ossl_bn_##f(a); return 3; }
#define GR_BINARY(f) if (n == 2 && !strcmp(op, #f)) { ossl_bn_##f(a, b); return 3; }
#define GR_TERNARY(f) if (n == 3 && !strcmp(op, #f)) { ossl_bn_##f(a, b, c); return 3; }
#define GR_BITS(f) if (n == 1 && !strcmp(op, #f)) { ossl_bn_##f(a, bits); return slots[3] ? 3 : 0; }
  GR_BN_UNARY(GR_UNARY)
  GR_BN_BINARY(GR_BINARY)
  GR_BN_TERNARY(GR_TERNARY)
  GR_BN_BITS(GR_BITS)
  if (n == 1 && !strcmp(op, "rand") && BN_num_bits(slots[0]) <= 3) {
    int options = (int)BN_get_word(slots[0]);
    if (options > 5) return -1;
    VALUE args[] = {bits, (VALUE)(options / 2 - 1), options & 1 ? Qtrue : Qfalse};
    ossl_bn_s_rand(3, args, Qnil);
    return 3;
  }
  if (!strcmp(op, "generate_prime") && bits >= 3 && bits <= 1024) {
    // Avoid an unbounded search for incompatible congruences. Accept
    // only small powers of two and odd residues for ordinary primes.
    int safe = !BN_is_zero(slots[0]);
    if (n > 1) {
      if (safe || bits < 32 || BN_is_negative(slots[1])) return -1;
      BN_ULONG add = BN_get_word(slots[1]);
      if (add < 2 || add > 256 || (add & (add - 1))) return -1;
      if (n == 3 && (BN_is_negative(slots[2]) || !BN_is_odd(slots[2]) ||
                     BN_cmp(slots[2], slots[1]) >= 0)) return -1;
    }
    VALUE args[] = {bits, safe ? Qtrue : Qfalse, n > 1 ? b : Qnil, n == 3 ? c : Qnil};
    ossl_bn_s_generate_prime(4, args, Qnil);
    return 3;
  }
  if (n == 1 && !strcmp(op, "rand_range")) {
    ossl_bn_s_rand_range(Qnil, a);
    return 3;
  }
  if (n == 1 && !strcmp(op, "prime"))
    return ossl_bn_is_prime(0, NULL, a) == Qtrue ? 6 : 5;
  return -1;
}

int gr_bn_run(const char *op, BIGNUM **slots, int n, int bits, BN_CTX *ctx) {
  struct gr_bn_call call = {.result = slots + 3, .ctx = ctx};
  gr_bn_current = &call;
  int result;
  if (setjmp(call.error)) result = -1;
  else result = gr_bn_dispatch(op, slots, n, bits);
  gr_bn_current = NULL;
  return result;
}
