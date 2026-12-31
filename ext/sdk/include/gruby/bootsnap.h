// The guest enumerates files. Pass only basenames and directory flags to
// Bootsnap, so cache lookups never map a guest path onto the host filesystem.
#include <ruby.h>
#include <stdbool.h>
#define DLEXT ".so"
#define DLEXT_MAXLEN 3
#include <dirent.h>
#include <sys/stat.h>
#include <unistd.h>
#include <errno.h>

struct g_bs_dir {
  VALUE entries;
  long index;
  struct dirent item;
};
static struct dirent *g_bs_next(DIR *stream) {
  struct g_bs_dir *dir = (struct g_bs_dir *)stream;
  if (dir->index >= RARRAY_LEN(dir->entries)) return NULL;
  VALUE pair = rb_ary_entry(dir->entries, dir->index++);
  struct dirent *entry = &dir->item;
  if (RARRAY_LEN(pair) != 2) rb_raise(rb_eArgError, "invalid directory entry");
  VALUE name = rb_ary_entry(pair, 0);
  size_t len = RSTRING_LEN(name);
  if (!len || len >= sizeof(entry->d_name) || memchr(RSTRING_PTR(name), '/', len) ||
      memchr(RSTRING_PTR(name), 0, len))
    rb_raise(rb_eArgError, "invalid basename");
  memcpy(entry->d_name, RSTRING_PTR(name), len);
  entry->d_name[len] = 0;
  entry->d_type = RTEST(rb_ary_entry(pair, 1)) ? DT_DIR : DT_REG;
  return entry;
}
#include <inttypes.h>
#define MAX_CACHEPATH_SIZE 1000
#define MAX_CACHEDIR_SIZE 981
static void bs_cache_path(VALUE, VALUE, VALUE, char (*)[MAX_CACHEPATH_SIZE]);
static VALUE bs_rb_scan_dir(VALUE, VALUE);
static VALUE g_bs_scan(VALUE mod, VALUE entries) {
  Check_Type(entries, T_ARRAY);
  struct g_bs_dir dir = {.entries = entries};
  struct g_value path = {.type = T_STRING, .ptr = (char *)&dir};
  return bs_rb_scan_dir(mod, &path);
}
#define opendir(p) ((DIR *)(p))
#define readdir g_bs_next
#define closedir(d) 0
#undef dirfd
#define dirfd(d) (-1)
#define fstatat(...) (-1)
// The upstream file descriptors and process-global settings stay disabled.
// Reuse its schema version and hash routines on guest strings only.
static uint64_t fnv1a_64_iter(uint64_t, const unsigned char *, size_t);
static uint64_t fnv1a_64_str(const VALUE);
static const uint32_t bootsnap_cache_version;
static VALUE g_bs_header(VALUE mod, VALUE version, VALUE crc_v, VALUE source) {
  Check_Type(version, T_STRING);
  Check_Type(source, T_STRING);
  uint32_t crc = NIL_P(crc_v) ? 0 : NUM2UINT(crc_v);
  uint64_t hash = fnv1a_64_str(version);
  hash = fnv1a_64_iter(hash, (const unsigned char *)&bootsnap_cache_version, sizeof(bootsnap_cache_version));
  if (!NIL_P(crc_v))
    hash = fnv1a_64_iter(hash, (const unsigned char *)&crc, sizeof(crc));
  uint64_t hashes[2] = {hash, fnv1a_64_str(source)};
  return rb_str_new((const char *)hashes, sizeof(hashes));
}
// Resume a digest across SDK frames for large guest sources.
static VALUE g_bs_continue(VALUE mod, VALUE prior, VALUE source) {
  Check_Type(prior, T_STRING);
  Check_Type(source, T_STRING);
  uint64_t hash;
  if (RSTRING_LEN(prior) != sizeof(hash))
    rb_raise(rb_eArgError, "invalid digest state");
  memcpy(&hash, RSTRING_PTR(prior), sizeof(hash));
  hash = fnv1a_64_iter(hash, (const unsigned char *)RSTRING_PTR(source), RSTRING_LEN(source));
  return rb_str_new((const char *)&hash, sizeof(hash));
}
// Supply the two guest stat snapshots to the upstream ownership check.
// Never interpret an integer from Ruby as a host descriptor. Serialize
// access to Bootsnap's cached euid and restore it before returning.
#include <pthread.h>
static pthread_mutex_t g_bs_lock = PTHREAD_MUTEX_INITIALIZER;
static uid_t g_bs_owners[2];
static uid_t g_bs_uid;
static int g_bs_fstat(int fd, struct stat *st) {
  if (fd != 0 && fd != 1) return -1;
  memset(st, 0, sizeof(*st));
  st->st_uid = g_bs_owners[fd];
  return 0;
}
#define fstat(fd, st) g_bs_fstat((fd), (st))
#define geteuid() g_bs_uid
static bool bs_trusted_owner_p(int, int);
static VALUE bs_test_euid_set(VALUE, VALUE);
static VALUE g_bs_trusted(VALUE mod, VALUE cache, VALUE source, VALUE uid) {
  uid_t owner = NUM2UINT(cache);
  uid_t author = NUM2UINT(source);
  uid_t effective = NUM2UINT(uid);
  pthread_mutex_lock(&g_bs_lock);
  g_bs_owners[0] = owner;
  g_bs_owners[1] = author;
  g_bs_uid = effective;
  bs_test_euid_set(mod, Qnil);
  bool trusted = bs_trusted_owner_p(0, 1);
  g_bs_uid = 0;
  bs_test_euid_set(mod, Qnil);
  pthread_mutex_unlock(&g_bs_lock);
  return trusted ? Qtrue : Qfalse;
}
#define umask(m) 0
#define rb_global_variable(v) ((void)0)
#define rb_define_const(...) ((void)0)
#undef rb_define_module_function
#define rb_define_module_function(...) ((void)0)
#undef rb_const_get
#define rb_const_get(m,id) rb_str_new_cstr(id)
#define rb_get_path(v) (v)
#define rb_syserr_fail_str(...) g_fail()
#define rb_syserr_new_str(...) (g_fail(), Qnil)
#define rb_protect(...) (g_fail(), Qnil)
#define rb_errinfo() (g_fail(), Qnil)
#define rb_set_errinfo(...) g_fail()
#define rb_exc_raise(...) g_fail()
#define rb_jump_tag(...) g_fail()
#define rb_obj_is_kind_of(...) (g_fail(), 0)
#define rb_sprintf(...) (g_fail(), Qnil)
#define rb_str_concat(...) (g_fail(), Qnil)
#define rb_str_set_len(...) g_fail()
#define Qundef Qnil

