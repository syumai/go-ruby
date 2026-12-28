#include <ruby.h>
gruby_state gruby_sdk_state = {0};
extern void GRUBY_INIT(void);

// The host reads the table once, then calls methods by validated index.
static int dispatch(int index, unsigned char *in, int n, unsigned char *out,
                    int cap) {
  static int ready;
  static size_t start, values;
  if (setjmp(gruby_sdk_state.trap)) return -1;
  if (index < 0) {
    if (!ready) {
      gruby_sdk_state.offset = gruby_sdk_state.count = gruby_sdk_state.method_count = 0;
      Qtrue->type = 't';
      Qfalse->type = 'f';
      GRUBY_INIT();
      values = gruby_sdk_state.count;
      start = gruby_sdk_state.offset;
      ready = 1;
    }
    if (gruby_sdk_state.method_count < 1 || gruby_sdk_state.method_count > 128)
      return -1;
    int used = 0;
    for (int i = 0; i < gruby_sdk_state.method_count; i++) {
      g_method m = gruby_sdk_state.methods[i];
      if (!m.owner->ptr || !m.fn || m.arity < 0 || m.arity > 4)
        return -1;
      size_t owner_len = strlen(m.owner->ptr), name_len = strlen(m.name);
      if (owner_len > 255 || name_len > 255 ||
          owner_len + name_len + 4 > (size_t)(cap - used))
        return -1;
      memcpy(out + used, m.owner->ptr, owner_len);
      used += owner_len;
      out[used++] = m.both == 2 ? '@' : m.both ? '#' : '.';
      memcpy(out + used, m.name, name_len);
      used += name_len;
      out[used++] = '/';
      out[used++] = '0' + m.arity;
      out[used++] = 0;
    }
    return used;
  }
  if (!ready || index >= gruby_sdk_state.method_count || gruby_sdk_state.method_count > 128 || cap < 9)
    return -1;
  gruby_sdk_state.offset = start;
  gruby_sdk_state.count = values;
  g_method m = gruby_sdk_state.methods[index];
  VALUE argv[5];
  int instance = m.both == 2;
  for (int i = 0; i < m.arity + instance; i++) {
    if (n < 6)
      return -1;
    uint32_t len;
    memcpy(&len, in + 1, 4);
    if (len > (uint32_t)(n - 6) || in[5 + len])
      return -1;
    const char *data = (const char *)in + 5;
    switch (in[0]) {
    case 's': argv[i] = rb_str_new(data, len); break;
    case 'i': argv[i] = g_num(strtoll(data, NULL, 10)); break;
    case 'n': argv[i] = Qnil; break;
    case 'f': argv[i] = Qfalse; break;
    case 't': argv[i] = Qtrue; break;
    default: return -1;
    }
    in += 6 + len;
    n -= 6 + len;
  }
  if (n)
    return -1;
  VALUE self = instance ? argv[0] : m.owner;
  VALUE *a = argv + instance;
  VALUE r;
  switch (m.arity) {
  case 0:
    r = ((VALUE (*)(VALUE))m.fn)(self);
    break;
  case 1:
    r = ((VALUE (*)(VALUE, VALUE))m.fn)(self, a[0]);
    break;
  case 2:
    r = ((VALUE (*)(VALUE, VALUE, VALUE))m.fn)(self, a[0], a[1]);
    break;
  case 3:
    r = ((VALUE (*)(VALUE, VALUE, VALUE, VALUE))m.fn)(self, a[0], a[1],
                                                      a[2]);
    break;
  case 4:
    r = ((VALUE (*)(VALUE, VALUE, VALUE, VALUE, VALUE))m.fn)(self, a[0],
                                                             a[1], a[2], a[3]);
    break;
  default:
    return -1;
  }
  if (!r) {out[0] = 'n'; return 1;}
  for (int i = 0; i < m.arity + instance; ++i) {
    if (r == argv[i] && r->type == 's') {
      out[0] = 'a';
      out[1] = i;
      return 2;
    }
  }
  out[0] = r->type;
  if (r->type == 'i') {
    memcpy(out + 1, &r->number, 8);
    return 9;
  }
  if (r->type != 's')
    return 1;
  if (r->len >= (size_t)cap)
    return -1;
  memcpy(out + 1, r->ptr, r->len);
  return 1 + r->len;
}
__attribute__((visibility("default"))) int
GRUBY_ENTRY(int i, unsigned char *in, int n, unsigned char *out, int cap) {
  return dispatch(i, in, n, out, cap);
}
