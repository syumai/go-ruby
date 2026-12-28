#ifndef GRUBY_ENCODING_H
#define GRUBY_ENCODING_H
#include <ruby.h>
// The guest supplies ASCII-compatible strings and restores the encoding.
#define T_STRING 's'
#define RB_TYPE_P(v,t) ((v) && (v)->type == (t))
#define rb_enc_str_asciicompat_p(v) (g_string(v) != NULL)
#define rb_enc_str_new(p,n,enc) rb_str_new(p,n)
#define rb_strlen_lit(s) (sizeof(s)-1)
#define rb_intern(s) (s)
#define ruby_malloc_size_overflow(n,m) g_fail()
#define UNREACHABLE_RETURN(x) do {g_fail(); return Qnil;} while (0)
#define ALLOCV_N(type,v,n) ((type *)g_temp_buffer((n)*sizeof(type)))
#define ALLOCV_END(v) ((void)0)
static inline void *g_temp_buffer(size_t n) {
  static unsigned char buffer[6*65536];
  if (n > sizeof(buffer)) g_fail();
  return buffer;
}
// Unsupported conversions and callbacks must never use host libruby.
#define rb_convert_type(...) (g_fail(), Qnil)
#define rb_funcall(...) (g_fail(), Qnil)
// String instance methods use UTF-8 codepoints. Reject malformed input
// before returning a length to the caller.
typedef int rb_encoding;
#define ENCODING_GET(s) 0
#define rb_enc_from_index(i) ((rb_encoding *)0)
static inline unsigned rb_enc_codepoint_len(const char *s, const char *end,
                                           int *length, rb_encoding *enc) {
  (void)enc;
  if (s >= end) g_fail();
  unsigned c = (unsigned char)*s;
  int n = c < 128 ? 1 : c < 194 ? 0 : c < 224 ? 2 : c < 240 ? 3 : c < 245 ? 4 : 0;
  if (!n || end - s < n) g_fail();
  if (n > 1) c &= (1u << (7-n)) - 1;
  for (int i=1; i<n; ++i) {
    if ((s[i] & 192) != 128) g_fail();
    c = c * 64 + (s[i] & 63);
  }
  if ((n==3 && c<2048) || (n==4 && c<65536) ||
      (c>=0xd800 && c<=0xdfff) || c>0x10ffff) g_fail();
  *length=n;
  return c;
}
static inline int rb_isspace(unsigned c) { return c == 32 || (c >= 9 && c <= 13); }
#endif
