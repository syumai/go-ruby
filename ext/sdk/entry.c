#include <ruby.h>
#include <ruby/wire.h>
g_module GRUBY_MODULE = {.active = &GRUBY_MODULE.base};
extern void GRUBY_INIT(void);

// The host reads the table once, then calls methods by validated index.
static int dispatch(int index, unsigned char *in, int n, unsigned char *out,
                    int cap) {
  static int ready;
  static size_t start, values;
  gruby_sdk_state.error[0] = 0;
  gruby_sdk_state.declared = NULL;
  volatile int entered = 0;
  if (setjmp(gruby_sdk_state.trap)) {
    size_t len = strlen(gruby_sdk_state.error);
    if (index < 0 || !len || len >= (size_t)cap)
      return -1;
    // CRuby retains mutations made before rb_raise. Only serialize changes
    // after dispatch began. Guard against a second trap while encoding.
    if (entered == 2)
      return -1;
    int used = 0;
    if (entered) {
      entered = 2;
      used = g_changes(out, cap - (int)len - 1, 1);
    }
    out[used] = 'e';
    memcpy(out + used + 1, gruby_sdk_state.error, len);
    return used + len + 1;
  }
  if (index < 0) {
    if (!ready) {
      gruby_sdk_state.offset = gruby_sdk_state.count =
          gruby_sdk_state.method_count = 0;
      gruby_sdk_state.nclasses = 0;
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
      if (!m.owner->ptr || !m.fn || m.arity < -1 || m.arity > 4)
        return -1;
      size_t owner_len = strlen(m.owner->ptr), name_len = strlen(m.name);
      if (owner_len > 255 || name_len > 255 ||
          owner_len + name_len + 4 > (size_t)(cap - used))
        return -1;
      memcpy(out + used, m.owner->ptr, owner_len);
      used += owner_len;
      if (m.both < 0 || m.both > 4)
        return -1;
      out[used++] = ".#@~^"[m.both];
      memcpy(out + used, m.name, name_len);
      used += name_len;
      out[used++] = '/';
      out[used++] = m.arity == -1 ? '*' : '0' + m.arity;
      out[used++] = 0;
    }
    for (int i = 0; i < gruby_sdk_state.nclasses; i++) {
      int n = snprintf((char *)out + used, cap - used, "!%s<%s",
                       gruby_sdk_state.classes[i]->ptr,
                       gruby_sdk_state.bases[i]->ptr);
      if (n < 0 || n >= cap - used)
        return -1;
      used += n + 1;
    }
    if (cap - used < 4)
      return -1;
    memcpy(out + used, "!10", 4);
    return used + 4;
  }
  if (!ready || index >= gruby_sdk_state.method_count ||
      gruby_sdk_state.method_count > 128 || cap < 9)
    return -1;
  gruby_sdk_state.offset = start;
  gruby_sdk_state.count = values;
  g_method m = gruby_sdk_state.methods[index];
  VALUE argv[65];
  int instance = m.both == 2 || m.both == 4, count = 0;
  gruby_sdk_state.saved = gruby_sdk_state.used = gruby_sdk_state.nrefs = 0;
  if (gruby_sdk_state.block) {
    gruby_sdk_state.block = g_decode(&in, &n, 0);
    if (TYPE(gruby_sdk_state.block) != 'o')
      g_fail();
  }
  while (n > 0) {
    if (count >= 64 + instance)
      return -1;
    argv[count++] = g_decode(&in, &n, 0);
  }
  if (count < instance || (m.arity >= 0 && count != m.arity + instance))
    return -1;
  VALUE self = instance ? argv[0] : m.owner;
  VALUE *a = argv + instance;
  VALUE r;
  entered = 1;
  switch (m.arity) {
  case -1:
    r = ((VALUE (*)(int, VALUE *, VALUE))m.fn)(count - instance, a, self);
    break;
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
    r = ((VALUE (*)(VALUE, VALUE, VALUE, VALUE))m.fn)(self, a[0], a[1], a[2]);
    break;
  case 4:
    r = ((VALUE (*)(VALUE, VALUE, VALUE, VALUE, VALUE))m.fn)(self, a[0], a[1],
                                                             a[2], a[3]);
    break;
  default:
    return -1;
  }
  return g_result(r, out, cap);
}
#include <ruby/continuation.h>

static int g_invoke(int i, unsigned char *in, int n, unsigned char *out, int cap) {
  if (i < 0)
    return dispatch(i, in, n, out, cap);
  // Protocol 3 borrows the current linear memory and a checked frame from
  // the host. Reacquire the base for each call, including after memory.grow.
  if (cap < 32 || g_word(out + 28) > 4096 || cap != 32 + 12 * g_word(out + 28))
    return -1;
  uint32_t src = g_word(out + 12), len = g_word(out + 16);
  uint32_t dst = g_word(out + 20), size = g_word(out + 24);
  if (len > 65536 || size != 65536 || (uint64_t)src + len > (size_t)n ||
      (uint64_t)dst + size > (size_t)n)
    return -1;
  if (i < gruby_sdk_state.method_count && gruby_sdk_state.methods[i].both >= 3)
    return g_step(gruby_sdk_state.vm, i, in + src, len, in + dst);
  gruby_sdk_state.memory = in;
  gruby_sdk_state.memory_size = n;
  gruby_sdk_state.frame = out;
  size_t start = gruby_sdk_state.count;
#ifdef GRUBY_SCOPED_DISPATCH
  int result = GRUBY_SCOPED_DISPATCH(dispatch, i, in + src, len, in + dst, size);
#else
  int result = dispatch(i, in + src, len, in + dst, size);
#endif
  // Clear borrowed Go pointers even on longjmp from a Ruby exception.
  memset(gruby_sdk_state.values + start, 0,
         (gruby_sdk_state.count - start) * sizeof(struct g_value));
  gruby_sdk_state.count = start;
  gruby_sdk_state.memory = gruby_sdk_state.frame = NULL;
  gruby_sdk_state.memory_size = 0;
  return result;
}

// The adapter owns this opaque handle. It never crosses the guest wire.
// Copy the C pointer out before dispatch, including before a suspension.
__attribute__((visibility("default"))) int
GRUBY_ENTRY(int i, unsigned char *in, int n, unsigned char *out, int cap,
            uintptr_t *slot) {
  g_vm *vm = (g_vm *)*slot;
  // Interrupt runs concurrently with dispatch. The VM handle is stable
  // from method table initialization until the host joins cancellation.
  if (i == -5) {
    if (vm)
      __atomic_store_n(&vm->interrupted, 1, __ATOMIC_RELEASE);
    return 0;
  }
  if (i == -2 || i == -4)
    g_drain(vm);
  if (i == -2)
    return 1;
  if (i == -4) {
    if (vm) {
      if (vm->cleanup)
        vm->cleanup(vm->data);
      free(vm->data);
      free(vm);
      *slot = 0;
    }
    return 0;
  }
  if (i >= -1 && !vm) {
    vm = calloc(1, sizeof(*vm));
    if (!vm)
      return -1;
    *slot = (uintptr_t)vm;
  }
  gruby_sdk_state.vm = i >= 0 ? vm : NULL;
  int result = g_invoke(i, in, n, out, cap);
  gruby_sdk_state.vm = NULL;
  return result;
}
