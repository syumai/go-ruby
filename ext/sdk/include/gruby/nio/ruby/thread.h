// The host event loop is never exposed to the guest.
#define rb_thread_call_without_gvl(...) (g_fail(), (void *)0)
