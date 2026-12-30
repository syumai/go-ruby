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
#include "scan.h"
void Init_gruby_bootsnap(void) {
  VALUE bootsnap = rb_define_module("Bootsnap");
  VALUE cache = rb_define_module_under(bootsnap, "LoadPathCache");
  VALUE native = rb_define_module_under(cache, "Native");
  rb_define_singleton_method(native, "__native_scan", bs_rb_scan_dir, 1);
}
