// The host reads the table once, then calls methods by validated index.
static int dispatch(int index, unsigned char *in, int n, unsigned char *out,
                    int cap) {
  static int ready;
  static size_t start;
  if (index < 0) {
    if (!ready) {
      GRUBY_INIT();
      start = g_offset;
      ready = 1;
    }
    if (g_count < 1 || g_count > 128)
      return -1;
    int used = 0;
    for (int i = 0; i < g_count; i++) {
      g_method m = g_table[i];
      if (!m.owner.ptr || !m.fn || m.arity < 0 || m.arity > 4)
        return -1;
      size_t owner_len = strlen(m.owner.ptr), name_len = strlen(m.name);
      if (owner_len > 255 || name_len > 255 ||
          owner_len + name_len + 4 > (size_t)(cap - used))
        return -1;
      memcpy(out + used, m.owner.ptr, owner_len);
      used += owner_len;
      out[used++] = m.both ? '#' : '.';
      memcpy(out + used, m.name, name_len);
      used += name_len;
      out[used++] = '/';
      out[used++] = '0' + m.arity;
      out[used++] = 0;
    }
    return used;
  }
  if (!ready || index >= g_count || g_count > 128 || cap < 1)
    return -1;
  g_offset = start;
  g_method m = g_table[index];
  VALUE a[4];
  for (int i = 0; i < m.arity; i++) {
    if (n < 6)
      return -1;
    uint32_t len;
    memcpy(&len, in + 1, 4);
    if (len > (uint32_t)(n - 6) || in[5 + len])
      return -1;
    const char *data = (const char *)in + 5;
    a[i] = (VALUE){in[0], data, len, 0};
    if (in[0] == 'i')
      a[i].number = strtoll(data, NULL, 10);
    in += 6 + len;
    n -= 6 + len;
  }
  if (n)
    return -1;
  VALUE r;
  switch (m.arity) {
  case 0:
    r = ((VALUE (*)(VALUE))m.fn)(m.owner);
    break;
  case 1:
    r = ((VALUE (*)(VALUE, VALUE))m.fn)(m.owner, a[0]);
    break;
  case 2:
    r = ((VALUE (*)(VALUE, VALUE, VALUE))m.fn)(m.owner, a[0], a[1]);
    break;
  case 3:
    r = ((VALUE (*)(VALUE, VALUE, VALUE, VALUE))m.fn)(m.owner, a[0], a[1],
                                                      a[2]);
    break;
  case 4:
    r = ((VALUE (*)(VALUE, VALUE, VALUE, VALUE, VALUE))m.fn)(m.owner, a[0],
                                                             a[1], a[2], a[3]);
    break;
  default:
    return -1;
  }
  out[0] = r.type;
  if (r.type == 'i') {
    memcpy(out + 1, &r.number, 8);
    return 9;
  }
  if (r.type != 's')
    return 1;
  if (r.len >= (size_t)cap)
    return -1;
  memcpy(out + 1, r.ptr, r.len);
  return 1 + r.len;
}
#ifdef __wasm__
static unsigned char input[65536], output[65536];
unsigned char *ginput(void) { return input; }
unsigned char *goutput(void) { return output; }
int ginvoke(int i, int n) {
  return n < 0 || n > 65536 ? -1 : dispatch(i, input, n, output, sizeof output);
}
#else
__attribute__((visibility("default"))) int
GRUBY_ENTRY(int i, unsigned char *in, int n, unsigned char *out, int cap) {
  return dispatch(i, in, n, out, cap);
}
#endif
