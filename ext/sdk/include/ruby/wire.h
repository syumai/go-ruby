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
  case 'Q':
  case 'q':
  case 'p':
  case 'P':
  case 'w':
  case 'W':
  case 'k':
  case 'l':
  case 'K':
  case 'L':
  case 'a':
  case 'h':
  case 'A':
  case 'H': {
    char kind = in[0] & ~32;
    bool packed = kind == 'P' || kind == 'W';
    if (len < 4 || (packed && (depth >= 16 || len % 4)))
      g_fail();
    uint32_t size = packed ? len / 4 : g_word(data);
    bool identity = kind == 'Q';
    bool graph = packed || identity || kind == 'K' || kind == 'L';
    if (graph)
      kind = identity || kind == 'K' || kind == 'W' ? 'H' : 'A';
    if (size > 4096 || (kind == 'H' && size % 2))
      g_fail();
    int left = packed ? len : len - 4;
    if (!packed)
      data += 4;
    v = rb_ary_new2(size);
    v->type = kind;
    v->identity = identity;
    if (graph) {
      if (gruby_sdk_state.nrefs >= 4096)
        g_fail();
      v->ref = gruby_sdk_state.nrefs + 1;
      gruby_sdk_state.refs[gruby_sdk_state.nrefs++] = v;
    }
    for (uint32_t i = 0; i < size; i++) {
      if (!packed) {
        g_push(v, g_decode(&data, &left, depth + 1));
        continue;
      }
      uint32_t word = g_word(data);
      data += 4;
      left -= 4;
      if ((word >> 30) == 1) {
        uint32_t id = word & 0x3fffffff;
        if (id >= (uint32_t)gruby_sdk_state.nrefs ||
            !RB_INTEGER_TYPE_P(gruby_sdk_state.refs[id]))
          g_fail();
        g_push(v, gruby_sdk_state.refs[id]);
      } else {
        if ((word >> 30) == 2 || gruby_sdk_state.nrefs >= 4096)
          g_fail();
        VALUE item = g_num((int32_t)word);
        item->ref = gruby_sdk_state.nrefs + 1;
        gruby_sdk_state.refs[gruby_sdk_state.nrefs++] = item;
        g_push(v, item);
      }
    }
    if (left || gruby_sdk_state.saved + size > 4096)
      g_fail();
    v->frozen = !!(in[0] & 32);
    v->original = gruby_sdk_state.original + gruby_sdk_state.saved;
    v->original_len = size;
    memcpy(v->original, v->items, size * sizeof(VALUE));
    gruby_sdk_state.saved += size;
    if (graph)
      return v;
    break;
  }
  case 'u':
  case 's':
    v = rb_str_new((char *)data, len);
    v->encoding = in[0];
    v->frozen = true;
    break;
  case 'Y':
    v = rb_str_new((char *)data, len);
    v->type = T_SYMBOL;
    break;
  case 'D':
  case 'T':
  case 'S': {
    if (!gruby_sdk_state.frame || (in[0] == 'D' ? len <= 4 : len != 4) ||
        g_word(data) >= g_word(gruby_sdk_state.frame + 28))
      g_fail();
    unsigned char *ref = gruby_sdk_state.frame + 32 + 12 * g_word(data);
    uint32_t offset = g_word(ref), size = g_word(ref + 4);
    if ((uint64_t)offset + size >= gruby_sdk_state.memory_size)
      g_fail();
    v = g_value_new(in[0] == 'D' ? T_DATA : T_STRING);
    if (in[0] == 'D') {
      v->tag = (char *)data + 4;
      unsigned char *start = memchr(data + 4, 0, len - 4);
      if (start) {
        start++;
        int left = len - (start - data);
        v->roots = g_decode(&start, &left, depth + 1);
        if (left || TYPE(v->roots) != T_ARRAY)
          g_fail();
      }
    }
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
  if (v && v != Qtrue && v != Qfalse)
    v->ref = gruby_sdk_state.nrefs + 1;
  gruby_sdk_state.refs[gruby_sdk_state.nrefs++] = v;
  return v;
}

#ifndef GRUBY_RESULT_DEPTH
#define GRUBY_RESULT_DEPTH 16
#endif
static int g_encode(VALUE v, unsigned char *out, int cap, int depth) {
  if (cap < 1 || depth > GRUBY_RESULT_DEPTH)
    g_fail();
  if (v && v->ref) {
    if (cap < 5)
      g_fail();
    out[0] = 'r';
    uint32_t id = v->ref - 1;
    memcpy(out + 1, &id, 4);
    return 5;
  }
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
  case T_DATA: {
    // New objects have no guest root array until allocation completes.
    for (size_t i = 0; v->edges && v->edges[i] != RUBY_REF_END; i++) {
      VALUE item;
      memcpy(&item, v->ptr + v->edges[i], sizeof(item));
      if (item)
        rb_raise(rb_eTypeError, "assign references in initialize");
    }
    size_t k = strlen(v->klass) + 1, t = strlen(v->tag) + 1;
    if (1 + k + t + v->len > (size_t)cap)
      g_fail();
    memcpy(out + 1, v->klass, k);
    memcpy(out + 1 + k, v->tag, t);
    memcpy(out + 1 + k + t, v->ptr, v->len);
    return 1 + k + t + v->len;
  }
  case T_SYMBOL:
  case 's':
    if (v->len >= (size_t)cap)
      g_fail();
    if (v->encoding == 'u')
      out[0] = 'u';
    memcpy(out + 1, v->ptr, v->len);
    return 1 + v->len;
  case 'C':
  case 'H':
  case 'A': {
    // A result made entirely of guest references needs only the IDs.
    if (v->type == 'A' && depth < 16 && v->len >= 8 &&
        v->len <= (size_t)(cap - 1) / 4) {
      size_t i = 0;
      for (; i < v->len; i++) {
        if (!v->items[i] || !v->items[i]->ref)
          break;
        uint32_t id = v->items[i]->ref - 1;
        memcpy(out + 1 + 4 * i, &id, 4);
      }
      if (i == v->len) {
        out[0] = 'V';
        return 1 + i * 4;
      }
    }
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

// Return changed slot lists in the guest result buffer. Nested references
// use the guest's identity table, never a native VALUE pointer.
static int g_changes(unsigned char *out, int cap, int raising) {
  g_flush_data(raising);
  int used = 0;
  for (int i = 0; i < gruby_sdk_state.nrefs; i++) {
    VALUE v = gruby_sdk_state.refs[i];
    if (!v || !v->original || (raising && v->frozen))
      continue;
    if (v->len == v->original_len &&
        !memcmp(v->items, v->original, v->len * sizeof(VALUE)))
      continue;
    rb_check_frozen(v);
    if (cap - used < 10)
      g_fail();
    out[used] = 'M';
    uint32_t id = i;
    memcpy(out + used + 1, &id, 4);
    VALUE list = g_value_new(T_ARRAY);
    list->items = v->items;
    list->len = v->len;
    uint32_t length = g_encode(list, out + used + 9, cap - used - 9, 0);
    memcpy(out + used + 5, &length, 4);
    used += 9 + length;
  }
  return used;
}

static int g_result(VALUE result, unsigned char *out, int cap) {
  int used = g_changes(out, cap, 0);
  return used + g_encode(result, out + used, cap - used, 0);
}
