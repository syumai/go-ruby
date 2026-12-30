#ifndef GRUBY_H
#define GRUBY_H
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>
#define HAVE_STDINT_H 1
#include <limits.h>
#include <setjmp.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

// VALUE descriptors are local to a call. Borrowed strings point into Wasm.
typedef struct g_value {
  char type;
  char *ptr;
  size_t len;
  union {
    int64_t number;
    double real;
    struct g_value **items;
    struct {
      const size_t *edges;
      char *payload;
      struct g_value *next_data;
    };
  };
  size_t capacity;
  char encoding;
  bool borrowed, frozen, identity;
  uint32_t ref;
  const char *tag, *klass;
  struct g_value **original;
  size_t original_len;
  struct g_value *roots;
} *VALUE;
typedef const char *ID;
typedef VALUE (*g_func)(void);
typedef struct {
  VALUE owner;
  const char *name;
  g_func fn;
  int arity;
  int both;
} g_method;
typedef struct {
  struct g_job *top;
  uint32_t sequence, depth, interrupted;
  void *data;
  size_t size;
  void (*cleanup)(void *);
} g_vm;

typedef struct {
  g_vm *vm;
  _Alignas(max_align_t) char strings[65536];
  VALUE original[4096];
  int saved;
  size_t offset;
  struct g_value values[4096];
  size_t count;
  g_method methods[128];
  int method_count;
  struct g_value yes, no;
  VALUE slots[4096], refs[4096];
  int used, nrefs;
  VALUE declared, block;
  char error[4096];
  VALUE classes[32], bases[32];
  int nclasses;
  unsigned char *memory, *frame;
  size_t memory_size;
  VALUE (*callback)(VALUE, ID, int, const VALUE *);
  // A foreign callback may have to return through its caller before an
  // exception can unwind dispatch. The guard belongs to this worker only.
  jmp_buf *guard;
  jmp_buf trap;
} gruby_state;

typedef struct {
  gruby_state base, *active;
} g_module;
extern g_module GRUBY_MODULE;
#define gruby_sdk_state (*GRUBY_MODULE.active)
static inline _Noreturn void g_fail(void) {
  if (gruby_sdk_state.guard)
    longjmp(*gruby_sdk_state.guard, 1);
  longjmp(gruby_sdk_state.trap, 1);
}
// Cancellation is cooperative. Free any method-local resources before
// calling rb_thread_check_ints, which unwinds to the SDK boundary.
static inline bool gruby_interrupted(void) {
  g_vm *vm = gruby_sdk_state.vm;
  return vm && __atomic_load_n(&vm->interrupted, __ATOMIC_ACQUIRE);
}
static inline void rb_thread_check_ints(void) {
  if (gruby_interrupted())
    g_fail();
}
// One zeroed native allocation per VM and module. The cleanup hook can
// release resources inside it. Only the SDK frees the allocation itself.
static inline void *gruby_vm_data(size_t size, void (*cleanup)(void *)) {
  g_vm *vm = gruby_sdk_state.vm;
  if (!vm || !size)
    g_fail();
  if (!vm->data) {
    vm->data = calloc(1, size);
    if (!vm->data)
      g_fail();
    vm->size = size;
    vm->cleanup = cleanup;
  }
  if (size != vm->size || cleanup != vm->cleanup)
    g_fail();
  return vm->data;
}
static inline VALUE g_value_new(char type) {
  if (gruby_sdk_state.count >= 4096)
    g_fail();
  VALUE v = &gruby_sdk_state.values[gruby_sdk_state.count++];
  *v = (struct g_value){.type = type, .edges = NULL, .payload = NULL,
                        .next_data = NULL};
  return v;
}
#define Qnil ((VALUE)0)
#define Qtrue (&GRUBY_MODULE.base.yes)
#define Qfalse (&GRUBY_MODULE.base.no)
#define NIL_P(x) ((x) == Qnil)
static inline int RB_INTEGER_TYPE_P(VALUE v) {
  return v && (v->type == 'i' || v->type == 'U');
}
static inline VALUE g_num(int64_t n) {
  VALUE v = g_value_new('i');
  v->number = n;
  return v;
}
static inline int64_t g_integer(VALUE v) {
  if (!RB_INTEGER_TYPE_P(v))
    g_fail();
  return v->number;
}
#define LONG2NUM(x) g_num(x)
#define INT2NUM(x) g_num(x)
#define NUM2LONG(x) ((long)g_integer(x))
#define NUM2ULONG(x) ((unsigned long)g_integer(x))
#define NUM2INT(x) ((int)g_integer(x))
static inline VALUE g_string(VALUE v) {
  if (!v || v->type != 's')
    g_fail();
  return v;
}
#define RSTRING_PTR(x) (g_string(x)->ptr)
#define RSTRING_END(x) (RSTRING_PTR(x) + RSTRING_LEN(x))
#define RSTRING_LEN(x) ((long)g_string(x)->len)
#define StringValuePtr(x) RSTRING_PTR(x)
static inline char *StringValueCStr(VALUE x) {
  if (memchr(RSTRING_PTR(x), 0, x->len))
    g_fail();
  return x->ptr;
}
static inline VALUE rb_str_new(const char *s, long n) {
  if (n < 0 ||
      (size_t)n >= sizeof(gruby_sdk_state.strings) - gruby_sdk_state.offset)
    g_fail();
  VALUE v = g_value_new('s');
  v->ptr = gruby_sdk_state.strings + gruby_sdk_state.offset;
  v->capacity = v->len = n;
  if (s)
    memmove(v->ptr, s, n);
  else
    memset(v->ptr, 0, n);
  v->ptr[n] = 0;
  gruby_sdk_state.offset += n + 1;
  return v;
}
static inline VALUE rb_str_new_cstr(const char *s) {
  return rb_str_new(s, strlen(s));
}
#define rb_str_new2 rb_str_new_cstr
#define rb_utf8_str_new_cstr(s) rb_utf8_str_new((s), strlen(s))
#define rb_str_new_frozen(x) (x)
#define RUBY_ASSERT(x)                                                         \
  do {                                                                         \
    if (!(x))                                                                  \
      g_fail();                                                                \
  } while (0)
