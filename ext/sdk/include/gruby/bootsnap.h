// The guest enumerates files. Pass only basenames and directory flags to
// Bootsnap, so cache lookups never map a guest path onto the host filesystem.
#include <ruby.h>
#include <stdbool.h>
#define DLEXT ".so"
#define DLEXT_MAXLEN 3
#define DT_DIR 1
#define DT_REG 2
struct g_dir_entry { int d_type; char d_name[1025]; };
static void g_guest_entry(struct g_dir_entry *entry, VALUE pair) {
  if (RARRAY_LEN(pair) != 2) rb_raise(rb_eArgError, "invalid directory entry");
  VALUE name = rb_ary_entry(pair, 0);
  size_t len = RSTRING_LEN(name);
  if (!len || len >= sizeof(entry->d_name) || memchr(RSTRING_PTR(name), '/', len) ||
      memchr(RSTRING_PTR(name), 0, len))
    rb_raise(rb_eArgError, "invalid basename");
  memcpy(entry->d_name, RSTRING_PTR(name), len);
  entry->d_name[len] = 0;
  entry->d_type = RTEST(rb_ary_entry(pair, 1)) ? DT_DIR : DT_REG;
}
#include <inttypes.h>
#define MAX_CACHEPATH_SIZE 1000
#define MAX_CACHEDIR_SIZE 981
#include "scan.h"
static VALUE g_bs_path(VALUE mod, VALUE dir, VALUE ns, VALUE key) {
  char path[MAX_CACHEPATH_SIZE];
  Check_Type(dir, T_STRING);
  if (!NIL_P(ns)) Check_Type(ns, T_STRING);
  // bs_cache_path uses %s for both components. Supply terminated copies.
  if (RSTRING_LEN(dir) > MAX_CACHEDIR_SIZE || (!NIL_P(ns) && RSTRING_LEN(ns) > MAX_CACHEDIR_SIZE))
    rb_raise(rb_eArgError, "cachedir too long");
  dir = rb_str_new(RSTRING_PTR(dir), RSTRING_LEN(dir));
  if (!NIL_P(ns)) ns = rb_str_new(RSTRING_PTR(ns), RSTRING_LEN(ns));
  bs_cache_path(dir, ns, key, &path);
  return rb_utf8_str_new_cstr(path);
}
void Init_gruby_bootsnap(void) {
  VALUE bootsnap = rb_define_module("Bootsnap");
  VALUE cache = rb_define_module_under(bootsnap, "LoadPathCache");
  VALUE native = rb_define_module_under(cache, "Native");
  rb_define_singleton_method(native, "__native_cache_path", g_bs_path, 3);
  rb_define_singleton_method(native, "__native_scan", bs_rb_scan_dir, 1);
}
