#include <ruby.h>
#ifndef GRUBY_H
#define gruby_define_callback_method rb_define_singleton_method
#endif

static VALUE change(VALUE self, VALUE list, VALUE table, VALUE key) {
  VALUE item = rb_hash_delete(table, key);
  rb_ary_store(list, -1, item);
  rb_hash_aset(table, ID2SYM(rb_intern("list")), list);
  rb_ary_push(list, table);
  rb_raise(rb_eArgError, "changed");
  return Qnil;
}

static VALUE transform(VALUE self, VALUE target, VALUE arg) {
  ID method = rb_intern("process");
  if (!rb_respond_to(target, method))
    return Qfalse;
  VALUE value = rb_funcallv(target, method, 1, &arg);
  if (rb_block_given_p())
    return rb_yield_values(2, value, arg);
  return value;
}

void Init_parity(void) {
  VALUE parity = rb_define_module("Parity");
  rb_define_singleton_method(parity, "change", change, 3);
  gruby_define_callback_method(parity, "transform", transform, 2);
}
