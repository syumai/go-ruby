#include "mri.h"
#include "buffer.h"
#define rb_define_singleton_method(...) ((void)0)
#define rb_struct_define(...) Qnil
#define rb_utf8_encindex() 1
#define rb_usascii_encindex() 2
#define rb_ascii8bit_encindex() 0
#define rb_raise(...) gr_mp_error()
void gr_mp_error(void) __attribute__((noreturn));
#ifdef GRUBY_PACK
// msgpack_packer_write_value walks the guest graph. Its only storage is
// the fixed output chunk lent to Packer#write for this one dispatch.
char gr_mp_tag(VALUE);
long gr_mp_len(VALUE);
int gr_mp_binary(VALUE);
long gr_mp_long(VALUE);
unsigned long long gr_mp_u64(VALUE);
double gr_mp_double(VALUE);
VALUE gr_mp_item(VALUE,long);
void gr_mp_each(VALUE,int (*)(VALUE,VALUE,VALUE),VALUE);
void gr_mp_copy(VALUE,char *);
static inline int gr_mp_type(VALUE v) {
  switch (gr_mp_tag(v)) {
    case 'n': return T_NIL;
    case 't': return T_TRUE;
    case 'f': return T_FALSE;
    case 'i': return T_FIXNUM;
    case 'U': return T_BIGNUM;
    case 'd': return T_FLOAT;
    case 's': return T_STRING;
    case 'Y': return T_SYMBOL;
    case 'A': return T_ARRAY;
    case 'H': return T_HASH;
    default: gr_mp_error();
  }
}
#undef rb_type
#define rb_type gr_mp_type
#define rb_class_of(v) Qnil
#undef rb_cArray
#undef rb_cHash
#undef rb_cString
#define rb_cArray Qnil
#define rb_cHash Qnil
#define rb_cString Qnil
#undef RHASH_SIZE
#undef RARRAY_LEN
#undef RSTRING_LEN
#undef FIX2LONG
#define RHASH_SIZE gr_mp_len
#define RARRAY_LEN gr_mp_len
#define RSTRING_LEN gr_mp_len
#define rb_ary_entry gr_mp_item
#define rb_hash_foreach gr_mp_each
#define FIX2LONG gr_mp_long
#define rb_big2ull gr_mp_u64
#define rb_num2dbl gr_mp_double
#undef RBIGNUM_POSITIVE_P
#define RBIGNUM_POSITIVE_P(v) 1
#define rb_absint_size(v,bits) ((size_t)8)
#define rb_sym2str(v) (v)
#undef ENCODING_GET_INLINED
#define ENCODING_GET_INLINED(v) (gr_mp_binary(v) ? 0 : 1)
#undef ENC_CODERANGE_ASCIIONLY
#define ENC_CODERANGE_ASCIIONLY(v) 0
#define rb_enc_from_encoding(...) (gr_mp_error(),Qnil)
#define rb_str_encode(...) (gr_mp_error(), Qnil)
#undef rb_funcall
#define rb_funcall(...) (gr_mp_error(), Qnil)
#define rb_proc_call_with_block(...) (gr_mp_error(), Qnil)
#define msgpack_buffer_ensure_writable(b,n) do { \
  if (msgpack_buffer_writable_size(b) < (size_t)(n)) gr_mp_error(); \
} while (0)
static inline void gr_mp_append(msgpack_buffer_t *b, VALUE v) {
  long n = gr_mp_len(v);
  msgpack_buffer_ensure_writable(b,n);
  gr_mp_copy(v,b->tail.last);
  b->tail.last += n;
}
#define msgpack_buffer_append_string gr_mp_append
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(v,type,t,p) ((p) = (type *)(v))
#include "packer.h"
#ifdef GRUBY_PACK_CLASS
static VALUE Packer_write(VALUE, VALUE);
static size_t gr_mp_run(VALUE value, char *out, size_t size) {
  msgpack_packer_t packer = {0};
  packer.buffer.tail.first = packer.buffer.tail.last = out;
  packer.buffer.tail_buffer_end = out + size;
  Packer_write((VALUE)&packer, value);
  return (size_t)(packer.buffer.tail.last - out);
}
void gr_mp_register(size_t (*)(VALUE, char *, size_t));
#undef rb_define_method
#define rb_define_method(m,n,f,a) do { \
  if (!strcmp(n, "write")) gr_mp_register(gr_mp_run); \
} while (0)
#endif
#endif
#define rb_undef_alloc_func(...) ((void)0)
#ifdef GRUBY_PACK
// The Ruby loader only selects this path for the default empty registry.
#define msgpack_packer_ext_registry_lookup(...) Qnil
#endif
#ifdef GRUBY_RMEM
// The two upstream buffer pools are initialized once per module.
#include "rmem.h"
static unsigned char g_mp_pools[2][MSGPACK_RMEM_PAGE_SIZE * 32];
static unsigned g_mp_pool_count;
static void *gr_mp_pool(size_t n) {
  if (g_mp_pool_count >= 2 || n != sizeof(g_mp_pools[0])) gr_mp_error();
  return g_mp_pools[g_mp_pool_count++];
}
#undef xmalloc
#define xmalloc gr_mp_pool
#endif