#define RB_GC_GUARD(x) ((void)(x))
#define rb_ext_ractor_safe(x) ((void)(x))
#define RUBY_METHOD_FUNC(f) (f)
#define rb_cObject Qnil
#define rb_cString rb_define_class("String", rb_cObject)
#define rb_define_method(m, n, f, a) g_define(m, n, (g_func)(f), a, 2)

// A '+' marks a class segment. Unmarked segments are modules.
static inline VALUE g_namespace(VALUE parent, const char *name, int klass) {
  size_t n = (parent ? parent->len + 2 : 0) + strlen(name) + klass;
  VALUE v = rb_str_new(NULL, n);
  snprintf(v->ptr, n + 1, "%s%s%s%s", parent ? parent->ptr : "",
           parent ? "::" : "", klass ? "+" : "", name);
  return v;
}
#define rb_define_module(n) g_namespace(NULL, n, 0)
#define rb_define_module_under(m, n) g_namespace(m, n, 0)
#define rb_define_class(n, s) g_namespace(NULL, n, 1)
static inline VALUE rb_define_class_under(VALUE parent, const char *name,
                                          VALUE base) {
  VALUE klass = g_namespace(parent, name, 1);
  if (base) {
    int i = gruby_sdk_state.nclasses;
    if (i >= 32)
      g_fail();
    gruby_sdk_state.classes[i] = klass;
    gruby_sdk_state.bases[i] = base;
    gruby_sdk_state.nclasses++;
  }
  return klass;
}
static inline void g_define(VALUE mod, const char *name, g_func fn, int arity,
                            int both) {
  if (!mod || gruby_sdk_state.method_count >= 128)
    g_fail();
  gruby_sdk_state.methods[gruby_sdk_state.method_count++] =
      (g_method){mod, name, fn, arity, both};
}
#define gruby_define_callback_method(m, n, f, a) g_define(m, n, (g_func)(f), a, 3)
#define rb_define_singleton_method(m, n, f, a) g_define(m, n, (g_func)(f), a, 0)
#define rb_define_module_function(m, n, f, a) g_define(m, n, (g_func)(f), a, 1)
// Trusted SDK code may address linear memory only during a synchronous
// call. Validate the entire range before forming a host pointer.
static inline size_t gruby_memory_size(void) {
  return gruby_sdk_state.memory_size;
}
static inline unsigned char *gruby_memory_at(uint32_t offset, size_t size) {
  size_t limit = gruby_memory_size();
  if (!gruby_sdk_state.memory || offset > limit || size > limit - offset)
    g_fail();
  return gruby_sdk_state.memory + offset;
}
static inline uint32_t gruby_string_offset(VALUE str) {
  if (!g_string(str)->borrowed)
    g_fail();
  return (uint32_t)((unsigned char *)str->ptr - gruby_sdk_state.memory);
}
#include "ruby/values.h"
#endif
