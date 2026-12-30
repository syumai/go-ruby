// Additional build-time call shapes. Never let guest data choose an ABI
// type independently of the format that the native implementation consumes.
#include <pthread.h>
#include "ffi_joined.h"

enum { GR_FFI_MAX_VALUES = 32, GR_FFI_HANDLES = 8, GR_FFI_JOBS = 2 };

static VALUE gr_ffi_format(gr_ffi_extra fn, const char *p, size_t n) {
  unsigned fixed = fn.kind == 1 ? 2 : 3;
  int32_t tag = 0;
  if (fixed == 3) {
    if (n < 4) gr_ffi_error();
    memcpy(&tag, p, 4);
    p += 4;
    n -= 4;
  }
  // Each format byte consumes exactly one zero-padded eight-byte cell.
  if (n % 9 || n / 9 > GR_FFI_MAX_VALUES) gr_ffi_error();
  unsigned count = n / 9;
  char format[GR_FFI_MAX_VALUES + 1] = {0};
  char *fmt = format;
  int64_t output[GR_FFI_MAX_VALUES] = {0}, *out = output;
  union { uint64_t u; double d; } cells[GR_FFI_MAX_VALUES];
  ffi_type *types[GR_FFI_MAX_VALUES + 3] = {&ffi_type_pointer, &ffi_type_sint32};
  void *args[GR_FFI_MAX_VALUES + 3] = {&out, &tag};
  types[fixed - 1] = &ffi_type_pointer;
  args[fixed - 1] = &fmt;
  for (unsigned i = 0; i < count; ++i) {
    char code = format[i] = p[i];
    if (!code || !strchr(fn.codes, code)) gr_ffi_error();
    ffi_type *type;
    switch (code) {
    case 'c': case 's': case 'i': type = &ffi_type_sint32; break;
    case 'C': case 'S': case 'I': type = &ffi_type_uint32; break;
    case 'l': type = &ffi_type_slong; break;
    case 'L': type = &ffi_type_ulong; break;
    case 'j': type = &ffi_type_sint64; break;
    case 'f': case 'd': type = &ffi_type_double; break;
    default: gr_ffi_error();
    }
    memcpy(&cells[i], p + count + 8 * i, 8);
    types[fixed + i] = type;
    args[fixed + i] = &cells[i];
  }
  ffi_arg result = 0;
  ffi_type *ret = fixed == 2 ? &ffi_type_void : &ffi_type_sint32;
  if (!gr_ffi_invoke(fixed, fixed + count, types, ret, fn.function, args, &result))
    gr_ffi_error();
  VALUE reply = rb_ary_new();
  rb_ary_push(reply, rb_str_new((char *)output, 8 * count));
  rb_ary_push(reply, fixed == 2 ? Qnil : INT2NUM((int32_t)result));
  return reply;
}

// Native calls may wait for another guest task. Workers own their input
// copies and never touch the VM. Join before releasing any native handle.
typedef struct {
  pthread_t thread;
  void *function, *handle;
  int32_t values[GR_FFI_MAX_VALUES + 1];
  unsigned count, id;
  int done, ok;
  ffi_arg result;
} gr_ffi_job;
typedef struct {
  unsigned id, group;
  void *ptr;
  void *release;
  gr_ffi_job jobs[GR_FFI_JOBS];
} gr_ffi_handle;
typedef struct {
  unsigned sequence;
  gr_ffi_handle handles[GR_FFI_HANDLES];
} gr_ffi_pool;

static int gr_ffi_close_handle(gr_ffi_handle *h) {
  ffi_type *types[] = {&ffi_type_pointer};
  void *values[] = {&h->ptr};
  return gr_ffi_invoke(0, 1, types, &ffi_type_void, h->release, values, NULL);
}

static void gr_ffi_cleanup(void *data) {
  gr_ffi_pool *pool = data;
  for (unsigned i = 0; i < GR_FFI_HANDLES; ++i) {
    gr_ffi_handle *h = pool->handles + i;
    if (!h->id) continue;
    for (unsigned j = 0; j < GR_FFI_JOBS; ++j)
      if (h->jobs[j].id) pthread_join(h->jobs[j].thread, NULL);
    gr_ffi_close_handle(h);
  }
}

static void *gr_ffi_run_job(void *data) {
  gr_ffi_job *job = data;
  ffi_type *types[GR_FFI_MAX_VALUES + 2] = {&ffi_type_pointer};
  void *args[GR_FFI_MAX_VALUES + 2] = {&job->handle};
  char c = (char)job->values[0];
  for (unsigned i = 0; i < job->count; ++i) {
    types[i+1] = &ffi_type_sint32;
    args[i+1] = job->values + i;
  }
  if (job->count == 1) {
    types[1] = &ffi_type_schar;
    args[1] = &c;
  }
  job->ok = gr_ffi_invoke(job->count == 1 ? 0 : 2, job->count + 1,
                          types, &ffi_type_schar, job->function, args, &job->result);
  __atomic_store_n(&job->done, 1, __ATOMIC_RELEASE);
  return NULL;
}

