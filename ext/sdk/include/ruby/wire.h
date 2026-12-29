// Bounded little-endian records. References refer only to arguments of this
// call, never raw addresses supplied by the guest.
static uint32_t g_word(const unsigned char *p) {
  uint32_t n;
  memcpy(&n, p, 4);
  return n;
}
static VALUE g_decode(unsigned char **cursor, int *remaining, int depth) {
  unsigned char *in = *cursor;
  if (*remaining < 6 || depth > 16)
    g_fail();
  uint32_t len;
  memcpy(&len, in + 1, 4);
  if (len > (uint32_t)(*remaining - 6) || in[5 + len])
    g_fail();
  *cursor += len + 6;
  *remaining -= len + 6;
  unsigned char *data = in + 5;
  if (in[0] == 'r') {
    uint32_t id;
    if (len != 4)
      g_fail();
    memcpy(&id, data, 4);
    if (id >= (uint32_t)gruby_sdk_state.nrefs)
      g_fail();
    return gruby_sdk_state.refs[id];
  }
  VALUE v;
  switch (in[0]) {
  case 'A':
  case 'H': {
    uint32_t size;
    if (len < 4)
      g_fail();
    memcpy(&size, data, 4);
    if (size > 4096 || (in[0] == 'H' && size % 2))
      g_fail();
    int left = len - 4;
    data += 4;
    v = rb_ary_new2(size);
    v->type = in[0];
    for (uint32_t i = 0; i < size; i++)
      rb_ary_push(v, g_decode(&data, &left, depth + 1));
    if (left)
      g_fail();
    break;
  }
  case 'T':
  case 'S': {
    if (len != 4 || g_word(data) >= g_word(gruby_sdk_state.frame + 28))
      g_fail();
    unsigned char *ref = gruby_sdk_state.frame + 32 + 12 * g_word(data);
    uint32_t offset = g_word(ref), size = g_word(ref + 4);
    if ((uint64_t)offset + size >= gruby_sdk_state.memory_size)
      g_fail();
    v = g_value_new('s');
    v->borrowed = true;
    v->frozen = g_word(ref + 8) != 0;
    v->ptr = (char *)gruby_memory_at(offset, size);
    v->len = v->capacity = size;
    v->encoding = in[0] == 'T' ? 'u' : 's';
    break;
  }
  case 'i':
    v = g_num(strtoll((char *)data, NULL, 10));
    break;
  case 'U':
    v = ULL2NUM(strtoull((char *)data, NULL, 10));
    break;
  case 'd':
    if (len != 8)
      g_fail();
    v = g_value_new('d');
    memcpy(&v->real, data, 8);
    break;
  case 'n':
    v = Qnil;
    break;
  case 'f':
    v = Qfalse;
    break;
  case 't':
    v = Qtrue;
    break;
  case 'o':
    v = g_value_new('o');
    break;
  default:
    g_fail();
  }
  if (gruby_sdk_state.nrefs >= 4096)
    g_fail();
  gruby_sdk_state.refs[gruby_sdk_state.nrefs++] = v;
  return v;
}

static int g_encode(VALUE v, unsigned char *out, int cap, int depth) {
  if (cap < 1 || depth > 16)
    g_fail();
  out[0] = TYPE(v);
  switch (out[0]) {
  case 'i':
  case 'U':
  case 'd':
    if (cap < 9)
      g_fail();
    if (v->type == 'd')
      memcpy(out + 1, &v->real, 8);
    else
      memcpy(out + 1, &v->number, 8);
    return 9;
  case 's':
    if (v->len >= (size_t)cap)
      g_fail();
    if (v->encoding == 'u')
      out[0] = 'u';
    memcpy(out + 1, v->ptr, v->len);
    return 1 + v->len;
  case 'A': {
    int used = 1;
    for (size_t i = 0; i < v->len; i++) {
      if (cap - used < 5)
        g_fail();
      uint32_t len =
          g_encode(v->items[i], out + used + 4, cap - used - 4, depth + 1);
      memcpy(out + used, &len, 4);
      used += len + 4;
    }
    return used;
  }
  case 't':
  case 'f':
  case 'n':
    return 1;
  default:
    g_fail();
  }
}
