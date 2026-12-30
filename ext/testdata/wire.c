// Exercise protocol 8 directly, including inputs the Ruby encoder rejects.
#include <assert.h>
#include <ruby.h>
#include <ruby/wire.h>

g_module GRUBY_MODULE = {.active = &GRUBY_MODULE.base};

static VALUE decode(char tag, const uint32_t *words, uint32_t bytes, int depth) {
  unsigned char record[38] = {0};
  assert(bytes <= sizeof(record) - 6);
  record[0] = tag;
  memcpy(record + 1, &bytes, 4);
  memcpy(record + 5, words, bytes);
  memset(&gruby_sdk_state, 0, sizeof(gruby_sdk_state));
  if (setjmp(gruby_sdk_state.trap))
    return Qnil;
  unsigned char *cursor = record;
  int len = bytes + 6;
  return g_decode(&cursor, &len, depth);
}

typedef struct {
  VALUE field;
  long n;
} box;
RUBY_REFERENCES(box_edges) = {RUBY_REF_EDGE(box, field), RUBY_REF_END};

static void check_layout(const size_t *edges, int valid) {
  rb_data_type_t type = {
      "box", {RUBY_REFS_LIST_PTR(edges)}, NULL, NULL, RUBY_TYPED_DECL_MARKING};
  memset(&gruby_sdk_state, 0, sizeof(gruby_sdk_state));
  if (setjmp(gruby_sdk_state.trap)) {
    assert(!valid);
    return;
  }
  box payload = {NULL, 42};
  VALUE obj = g_value_new(T_DATA);
  obj->tag = "box";
  obj->borrowed = true;
  obj->ptr = (char *)&payload;
  obj->len = sizeof(payload);
  obj->roots = rb_ary_new();
  box *p;
  TypedData_Get_Struct(obj, box, &type, p);
  assert(valid && p != &payload && p->n == 42 && !p->field);
  p->field = obj;
  p->n++;
  assert(!payload.field && payload.n == 42);
  g_flush_data(0);
  assert(!payload.field && payload.n == 43);
  assert(rb_ary_entry(obj->roots, 0) == obj);
}

int main(void) {
  check_layout(box_edges, 1);
  check_layout((size_t[]){1, RUBY_REF_END}, 0);
  check_layout((size_t[]){sizeof(box), RUBY_REF_END}, 0);
  check_layout((size_t[]){0, 0, RUBY_REF_END}, 0);
  uint32_t words[] = {0xc0000000, 0x3fffffff, 0x40000001, 0x40000002};
  VALUE v = decode('p', words, 16, 0);
  assert(v && v->frozen && v->type == T_ARRAY);
  assert(v->items[0] == v->items[2] && v->items[1] == v->items[3]);
  assert(NUM2INT(v->items[0]) == -(1 << 30));
  assert(NUM2INT(v->items[1]) == (1 << 30) - 1);
  assert(decode('W', words, 16, 0)->type == T_HASH);
  assert(!decode('W', words, 12, 0));
  assert(!decode('P', words, 15, 0));
  assert(!decode('P', words, 16, 16));
  words[0] = 0x40000000; // self is not an integer
  assert(!decode('P', words, 16, 0));
  words[0] = 0x40000001; // forward reference
  assert(!decode('P', words, 16, 0));
  words[0] = 0x80000000; // reserved
  assert(!decode('P', words, 16, 0));
}