// A variadic string argument followed by an owned {char *, int} result.
// Copy and free it before any Ruby allocation that could unwind this frame.
static VALUE gr_ffi_string_record(gr_ffi_extra fn, const char *p, size_t n) {
  if (n < 4 || n > 4099 || memchr(p + 4, 0, n - 4)) gr_ffi_error();
  int32_t len;
  memcpy(&len, p, 4);
  if (len < 0 || (size_t)len != n - 4) gr_ffi_error();
  char input[4096] = {0}, output[4096], *str = input;
  memcpy(input, p + 4, len);
  ffi_type *args[] = {&ffi_type_sint32, &ffi_type_pointer};
  ffi_type *fields[] = {&ffi_type_pointer, &ffi_type_sint32, NULL};
  ffi_type type = {0, 0, FFI_TYPE_STRUCT, fields};
  void *values[] = {&len, &str};
  gr_ffi_owned_string result = {0};
  if (!gr_ffi_invoke(1, 2, args, &type, fn.function, values, &result)) gr_ffi_error();
  if (!result.bytes) gr_ffi_error();
  size_t count = strnlen(result.bytes, sizeof(output));
  memcpy(output, result.bytes, count);
  free(result.bytes);
  if (count == sizeof(output)) gr_ffi_error();
  VALUE reply = rb_ary_new();
  rb_ary_push(reply, rb_str_new(output, count));
  rb_ary_push(reply, INT2NUM(result.len));
  return reply;
}

static VALUE g_ffi_extra(VALUE self, VALUE id, VALUE data) {
  Check_Type(data, T_STRING);
  if (!RB_INTEGER_TYPE_P(id) || !NUM2ULL(id) ||
      NUM2ULL(id) >= sizeof(gr_ffi_extras) / sizeof(gr_ffi_extras[0])) gr_ffi_error();
  gr_ffi_extra fn = gr_ffi_extras[NUM2ULL(id)];
  const char *p = RSTRING_PTR(data);
  size_t n = RSTRING_LEN(data);
  if (fn.kind == 10) return gr_ffi_string_record(fn, p, n);
  if (fn.kind >= 7) return gr_ffi_joined(fn, p, n);
  if (fn.kind <= 2) return gr_ffi_format(fn, p, n);
  gr_ffi_pool *pool = gruby_vm_data(sizeof(gr_ffi_pool), gr_ffi_cleanup);
  if (fn.kind == 3) {
    if (n || pool->sequence == INT_MAX) gr_ffi_error();
    for (unsigned i = 0; i < GR_FFI_HANDLES; ++i) {
      gr_ffi_handle *h = pool->handles + i;
      if (h->id) continue;
      if (!gr_ffi_invoke(0, 0, NULL, &ffi_type_pointer, fn.function, NULL, &h->ptr))
        gr_ffi_error();
      if (!h->ptr) return INT2NUM(0);
      h->group = fn.group;
      h->release = gr_ffi_extras[fn.group + 1].function;
      h->id = ++pool->sequence;
      return INT2NUM(h->id);
    }
    gr_ffi_error();
  }
  unsigned token;
  if (n < 4) gr_ffi_error();
  memcpy(&token, p, 4);
  gr_ffi_handle *h = NULL;
  for (unsigned i = 0; i < GR_FFI_HANDLES; ++i)
    if (token && pool->handles[i].id == token && pool->handles[i].group == fn.group)
      h = pool->handles + i;
  if (!h) gr_ffi_error();
  if (fn.kind == 4) {
    if (n != 4) gr_ffi_error();
    for (unsigned j = 0; j < GR_FFI_JOBS; ++j)
      if (h->jobs[j].id) gr_ffi_error();
    if (!gr_ffi_close_handle(h)) gr_ffi_error();
    memset(h, 0, sizeof(*h));
    return Qnil;
  }
  if (n < 8 || n % 4) gr_ffi_error();
  unsigned ticket;
  memcpy(&ticket, p + 4, 4);
  for (unsigned j = 0; j < GR_FFI_JOBS; ++j) {
    gr_ffi_job *job = h->jobs + j;
    if (job->id != ticket) continue;
    if (ticket) {
      if (n != 8 || fn.function != job->function) gr_ffi_error();
      if (!__atomic_load_n(&job->done, __ATOMIC_ACQUIRE)) return Qnil;
      pthread_join(job->thread, NULL);
      job->id = 0;
      if (!job->ok) gr_ffi_error();
      return INT2NUM((signed char)job->result);
    }
    n -= 8;
    if (n > sizeof(job->values) || (fn.kind == 5 ? n != 4 : n < 8) ||
        pool->sequence == INT_MAX) gr_ffi_error();
    memcpy(job->values, p + 8, n);
    job->count = n / 4;
    if (fn.kind == 6) {
      if (job->values[job->count - 1]) gr_ffi_error();
      int64_t sum = 0;
      for (unsigned k = 1; k < job->count; ++k) {
        sum += job->values[k];
        if (sum < INT_MIN || sum > INT_MAX) gr_ffi_error();
      }
    }
    job->handle = h->ptr;
    job->function = fn.function;
    job->done = 0;
    if (pthread_create(&job->thread, NULL, gr_ffi_run_job, job)) gr_ffi_error();
    job->id = ++pool->sequence;
    return INT2NUM(job->id);
  }
  gr_ffi_error();
}
