// No real file descriptors are visible to nio4r. The ByteBuffer translation
// unit uses a guest byte span or a validated write count in place of an FD.
#include <unistd.h>
#include <errno.h>
typedef VALUE rb_io_t;
#define GetOpenFile(io, ptr) ((ptr) = &(io))
#define rb_io_set_nonblock(ptr) ((void)(ptr))
#define rb_io_descriptor(io) (g_fail(), -1)
#define rb_sys_fail(name) rb_raise(rb_eRuntimeError, "%s", name)
#define rb_eIOError rb_define_class("IOError", rb_cObject)
#define rb_eEOFError rb_define_class("EOFError", rb_cObject)
#define xrealloc realloc
#define rb_gc_mark(v) ((void)(v))
#define rb_thread_current() (g_fail(), Qnil)
#define rb_ensure(...) (g_fail(), Qnil)
#define rb_ary_includes(...) (g_fail(), Qnil)
#define rb_class_new_instance(...) (g_fail(), Qnil)
#define rb_convert_type(...) (g_fail(), Qnil)
#define CLASS_OF(obj) Qnil
#define rb_include_module(...) ((void)0)
#define SIZET2NUM ULONG2NUM
// Selector and Monitor keep their guest implementations. Only backend
// discovery is safe without a host descriptor or a native event loop.
#ifndef GRUBY_NIO_BUFFER
#define SYM2ID(obj) (g_fail(), (ID)0)
#define TypedData_Wrap_Struct(...) (g_fail(), Qnil)
#define rb_ivar_get(...) (g_fail(), Qnil)
#define rb_ivar_set(...) (g_fail(), Qnil)
#undef rb_define_method
#undef rb_define_alloc_func
#define rb_define_method(...) ((void)0)
#define rb_define_alloc_func(...) ((void)0)
#undef rb_define_singleton_method
#define rb_define_singleton_method(m,n,f,a) g_define(m, "__native_" n, (g_func)(f), a, 0)
#else
#include <gruby/nio4r.h>
#endif
