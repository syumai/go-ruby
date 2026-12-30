#include <ruby.h>
#include <time.h>
// Deliberately exported by both example objects to test symbol isolation.
volatile int gruby_shared_test_symbol = 1;
static VALUE empty(VALUE self, VALUE value) {
  return gruby_shared_test_symbol == 1 && NIL_P(value) ? Qtrue : Qfalse;
}
static VALUE collect(VALUE self, VALUE input) {
  VALUE result = rb_ary_new();
  for (long i = 0; i < RARRAY_LEN(input); i++)
    rb_ary_push(result, RARRAY_PTR(input)[i]);
  return result;
}
static VALUE memory_size(VALUE self) { return ULONG2NUM(gruby_memory_size()); }
static VALUE invalid_span(VALUE self) {
  gruby_memory_at(gruby_memory_size() - 1, 2);
  return Qnil;
}
static VALUE interruptible(VALUE self) {
  fprintf(stderr, "flags waiting\n");
  fflush(stderr);
  for (int i = 0; i < 10000; ++i) {
    if (gruby_interrupted()) {
      fprintf(stderr, "flags interrupted\n");
      rb_thread_check_ints();
    }
    struct timespec pause = {0, 1000000};
    nanosleep(&pause, NULL);
  }
  rb_raise(rb_eRuntimeError, "missed cancellation");
  return Qnil;
}
static void register_objects(VALUE);
void Init_flags(void) {
  VALUE flags = rb_define_module("Flags");
  register_objects(flags);
  rb_define_singleton_method(flags, "interruptible", interruptible, 0);
  rb_define_singleton_method(flags, "memory_size", memory_size, 0);
  rb_define_singleton_method(flags, "invalid_span", invalid_span, 0);
  rb_define_singleton_method(flags, "collect", collect, 1);
  rb_define_singleton_method(flags, "empty?", empty, 1);
}

typedef struct {
  int64_t total;
} counter;
static const rb_data_type_t counter_type = {"flags/counter",
                                            {0, RUBY_TYPED_DEFAULT_FREE, 0},
                                            0,
                                            0,
                                            RUBY_TYPED_FREE_IMMEDIATELY};
static VALUE allocate_counter(VALUE klass) {
  counter *p;
  return TypedData_Make_Struct(klass, counter, &counter_type, p);
}
static VALUE add(VALUE self, VALUE delta) {
  counter *p;
  rb_check_frozen(self);
  TypedData_Get_Struct(self, counter, &counter_type, p);
  p->total += NUM2INT(delta);
  return LONG2NUM(p->total);
}
static VALUE edit(VALUE self, VALUE ary, VALUE hash, VALUE data) {
  counter *p;
  TypedData_Get_Struct(data, counter, &counter_type, p);
  VALUE first = rb_ary_entry(ary, 0);
  rb_ary_store(ary, 0, rb_hash_delete(hash, ID2SYM(rb_intern("from"))));
  rb_ary_push(ary, data);
  rb_hash_aset(hash, ID2SYM(rb_intern("saved")), first);
  rb_hash_aset(hash, INT2NUM(7), LONG2NUM(p->total));
  return ary;
}
static VALUE direct(VALUE self, VALUE ary, VALUE hash) {
  if (RARRAY_LEN(ary))
    RARRAY_PTR(ary)[0] = rb_hash_aref(hash, INT2NUM(7));
  return hash;
}
static int copy_pair(VALUE key, VALUE value, VALUE result) {
  rb_hash_aset(result, key, rb_ary_new_from_args(2, value, key));
  return ST_CONTINUE;
}
static VALUE pairs(VALUE self, VALUE input) {
  VALUE result = rb_hash_new();
  rb_hash_foreach(input, copy_pair, result);
  return result;
}
static VALUE remember(VALUE self, VALUE item) {
  gruby_ref_set(self, 0, item);
  return item;
}
static VALUE recall(VALUE self) { return gruby_ref_get(self, 0); }
static VALUE lookup(VALUE self, VALUE h, VALUE k) { return rb_hash_aref(h,k); }
static VALUE change_then_raise(VALUE self, VALUE array, VALUE hash) {
  rb_ary_push(array, INT2NUM(1));
  rb_hash_aset(hash, INT2NUM(2), INT2NUM(3));
  rb_raise(rb_eArgError, "changed");
  return Qnil;
}
static VALUE callback(VALUE self, VALUE target) {
  return gruby_return_call(target, rb_intern("reverse"), 0, NULL);
}
static VALUE calculate(VALUE self, VALUE target, VALUE x) {
  VALUE y = rb_funcall(target, rb_intern("adjust"), 1, x);
  VALUE z = rb_funcall(target, rb_intern("adjust"), 1, y);
  return INT2NUM(NUM2INT(z) + 1);
}
static VALUE transfer(VALUE self, VALUE h, VALUE key, VALUE a) {
  VALUE previous = rb_hash_aref(h, key);
  rb_hash_aset(h, key, rb_ary_entry(a, -1));
  rb_ary_store(a, -1, previous);
  return rb_hash_delete(h, key);
}
static VALUE yield_twice(VALUE self, VALUE item) {
  if (rb_block_given_p() && !rb_respond_to(rb_block_proc(), rb_intern("call")))
    rb_raise(rb_eArgError, "invalid block");
  VALUE result = rb_yield(item);
  return rb_yield_values(2, result, item);
}
static void release_count(void *p) {
  if (*(int *)p > 0)
    fprintf(stderr, "flags released %d\n", *(int *)p);
}
static VALUE count_calls(VALUE self) {
  int *calls = gruby_vm_data(sizeof(int), release_count);
  return INT2NUM(++*calls);
}
typedef struct {
  VALUE first;
  long updates;
  VALUE last;
} pair_box;
RUBY_REFERENCES(pair_edges) = {
    RUBY_REF_EDGE(pair_box, first),
    RUBY_REF_EDGE(pair_box, last),
    RUBY_REF_END
};
static const rb_data_type_t pair_type = {
    "flags/pair",
    {RUBY_REFS_LIST_PTR(pair_edges), RUBY_TYPED_DEFAULT_FREE},
    NULL, NULL, RUBY_TYPED_DECL_MARKING | RUBY_TYPED_WB_PROTECTED};
