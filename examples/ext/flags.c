#include <ruby.h>
static VALUE empty(VALUE self, VALUE value) {
  return NIL_P(value) ? Qtrue : Qfalse;
}
static VALUE collect(VALUE self, VALUE input) {
  VALUE result = rb_ary_new();
  for (long i = 0; i < RARRAY_LEN(input); i++)
    rb_ary_push(result, RARRAY_PTR(input)[i]);
  return result;
}
void Init_flags(void) {
  rb_define_singleton_method(rb_define_module("Flags"), "collect", collect, 1);
  rb_define_singleton_method(rb_define_module("Flags"), "empty?", empty, 1);
}
