// The adapter serializes native execution. While a worker sleeps its
// private state remains on its VM's stack, never in the shared base.
#include <pthread.h>

enum g_phase { G_RUN, G_CALL, G_ABORT, G_DONE };
typedef struct g_job {
  struct g_job *parent;
  pthread_cond_t changed;
  pthread_t thread;
  enum g_phase phase;
  uint32_t id;
  int index, length;
  unsigned char input[65536], output[65536];
  gruby_state state;
} g_job;

static pthread_mutex_t g_lock = PTHREAD_MUTEX_INITIALIZER;

static VALUE g_callback(VALUE receiver, ID method, int n, const VALUE *args) {
  g_job *job = gruby_sdk_state.vm->top;
  // Only the serialized request survives suspension. Reuse the temporary
  // array and method symbol slots for the next callback in a long parse.
  size_t count = gruby_sdk_state.count, offset = gruby_sdk_state.offset;
  int used = gruby_sdk_state.used;
  VALUE call = gruby_return_call(receiver, method, n, args);
  job->length = 4 + g_encode(call, job->output + 4, sizeof(job->output) - 4, 0);
  gruby_sdk_state.count = count;
  gruby_sdk_state.offset = offset;
  gruby_sdk_state.used = used;
  job->id = ++gruby_sdk_state.vm->sequence;
  job->output[0] = 'J';
  memcpy(job->output + 1, &job->id, 4);
  job->phase = G_CALL;
  pthread_cond_signal(&job->changed);
  while (job->phase == G_CALL)
    pthread_cond_wait(&job->changed, &g_lock);
  if (job->phase != G_RUN)
    g_fail();
  unsigned char *p = job->input;
  int left = job->length;
  VALUE result = g_decode(&p, &left, 0);
  if (left)
    g_fail();
  return result;
}

static void *g_worker(void *arg) {
  g_job *job = arg;
  pthread_mutex_lock(&g_lock);
  job->length = dispatch(job->index, job->input, job->length,
                         job->output, sizeof(job->output));
  job->phase = G_DONE;
  pthread_cond_signal(&job->changed);
  pthread_mutex_unlock(&g_lock);
  return NULL;
}

static void g_pop(g_vm *vm, g_job *job) {
  vm->top = job->parent;
  vm->depth--;
  pthread_cond_destroy(&job->changed);
  free(job);
}

// A new invocation pushes a frame. Replies and exception unwinds must
// match the most recent frame, even for recursion at the same method.
static int g_step(g_vm *vm, int index, unsigned char *input, int length,
                  unsigned char *output) {
  pthread_mutex_lock(&g_lock);
  g_job *job = vm->top;
  int result = -1;
  int aborting = index == -2 || (length == 5 && *input == 'X');
  if (length && (*input == 'I' || *input == 'P')) {
    if (vm->depth >= 16)
      goto done;
    job = calloc(1, sizeof(*job));
    if (!job)
      goto done;
    if (pthread_cond_init(&job->changed, NULL)) {
      free(job);
      goto done;
    }
    job->parent = vm->top;
    vm->top = job;
    vm->depth++;
    job->state.vm = vm;
    job->state.callback = g_callback;
    // Protocol 9 sends an opaque Proc before the positional arguments.
    job->state.block = *input == 'P' ? Qtrue : Qnil;
    job->state.method_count = gruby_sdk_state.method_count;
    memcpy(job->state.methods, gruby_sdk_state.methods, sizeof(job->state.methods));
    job->index = index;
    job->length = length - 1;
    memcpy(job->input, input + 1, length - 1);
    GRUBY_MODULE.active = &job->state;
    if (pthread_create(&job->thread, NULL, g_worker, job)) {
      g_pop(vm, job);
      goto done;
    }
  } else {
    if (!job || (index != -2 && (length < 5 || index != job->index ||
                                 g_word(input + 1) != job->id)))
      goto done;
    if (aborting) {
      job->phase = G_ABORT;
    } else {
      if (length <= 5 || *input != 'R')
        goto done;
      job->length = length - 5;
      memcpy(job->input, input + 5, job->length);
      job->phase = G_RUN;
    }
    GRUBY_MODULE.active = &job->state;
    pthread_cond_signal(&job->changed);
  }
  while (job->phase == G_RUN || job->phase == G_ABORT)
    pthread_cond_wait(&job->changed, &g_lock);
  result = job->length;
  if (aborting) {
    if (output)
      output[0] = 'n';
    result = 1;
  } else if (result > 0) {
    memcpy(output, job->output, result);
  }
  if (job->phase == G_DONE) {
    pthread_join(job->thread, NULL);
    g_pop(vm, job);
  }
done:
  GRUBY_MODULE.active = &GRUBY_MODULE.base;
  pthread_mutex_unlock(&g_lock);
  return result;
}

static void g_drain(g_vm *vm) {
  while (vm && vm->top)
    g_step(vm, -2, NULL, 0, NULL);
}
