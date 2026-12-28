#include <ruby.h>
static VALUE empty(VALUE self, VALUE value) {
  return NIL_P(value) ? Qtrue : Qfalse;
}
void Init_flags(void) {
  rb_define_singleton_method(rb_define_module("Flags"), "empty?", empty, 1);
}