static VALUE g_bs_path(VALUE mod, VALUE dir, VALUE ns, VALUE key) {
  char path[MAX_CACHEPATH_SIZE];
  Check_Type(dir, T_STRING);
  if (!NIL_P(ns)) Check_Type(ns, T_STRING);
  // bs_cache_path uses %s for both components. Supply terminated copies.
  if (RSTRING_LEN(dir) > MAX_CACHEDIR_SIZE || (!NIL_P(ns) && RSTRING_LEN(ns) > MAX_CACHEDIR_SIZE))
    rb_raise(rb_eArgError, "cachedir too long");
  dir = rb_str_new(RSTRING_PTR(dir), RSTRING_LEN(dir));
  if (!NIL_P(ns)) ns = rb_str_new(RSTRING_PTR(ns), RSTRING_LEN(ns));
  bs_cache_path(dir, ns, key, &path);
  return rb_utf8_str_new_cstr(path);
}
#undef rb_define_singleton_method
#define rb_define_singleton_method(m, n, f, a) do { \
  if (!strcmp(n, "scan_dir")) { \
    g_define(m, "__native_trusted_owner", (g_func)g_bs_trusted, 3, 0); \
    g_define(m, "__native_continue", (g_func)g_bs_continue, 2, 0); \
    g_define(m, "__native_hashes", (g_func)g_bs_header, 3, 0); \
    g_define(m, "__native_scan", (g_func)g_bs_scan, 1, 0); \
    g_define(m, "__native_cache_path", (g_func)g_bs_path, 3, 0); \
  } \
} while (0)
#define T_BIGNUM 'U'
#define T_FIXNUM 'i'
#define FilePathValue(v) Check_Type(v,T_STRING)
#define NUM2UIDT(v) ((uid_t)NUM2UINT(v))
#define rb_iseq_load_from_binary(...) (g_fail(), Qnil)
#define ruby_xfree_sized(p,n) free(p)
