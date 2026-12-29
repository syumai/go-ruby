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
static VALUE memory_size(VALUE self) {
  return ULONG2NUM(gruby_memory_size());
}
static VALUE invalid_span(VALUE self) {
  gruby_memory_at(gruby_memory_size() - 1, 2);
  return Qnil;
}
void Init_flags(void) {
  VALUE flags = rb_define_module("Flags");
  rb_define_singleton_method(flags, "memory_size", memory_size, 0);
  rb_define_singleton_method(flags, "invalid_span", invalid_span, 0);
  rb_define_singleton_method(flags, "collect", collect, 1);
  rb_define_singleton_method(flags, "empty?", empty, 1);
}
