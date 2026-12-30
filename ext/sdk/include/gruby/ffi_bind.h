// Fixed library symbols, argument types and writable bounds come exclusively
// from the trusted build. Never interpret a guest integer as an address.
#include <errno.h>
#include <float.h>
#include <stdio.h>
#include <stdlib.h>

// Never expose ABI-specific long double padding to the guest. The wire
// format has room for round-tripping binary128 decimal significands.
static VALUE gr_ffi_ld_encode(long double value) {
  char text[64] = {0};
  int n = snprintf(text, sizeof(text), "%.*Lg", DECIMAL_DIG, value);
  if (n < 1 || n >= (int)sizeof(text)) gr_ffi_error();
  return rb_str_new(text, sizeof(text));
}

static long double gr_ffi_ld_decode(const char *text, size_t size) {
  if (size != 64 || text[63]) gr_ffi_error();
  char *end;
  long double result = strtold(text, &end);
  if (end == text || *end) gr_ffi_error();
  return result;
}

typedef struct {
  void *function;
  unsigned count, output, bools;
  ffi_type *result, *args[5];
  unsigned refs[6]; // width of a copied result followed by up to five inputs
  unsigned strings, buffers, has_length, string_result;
  unsigned extended;
  unsigned fixed, output_index, interior;
  uint64_t result_padding, output_padding;
  unsigned nullable, tokens;
  void *callback;
  unsigned callback_index, callback_field;
  void *second_callback;
  unsigned second_index;
} gr_ffi_binding;
// Each resumable call has its own worker, including reentrant calls.
static _Thread_local VALUE g_ffi_receiver;
typedef struct {
  void *function;
  unsigned kind, group;
  const char *codes;
} gr_ffi_extra;
typedef struct { char *bytes; int len; } gr_ffi_owned_string;
// Opaque references cross the ABI only as null or a single marker.
// No guest address becomes a native pointer, or vice versa.
static _Thread_local char gr_ffi_marker;
static VALUE gr_ffi_token(const void *ptr) {
  if (ptr && ptr != &gr_ffi_marker) gr_ffi_error();
  return rb_str_new(ptr ? "\1" : "\0", 1);
}
static void gr_ffi_clear_padding(void *, uint64_t);
#include "ffi_bindings.h"

static void gr_ffi_clear_padding(void *data, uint64_t padding) {
  for (unsigned i = 0; padding; ++i, padding >>= 1)
    if (padding & 1) ((unsigned char *)data)[i] = 0;
}
int gr_ffi_invoke(unsigned, unsigned, ffi_type **, ffi_type *, void *, void **, void *);