static VALUE allocate_pair(VALUE klass) {
  pair_box *p;
  return TypedData_Make_Struct(klass, pair_box, &pair_type, p);
}
static VALUE pair_set(VALUE self, VALUE first, VALUE last) {
  pair_box *p;
  TypedData_Get_Struct(self, pair_box, &pair_type, p);
  RB_OBJ_WRITE(self, &p->first, first);
  p->last = last;
  p->updates++;
  if (last == Qfalse)
    rb_raise(rb_eArgError, "pair changed");
  return self;
}
static VALUE pair_truthy(VALUE self) {
  pair_box *p;
  TypedData_Get_Struct(self, pair_box, &pair_type, p);
  return RTEST(p->first) ? Qtrue : Qfalse;
}
static VALUE pair_read(VALUE self) {
  pair_box *p;
  TypedData_Get_Struct(self, pair_box, &pair_type, p);
  return rb_ary_new_from_args(3, p->first, p->last, LONG2NUM(p->updates));
}
static void register_objects(VALUE flags) {
  gruby_define_callback_method(flags, "calculate", calculate, 2);
  gruby_define_callback_method(flags, "yield_twice", yield_twice, 1);
  rb_define_singleton_method(flags, "count_calls", count_calls, 0);
  rb_define_singleton_method(flags, "change_then_raise", change_then_raise, 2);
  rb_define_singleton_method(flags, "callback", callback, 1);
  rb_define_singleton_method(flags, "lookup", lookup, 2);
  rb_define_singleton_method(flags, "pairs", pairs, 1);
  VALUE klass = rb_define_class_under(flags, "Counter", rb_cObject);
  rb_define_alloc_func(klass, allocate_counter);
  rb_define_method(klass, "add", add, 1);
  rb_define_method(klass, "remember", remember, 1);
  rb_define_method(klass, "recall", recall, 0);
  rb_define_singleton_method(flags, "edit", edit, 3);
  rb_define_singleton_method(flags, "direct", direct, 2);
  VALUE pair = rb_define_class_under(flags, "Pair", rb_cObject);
  rb_define_alloc_func(pair, allocate_pair);
  rb_define_method(pair, "replace", pair_set, 2);
  rb_define_method(pair, "values", pair_read, 0);
  rb_define_method(pair, "truthy?", pair_truthy, 0);
  gruby_define_callback_method(flags, "transfer", transfer, 3);
}
