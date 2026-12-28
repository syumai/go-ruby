#ifndef GRUBY_H
#define GRUBY_H
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

// A small source-compatible subset. VALUEs are local to one invocation.
typedef struct {
  char type;
  const char *ptr;
  size_t len;
  int64_t number;
} VALUE;
#define Qnil ((VALUE){.type = 'n'})
#define Qtrue ((VALUE){.type = 't'})
#define Qfalse ((VALUE){.type = 'f'})
#define NIL_P(x) ((x).type == 'n')
#define RSTRING_PTR(x) ((x).ptr)
#define RSTRING_LEN(x) ((long)(x).len)
#define StringValueCStr(x) RSTRING_PTR(x)
#define LONG2NUM(x) ((VALUE){.type = 'i', .number = (x)})
#define INT2NUM(x) LONG2NUM(x)
#define NUM2LONG(x) ((long)(x).number)
#define NUM2INT(x) ((int)(x).number)
#define RB_INTEGER_TYPE_P(x) ((x).type == 'i')
#define RUBY_METHOD_FUNC(f) (f)
static char g_strings[65536];
static size_t g_offset;
static VALUE rb_str_new(const char *s, long n) {
  if (n < 0 || (size_t)n >= sizeof(g_strings) - g_offset)
    return Qnil;
  char *p = g_strings + g_offset;
  if (s)
    memmove(p, s, n);
  p[n] = 0;
  g_offset += n + 1;
  return (VALUE){'s', p, (size_t)n, 0};
}
static VALUE rb_str_new_cstr(const char *s) { return rb_str_new(s, strlen(s)); }
#define rb_str_new2 rb_str_new_cstr
#define rb_utf8_str_new_cstr rb_str_new_cstr
static VALUE rb_define_module(const char *name) {
  return rb_str_new_cstr(name);
}
typedef VALUE (*g_func)(void);
typedef struct {
  VALUE owner;
  const char *name;
  g_func fn;
  int arity;
  int both;
} g_method;
static g_method g_table[128];
static int g_count;
static void g_define(VALUE mod, const char *name, g_func fn, int arity,
                     int both) {
  if (g_count < 128)
    g_table[g_count] = (g_method){mod, name, fn, arity, both};
  g_count++;
}
#define rb_define_singleton_method(m, n, f, a) g_define(m, n, (g_func)(f), a, 0)
#define rb_define_module_function(m, n, f, a) g_define(m, n, (g_func)(f), a, 1)
#endif
