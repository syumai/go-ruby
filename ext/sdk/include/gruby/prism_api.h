// Original mkmf headers provide declarations for the entire MRI binding.
// The guest reconstructs AST objects with the gem's Ruby deserializer.
#include <ruby.h>
#include <ruby/encoding.h>
#include <ruby/version.h>
#include <prism.h>
#ifdef GRUBY_NODE
// Keep the non-guest object builders internal to api_node.o.
static VALUE pm_source_new(const pm_parser_t *, rb_encoding *, VALUE, VALUE, VALUE, bool);
static VALUE pm_token_new(const pm_parser_t *, const pm_token_t *, rb_encoding *, VALUE, bool);
static VALUE pm_ast_new(const pm_parser_t *, const pm_node_t *, rb_encoding *, VALUE, bool);
static VALUE pm_integer_new(const pm_integer_t *);
#endif
#include "prism/extension.h"
#undef rb_define_class_under
#define rb_define_class_under(...) Qnil
#ifndef GRUBY_NODE
typedef VALUE (*gr_prism_fn)(int, VALUE *, VALUE);
void gr_prism_define(const char *, gr_prism_fn, VALUE);
VALUE gr_prism_bytes(const char *, long);
const char *gr_prism_ptr(VALUE);
long gr_prism_len(VALUE);
void gr_prism_error(void) __attribute__((noreturn));
#define ruby_version "4.1.0"
#define rb_utf8_encoding() NULL
#undef rb_intern
#undef rb_intern_const
#define rb_intern(s) ((ID)(uintptr_t)(s))
#define rb_intern_const rb_intern
#define rb_const_get(...) Qnil
#undef rb_define_module
#define rb_define_module(...) Qnil
#define rb_define_const(...) ((void)0)
#undef rb_define_singleton_method
#define rb_define_singleton_method(m,n,f,a) do { \
  if (!strcmp(n,"parse_success?") || !strcmp(n,"parse_failure?") || !strcmp(n,"dump")) \
    gr_prism_define(n, f, Qtrue); \
} while (0)
#undef HAVE_RB_EXT_RACTOR_SAFE
#undef rb_scan_args
#define rb_scan_args(argc,argv,fmt,input,opts) do { \
  *(input) = (argv)[0]; *(opts) = Qnil; \
} while (0)
#undef RB_TYPE_P
#define RB_TYPE_P(v,t) ((t) == T_STRING)
#undef RSTRING_PTR
#undef RSTRING_LEN
#define RSTRING_PTR(v) gr_prism_ptr(v)
#define RSTRING_LEN(v) gr_prism_len(v)
#undef rb_str_new
#define rb_str_new gr_prism_bytes
#define rb_raise(...) gr_prism_error()
#define rb_exc_raise(...) gr_prism_error()
#undef rb_exc_new_cstr
#define rb_exc_new_cstr(...) Qnil
#define rb_exc_new_str(...) Qnil
#define rb_obj_freeze(v) (v)
#define rb_protect(...) (gr_prism_error(), Qnil)
#define rb_jump_tag(...) gr_prism_error()
#undef rb_enc_str_new
#define rb_enc_str_new(...) Qnil
#define rb_locale_encoding() NULL
#define rb_enc_find(...) NULL
#define rb_ivar_set(...) Qnil
#endif