static VALUE g_ffi_apply(VALUE id, VALUE data, VALUE receiver) {
  if (!RB_INTEGER_TYPE_P(id) ||
      NUM2ULL(id) >= sizeof(gr_ffi_bindings) / sizeof(gr_ffi_bindings[0]))
    rb_raise(rb_eArgError, "invalid binding");
  Check_Type(data, T_STRING);
  gr_ffi_binding binding = gr_ffi_bindings[NUM2ULL(id)];
  if (!binding.function || (!binding.nullable && !!binding.callback != !!receiver))
    rb_raise(rb_eArgError, "wrong FFI invocation method");
  union cell { long double extended; ffi_arg word; uint64_t bits; double real; void *ptr; uint64_t record[8]; };
  union cell args[5] = {0}, result = {0};
  void *values[5], *table[8] = {0};
  uint64_t records[5][8] = {0};
  int64_t out[512] = {0};
  char strings[5][4096];
  size_t limit = SIZE_MAX;
  size_t offset = 0, length = RSTRING_LEN(data);
  for (unsigned i = 0; i < binding.count; ++i) {
    ffi_type *type = binding.args[i];
    values[i] = &args[i];
    if (binding.extended & (2u << i)) {
      if (length - offset < 64) gr_ffi_error();
      args[i].extended = gr_ffi_ld_decode(RSTRING_PTR(data) + offset, 64);
      offset += 64;
    } else if (binding.second_callback && i == binding.second_index) {
      args[i].ptr = binding.second_callback;
    } else if (binding.callback && i == binding.callback_index) {
      if (binding.callback_field) {
        table[binding.callback_field - 1] = binding.callback;
        args[i].ptr = table;
      } else {
        args[i].ptr = receiver ? binding.callback : NULL;
      }
    } else if ((binding.strings | binding.buffers) & (1u << i)) {
      uint16_t len;
      if (length - offset < sizeof(len))
        rb_raise(rb_eArgError, "missing FFI buffer size");
      memcpy(&len, RSTRING_PTR(data) + offset, sizeof(len));
      offset += sizeof(len);
      int string = binding.strings & (1u << i);
      if (string && len == UINT16_MAX && !binding.has_length) {
        args[i].ptr = NULL;
        continue;
      }
      if (len >= sizeof(strings[i]) || len > length - offset ||
          (string && memchr(RSTRING_PTR(data) + offset, 0, len)))
        rb_raise(rb_eArgError, "invalid FFI buffer");
      memcpy(strings[i], RSTRING_PTR(data) + offset, len);
      strings[i][len] = 0;
      args[i].ptr = strings[i];
      offset += len;
      size_t available = len + (string != 0);
      if (available < limit) limit = available;
    } else if (binding.tokens & (2u << i)) {
      if (offset == length) gr_ffi_error();
      args[i].ptr = RSTRING_PTR(data)[offset++] ? &gr_ffi_marker : NULL;
    } else if (type == &ffi_type_pointer) {
      size_t width = binding.refs[i + 1];
      if (width) {
        if (width > sizeof(records[i]) || width > length - offset)
          rb_raise(rb_eArgError, "invalid FFI record");
        memcpy(records[i], RSTRING_PTR(data) + offset, width);
        args[i].ptr = records[i];
        offset += width;
      } else {
        args[i].ptr = out;
      }
    } else {
      if (type->size > sizeof(args[i]) || type->size > length - offset)
        rb_raise(rb_eArgError, "invalid FFI input");
      if ((binding.bools & (1u << i)) && (unsigned char)RSTRING_PTR(data)[offset] > 1)
        rb_raise(rb_eArgError, "invalid boolean");
      memcpy(&args[i], RSTRING_PTR(data) + offset, type->size);
      offset += type->size;
    }
  }
  if (offset != length || binding.output > sizeof(out) || binding.result->size > sizeof(result))
    rb_raise(rb_eArgError, "invalid FFI call");
  if (binding.has_length && args[binding.count - 1].word > limit)
    rb_raise(rb_eArgError, "length exceeds FFI input");
  int saved = errno;
  errno = 0;
  g_ffi_receiver = receiver;
  int ok = gr_ffi_invoke(binding.fixed, binding.count, binding.args, binding.result,
                         binding.function, values, &result);
  g_ffi_receiver = NULL;
  int error = errno;
  errno = saved;
  if (!ok)
    rb_raise(rb_eArgError, "invalid FFI call");
  // Snapshot borrowed results before any SDK allocation. The manifest
  // promises readable, pointer-free static storage of this exact width.
  if (binding.refs[0]) {
    if (!result.ptr || binding.refs[0] > sizeof(out))
      rb_raise(rb_eArgError, "invalid FFI record result");
    memcpy(out, result.ptr, binding.refs[0]);
    binding.output = binding.refs[0];
  }
  if (binding.string_result && result.ptr) {
    size_t n = strnlen(result.ptr, sizeof(out));
    if (n == sizeof(out)) rb_raise(rb_eArgError, "oversized FFI string");
    memcpy(out, result.ptr, n);
    binding.output = n;
  }
  // Padding may contain indeterminate bytes on native return.
  gr_ffi_clear_padding(binding.refs[0] ? (void *)out : (void *)&result, binding.result_padding);
  VALUE reply = rb_ary_new();
  VALUE bytes = Qnil;
  if (binding.tokens & 1) {
    bytes = gr_ffi_token(result.ptr);
  } else if (binding.interior) {
    uintptr_t displacement = (uintptr_t)result.ptr - (uintptr_t)records[0];
    if (displacement >= binding.refs[1]) gr_ffi_error();
    bytes = INT2NUM(displacement);
  } else if (binding.extended & 1) {
    bytes = gr_ffi_ld_encode(result.extended);
  } else if (binding.string_result) {
    if (result.ptr) bytes = rb_str_new((char *)out, binding.output);
  } else if (binding.result == &ffi_type_pointer && !binding.refs[0]) {
    // An explicit echo binding can only confirm the guest's own opaque
    // integer token. Never copy an unrecognized native address back.
    if ((uintptr_t)result.ptr != args[0].bits)
      rb_raise(rb_eArgError, "unexpected pointer identity");
    bytes = data;
  } else if (binding.output)
    bytes = rb_str_new((char *)out, binding.output);
  else if (binding.result != &ffi_type_void)
    bytes = rb_str_new((char *)&result, binding.result->size);
  rb_ary_push(reply, bytes);
  rb_ary_push(reply, INT2NUM(error));
  if (binding.output_index) {
    unsigned k = binding.output_index;
    gr_ffi_clear_padding(records[k-1], binding.output_padding);
    rb_ary_push(reply, rb_str_new((char *)records[k-1], binding.refs[k]));
  }
  return reply;
}

static VALUE g_ffi_bound(VALUE self, VALUE id, VALUE data) {
  return g_ffi_apply(id, data, NULL);
}

static VALUE g_ffi_callback(VALUE self, VALUE id, VALUE data, VALUE receiver) {
  if (!gruby_sdk_state.callback || NIL_P(receiver))
    rb_raise(rb_eArgError, "missing FFI callback");
  return g_ffi_apply(id, data, receiver);
}
#include "ffi_variadic.h"
