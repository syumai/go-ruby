// Racc 1.8.1 keeps its parser struct within a single invocation. All Ruby
// arrays and hashes stay live in the guest while the C parser suspends.
#include <ruby.h>
#define rb_id2name(id) (id)
#define SYMBOL_P(x) RB_TYPE_P(x, T_SYMBOL)
static const char g_racc_none[] = "_reduce_none";
static inline ID g_racc_intern(ID id) {
  return !strcmp(id, g_racc_none) ? g_racc_none : id;
}
#define rb_intern_const g_racc_intern
#define SYM2ID(v) g_racc_intern((v)->ptr)
#define PRIsVALUE "s"
#define rb_obj_class(v) "unexpected object"
#define Qundef Qnil
#define rb_gc_mark(v) ((void)(v))
#define RB_BLOCK_CALL_FUNC_ARGLIST(arg, data) VALUE arg, VALUE data
typedef VALUE rb_block_call_func(VALUE, VALUE);

static inline int g_racc_type(VALUE v, int type) {
  VALUE ok = rb_funcall(v, "respond_to?", 1, g_symbol(type == T_ARRAY ? "to_ary" : "to_hash"));
  return RTEST(ok);
}
#undef RB_TYPE_P
#define RB_TYPE_P(v, t) ((t) == T_ARRAY || (t) == T_HASH ? g_racc_type(v, t) : TYPE(v) == (t))
static inline VALUE g_guest_array(void) {
  return rb_funcall(rb_ary_new(), "itself", 0);
}
#undef RARRAY_LEN
#define RARRAY_LEN(a) NUM2LONG(rb_funcall(a, "length", 0))
#define rb_ary_new2(n) g_guest_array()
#define rb_ary_store(a, i, v) rb_funcall(a, "[]=", 2, LONG2NUM(i), v)
#define rb_ary_entry(a, i) rb_funcall(a, "[]", 1, LONG2NUM(i))
#define rb_ary_pop(a) rb_funcall(a, "pop", 0)
#define rb_ary_subseq(a, i, n) rb_funcall(a, "[]", 2, LONG2NUM(i), LONG2NUM(n))
#define rb_hash_aref(h, k) rb_funcall(h, "[]", 1, k)
#define rb_ivar_get(v, id) rb_funcall(v, "instance_variable_get", 1, g_symbol(id))
#define rb_ivar_set(v, id, x) rb_funcall(v, "instance_variable_set", 2, g_symbol(id), x)
#define rb_iv_set rb_ivar_set

// The temporary CparseParams never crosses the wire. Guest values are
// rooted by the resumable frame until the parser returns or raises.
#undef TypedData_Make_Struct
#define TypedData_Make_Struct(klass, type, desc, var)                          \
  ({ VALUE params = g_value_new(T_DATA);                            \
     (var) = (type *)g_data_storage(sizeof(type));                             \
     memset((var), 0, sizeof(type));                                          \
     params->ptr = (char *)(var); params; })
#define rb_check_typeddata(v, type) ((void *)(v)->ptr)
#define rb_const_defined(owner, id) 0
#define rb_const_get_at rb_const_get
#define rb_define_private_method(owner, name, fn, arity)                       \
  g_define(owner, name, (g_func)(fn), arity, 4)
// The companion Ruby loader installs runtime constants. The internal
// parser state class has no instances visible to application code.
#define rb_define_const(owner, name, v) ((void)0)
#define rb_undef_alloc_func(owner) ((void)0)
#define rb_undef_method(owner, name) ((void)0)
#define rb_catch(tag, fn, data) fn(Qnil, data)
#define rb_iter_break() return Qtrue
#define rb_block_call(lexer, method, n, args, fn, data)                       \
  do {                                                                         \
    VALUE it = rb_funcall(lexer, "to_enum", 1, g_symbol(method));               \
    VALUE parser = ((struct cparse_params *)rb_check_typeddata(data, 0))->parser;\
    for (;;) {                                                                 \
      VALUE pair = rb_funcall(parser, "__gruby_racc_next", 1, it);             \
      if (NIL_P(pair) || RTEST(fn(rb_ary_entry(pair, 0), data))) break;         \
    }                                                                          \
  } while (0)
// Called inside reduce0. Translate the guest's catch result to the
// reducer's normal, yyerror and yyaccept status codes.
#define g_racc_action(parser, mid, n, ...)                                     \
  ({ VALUE pair = rb_funcall(parser, "__gruby_racc_action", (n) + 1,            \
                             g_symbol(mid), __VA_ARGS__);                       \
     VALUE status = rb_ary_entry(pair, 0);                                     \
     if (NUM2INT(status)) return status;                                       \
     rb_ary_entry(pair, 1); })
