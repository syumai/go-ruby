// Compile console.c with mkmf's original headers. Only register methods
// that use guest IO without acquiring a host terminal descriptor.
#include <ruby.h>
#include <ruby/io.h>
#include <ruby/thread.h>
#include <string.h>
#include <termios.h>
typedef void (*gr_mode_fn)(struct termios *, void *);
void gr_console_modes(gr_mode_fn, gr_mode_fn);
void gr_console_define(const char *, void (*)(void), int);
VALUE gr_console_call(VALUE, const char *, VALUE);
VALUE gr_console_str(const char *);
VALUE gr_console_fmt(const char *, ...);
VALUE gr_console_cat(VALUE, const char *, ...);
int gr_console_integer(VALUE);
int gr_console_integer_p(VALUE);
long gr_console_length(VALUE);
VALUE gr_console_at(VALUE, int);
void gr_console_error(const char *) __attribute__((noreturn));
#undef rb_define_method
#define rb_define_method(m,n,f,a) do { \
 if (!strcmp(#f,"console_set_raw")) gr_console_modes(set_rawmode, set_cookedmode); else \
 if (!strcmp(n,"hide_cursor") || !strcmp(n,"show_cursor") || \
     !strcmp(n,"goto") || !strcmp(n,"goto_column") || \
     !strcmp(n,"erase_line") || !strcmp(n,"erase_screen") || \
     !strcmp(n,"cursor=") || !strcmp(n,"cursor_up") || \
     !strcmp(n,"cursor_down") || !strcmp(n,"cursor_left") || \
     !strcmp(n,"cursor_right") || !strcmp(n,"scroll_forward") || \
     !strcmp(n,"scroll_backward") || !strcmp(n,"clear_screen")) \
   gr_console_define(n, (void (*)(void))f, a); \
} while (0)
#undef rb_define_singleton_method
#define rb_define_singleton_method(...) ((void)0)
#undef RB_EXT_RACTOR_SAFE
#undef rb_define_class_under
#undef rb_define_module_under
#define rb_define_class_under(...) Qnil
#define rb_define_module_under(...) Qnil
#define rb_define_alloc_func(...) ((void)0)
#define rb_undef_method(...) ((void)0)
#define rb_prepend_module(...) ((void)0)
#define rb_define_const(...) ((void)0)
#define rb_const_set(...) ((void)0)
#undef rb_funcall
#define rb_funcall(...) Qnil
#define rb_obj_freeze(v) (v)
#undef rb_intern_const
#define rb_intern_const(s) ((ID)(uintptr_t)(s))
#undef rb_io_write
#define rb_io_write(io,v) gr_console_call(io,"write",v)
#define rb_io_flush(io) gr_console_call(io,"flush",0)
#undef rb_str_new_cstr
#define rb_str_new_cstr gr_console_str
#define rb_sprintf gr_console_fmt
#define rb_str_catf gr_console_cat
#undef NUM2INT
#undef NUM2UINT
#undef INT2FIX
#undef NIL_P
#undef RB_INTEGER_TYPE_P
#define NUM2INT gr_console_integer
#define NUM2UINT gr_console_integer
#define INT2FIX(n) gr_console_number(n)
VALUE gr_console_number(int);
#define NIL_P(v) ((v) == 0)
#define RB_INTEGER_TYPE_P gr_console_integer_p
#define rb_raise(e,fmt,...) gr_console_error("invalid console argument")
#define rb_convert_type(v,t,n,c) gr_console_call(v,c,0)
#undef RARRAY_LEN
#undef RARRAY_AREF
#define RARRAY_LEN gr_console_length
#define RARRAY_AREF gr_console_at
