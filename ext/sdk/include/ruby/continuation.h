// Called only under the adapter's Gate. The worker owns the SDK state
// until joined. Neither stack nor mailbox contains guest memory pointers.
#include <pthread.h>

enum g_phase { G_IDLE, G_RUN, G_CALL, G_ABORT, G_DONE };
static struct {
  pthread_mutex_t lock;
  pthread_cond_t changed;
  pthread_t thread;
  enum g_phase phase;
  int index, length;
  unsigned char input[65536], output[65536];
} g_job = {.lock = PTHREAD_MUTEX_INITIALIZER,
           .changed = PTHREAD_COND_INITIALIZER};

static VALUE g_callback(VALUE receiver, ID method, int n, const VALUE *args) {
  VALUE call = gruby_return_call(receiver, method, n, args);
  g_job.length = g_encode(call, g_job.output, sizeof(g_job.output), 0);
  g_job.output[0] = 'B';
  g_job.phase = G_CALL;
  pthread_cond_signal(&g_job.changed);
  while (g_job.phase == G_CALL)
    pthread_cond_wait(&g_job.changed, &g_job.lock);
  if (g_job.phase != G_RUN)
    g_fail();
  unsigned char *p = g_job.input;
  int left = g_job.length;
  VALUE result = g_decode(&p, &left, 0);
  if (left)
    g_fail();
  return result;
}

static void *g_worker(void *unused) {
  pthread_mutex_lock(&g_job.lock);
  size_t start = gruby_sdk_state.count;
  gruby_sdk_state.callback = g_callback;
  g_job.length = dispatch(g_job.index, g_job.input, g_job.length,
                          g_job.output, sizeof(g_job.output));
  gruby_sdk_state.callback = NULL;
  gruby_sdk_state.count = start;
  g_job.phase = G_DONE;
  pthread_cond_signal(&g_job.changed);
  pthread_mutex_unlock(&g_job.lock);
  return NULL;
}

static int g_step(int index, unsigned char *input, int length,
                  unsigned char *output) {
  pthread_mutex_lock(&g_job.lock);
  int aborting = index == -2 || (length == 1 && *input == 'X');
  int result = -3; // rejected, preserve any pending call
  if (g_job.phase == G_IDLE) {
    if (length < 1 || *input != 'I')
      goto done;
    g_job.index = index;
    g_job.length = length - 1;
    memcpy(g_job.input, input + 1, length - 1);
    g_job.phase = G_RUN;
    if (pthread_create(&g_job.thread, NULL, g_worker, NULL)) {
      g_job.phase = G_IDLE;
      result = -1;
      goto done;
    }
  } else {
    if (index != -2 && index != g_job.index)
      goto done;
    if (aborting) {
      g_job.phase = G_ABORT;
    } else {
      if (length < 2 || *input != 'R')
        goto done;
      g_job.length = length - 1;
      memcpy(g_job.input, input + 1, length - 1);
      g_job.phase = G_RUN;
    }
    pthread_cond_signal(&g_job.changed);
  }
  while (g_job.phase == G_RUN || g_job.phase == G_ABORT)
    pthread_cond_wait(&g_job.changed, &g_job.lock);
  result = g_job.length;
  if (g_job.phase == G_DONE) {
    pthread_join(g_job.thread, NULL);
    g_job.phase = G_IDLE;
  }
  if (aborting) {
    if (output)
      output[0] = 'n';
    result = 1;
  } else if (result > 0) {
    memcpy(output, g_job.output, result);
    if (g_job.phase == G_CALL)
      result += sizeof(g_job.output);
  }
done:
  pthread_mutex_unlock(&g_job.lock);
  return result;
}
