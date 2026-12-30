// Only for void notifications from helpers joined by the native function.
// No Ruby objects or VM state may be accessed on a foreign thread. Serialize
// producers because the callback ABI has no userdata for identifying a VM.
static pthread_mutex_t gr_ffi_producer = PTHREAD_MUTEX_INITIALIZER;
static pthread_mutex_t gr_ffi_events_lock = PTHREAD_MUTEX_INITIALIZER;
typedef struct {
  int data[64];
  unsigned count;
} gr_ffi_events;
static gr_ffi_events *gr_ffi_pending;

static void gr_ffi_event(int value) {
  pthread_mutex_lock(&gr_ffi_events_lock);
  gr_ffi_events *events = gr_ffi_pending;
  if (events && events->count < 64)
    events->data[events->count++] = value;
  else if (events)
    events->count = 65;
  pthread_mutex_unlock(&gr_ffi_events_lock);
}

static VALUE gr_ffi_joined(gr_ffi_extra fn, const char *p, size_t n) {
  if (n != (fn.kind == 8 ? 0 : sizeof(int))) gr_ffi_error();
  int value = 0;
  if (n) memcpy(&value, p, n);
  gr_ffi_events events = {0};
  void (*notify)(int) = gr_ffi_event;
  ffi_type *types[] = {&ffi_type_pointer, &ffi_type_sint};
  void *args[] = {&notify, &value};
  pthread_mutex_lock(&gr_ffi_producer);
  pthread_mutex_lock(&gr_ffi_events_lock);
  gr_ffi_pending = &events;
  pthread_mutex_unlock(&gr_ffi_events_lock);
  int ok;
  if (fn.kind == 7) {
    ok = gr_ffi_invoke(0, 2, types, &ffi_type_void, fn.function, args, NULL);
  } else {
    // The registered C pointer always names the static collector. Rebind
    // it for each trigger. The actual Ruby handler lives only in its VM.
    ok = gr_ffi_invoke(0, 1, types, &ffi_type_void,
                      gr_ffi_extras[fn.group].function, args, NULL);
    if (ok && fn.kind == 9)
      ok = gr_ffi_invoke(0, 1, types + 1, &ffi_type_void, fn.function, args + 1, NULL);
  }
  pthread_mutex_lock(&gr_ffi_events_lock);
  gr_ffi_pending = NULL;
  pthread_mutex_unlock(&gr_ffi_events_lock);
  pthread_mutex_unlock(&gr_ffi_producer);
  if (!ok || events.count > 64) gr_ffi_error();
  VALUE result = rb_ary_new();
  for (unsigned i = 0; i < events.count; i++)
    rb_ary_push(result, INT2NUM(events.data[i]));
  return result;
}
