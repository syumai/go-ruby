#include "mri.h"
#include <sqlite3_ruby.h>
#ifndef USING_PACKAGED_LIBRARIES
#error Expected SQLite from the packaged archive
#endif
#define rb_define_singleton_method(...) ((void)0)
#define rb_define_attr(...) ((void)0)
#define rb_define_virtual_variable(...) ((void)0)
#define rb_const_get(...) Qnil
#define rb_path2class(...) Qnil
#define rb_require(...) ((void)0)
#define rb_undef_alloc_func(...) ((void)0)
#define rb_obj_freeze(v) (v)
#define rb_intern_str(v) ((ID)0)
void gr_sql_register(const char *, void (*)(void));
#undef rb_define_method
#undef rb_define_private_method
#define rb_define_private_method rb_define_method
#define rb_define_method(c, n, f, a)                                           \
  do {                                                                         \
    if ((!strcmp(#c, "cSqlite3Database") &&                                    \
         (!strcmp(#f, "rb_sqlite3_open_v2") || !strcmp(#f, "changes") ||       \
          !strcmp(#f, "total_changes") || !strcmp(#f, "last_insert_row_id") || \
          !strcmp(#f, "transaction_active_p") || !strcmp(#f, "errmsg") ||      \
          !strcmp(#f, "serialize") || !strcmp(#f, "deserialize") ||             \
          !strcmp(#f, "enable_load_extension") ||                              \
          !strcmp(#f, "load_extension_internal") ||                            \
          !strcmp(#f, "set_statement_timeout") ||                              \
          !strcmp(#f, "set_extended_result_codes") ||                          \
          !strcmp(#f, "errcode_") || !strcmp(#f, "set_busy_timeout"))) ||      \
        (!strcmp(#c, "cSqlite3Statement") &&                                   \
         (!strcmp(#f, "prepare") || !strcmp(#f, "sqlite3_rb_close") ||         \
          !strcmp(#f, "step") || !strcmp(#f, "bind_param") ||                  \
          !strcmp(#f, "reset_bang") || !strcmp(#f, "clear_bindings_bang") ||   \
          !strcmp(#f, "done_p") || !strcmp(#f, "column_count") ||              \
          !strcmp(#f, "column_name") || !strcmp(#f, "column_decltype") ||      \
          !strcmp(#f, "stats_as_hash") || !strcmp(#f, "memused") ||            \
          !strcmp(#f, "database_name") || !strcmp(#f, "get_sql") ||            \
          !strcmp(#f, "named_params") ||                                       \
          !strcmp(#f, "bind_parameter_count"))))                               \
      gr_sql_register(#f, (void (*)(void))f);                                  \
  } while (0)
void gr_sql_ractor_safe(int);
#define rb_ext_ractor_safe(enabled) gr_sql_ractor_safe(enabled)
#define rb_ivar_get(...) Qnil
#define rb_str_new_frozen(v) (v)
#define rb_default_internal_encoding() NULL
#define rb_str_export_to_enc(v, enc) (v)
#define rb_utf8_encoding() NULL
#define rb_enc_find_index(...) -1
#define rb_enc_str_asciionly_p(...) 0
#define rb_str_encode(v, ...) (v)
#define rb_ascii8bit_encindex() 's'
#define rb_utf8_encindex() 'u'
#define rb_enc_get_index gr_sql_enc
#define rb_jump_tag(...) gr_sql_fail()
void gr_sql_fail(void) __attribute__((noreturn));
void *gr_sql_get(VALUE, int);
VALUE gr_sql_bool(int);
VALUE gr_sql_num(long long);
long long gr_sql_long(VALUE);
double gr_sql_double(VALUE);
VALUE gr_sql_float(double);
char gr_sql_tag(VALUE);
int gr_sql_enc(VALUE);
long gr_sql_len(VALUE);
char *gr_sql_ptr(VALUE);
VALUE gr_sql_text(const char *, long);
VALUE gr_sql_blob(const char *, long);
VALUE gr_sql_array(long, const VALUE *);
void gr_sql_check(sqlite3 *, int);
#undef Qnil
#undef Qtrue
#undef Qfalse
#undef NIL_P
#define Qnil ((VALUE)0)
#define Qtrue gr_sql_bool(1)
#define Qfalse gr_sql_bool(0)
#define NIL_P(v) (!(v))
#undef RTEST
#define RTEST(v) ((v) && (v) != Qfalse)
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(v, type, d, p)                                    \
  ((p) = (type *)gr_sql_get(v, !strcmp(#type, "sqlite3Ruby")))
#undef CLASS_OF
#undef TYPE
#define CLASS_OF(v) ((VALUE)1)
static inline int gr_sql_type(VALUE v) {
  switch (gr_sql_tag(v)) {
  case 'H':
    return T_HASH;
  case 's':
    return T_STRING;
  case 'i':
    return T_FIXNUM;
  case 'd':
    return T_FLOAT;
  case 'n':
    return T_NIL;
  case 't':
    return T_TRUE;
  case 'f':
    return T_FALSE;
  default:
    gr_sql_fail();
  }
}
#define TYPE gr_sql_type
#ifdef GR_SQL_INIT
// Relay the source gem's build flag during Init_sqlite3_native.
void gr_sql_packaged(int);
#undef rb_define_const
#define rb_define_const(mod, name, value) do {                                \
  if (!strcmp(name, "SQLITE_PACKAGED_LIBRARIES"))                             \
    gr_sql_packaged(RTEST(value));                                             \
} while (0)
#endif
#undef ALLOCV_N
#undef ALLOCV_END
#define ALLOCV_N(type, tmp, n) ((tmp) = Qnil, (type[256]){0})
#define ALLOCV_END(tmp) ((void)(tmp))
#undef rb_funcall
#define rb_funcall(...) Qnil
#define rb_raise(...) gr_sql_fail()
#define rb_str_plus(...) (gr_sql_fail(), Qnil)
#undef StringValue
#undef StringValuePtr
#undef StringValueCStr
#undef RSTRING_LEN
#undef RSTRING_LENINT
#undef RSTRING_PTR
#define StringValue(v) (v)
#define StringValuePtr gr_sql_ptr
#define StringValueCStr gr_sql_ptr
#define RSTRING_PTR gr_sql_ptr
#define RSTRING_LEN gr_sql_len
#define RSTRING_LENINT(v) ((int)gr_sql_len(v))
#undef NUM2INT
#undef NUM2DBL
#undef FIX2LONG
#undef INT2NUM
#undef LL2NUM
#define NUM2INT(v) ((int)gr_sql_long(v))
#define NUM2DBL gr_sql_double
#define FIX2LONG gr_sql_long
#define INT2NUM gr_sql_num
#define LL2NUM gr_sql_num
#define rb_float_new gr_sql_float
#undef rb_str_new
#undef rb_utf8_str_new
#undef rb_utf8_str_new_cstr
#define rb_str_new gr_sql_blob
#define rb_utf8_str_new gr_sql_text
#define rb_utf8_str_new_cstr(s) gr_sql_text(s, strlen(s))
#define rb_enc_interned_str_cstr(s, e) rb_utf8_str_new_cstr(s)
#define rb_ary_new_from_values gr_sql_array
#define rb_ary_new() gr_sql_array(0, NULL)
#undef CHECK
#undef CHECK_MSG
#undef CHECK_PREPARE
#define CHECK gr_sql_check
#define CHECK_MSG(db, status, msg)                                             \
  do {                                                                         \
    sqlite3_free(msg);                                                         \
    gr_sql_check(db, status);                                                  \
  } while (0)
#define CHECK_PREPARE(db, status, sql) gr_sql_check(db, status)
#ifdef GR_SQL_STMT
#define rb_sqlite3_push_callback_frame(x) ((void)(x))
#define rb_sqlite3_pop_callback_frame(x) 0
#define bignum_to_int64(v, n) 0
#endif
#ifdef GR_SQL_DB
// Compile the gem's load methods even on systems that omit dlopen.
// Neither symbol below can resolve to the host SQLite dynamic loader.
#ifndef HAVE_SQLITE3_LOAD_EXTENSION
#define HAVE_SQLITE3_LOAD_EXTENSION 1
#endif
#ifndef HAVE_SQLITE3_ENABLE_LOAD_EXTENSION
#define HAVE_SQLITE3_ENABLE_LOAD_EXTENSION 1
#endif
int gr_sql_enable(sqlite3 *, int);
int gr_sql_load(sqlite3 *, const char *, const char *, char **);
#define sqlite3_enable_load_extension gr_sql_enable
#define sqlite3_load_extension gr_sql_load
// Keep the upstream trace and authorization callbacks, but dispatch
// through the live guest frame instead of retaining an MRI VALUE.
VALUE gr_sql_protect(VALUE (*)(VALUE), VALUE, int *);
VALUE gr_sql_invoke(VALUE, const char *, int, const VALUE *);
#define rb_sqlite3_protect_callback gr_sql_protect
#undef rb_funcall
#define rb_funcall(obj, name, n, ...) gr_sql_invoke(obj, (const char *)(name), n, (VALUE[]){__VA_ARGS__})
#undef rb_str_new2
#define rb_str_new2(s) gr_sql_text(s, strlen(s))
#undef INT2FIX
#undef FIX2INT
#define INT2FIX gr_sql_num
#define FIX2INT NUM2INT
static int rb_sqlite3_auth(void *, int, const char *, const char *, const char *, const char *);
int gr_sql_authorize(void *ctx, int op, const char *a, const char *b,
                     const char *db, const char *origin) {
  return rb_sqlite3_auth(ctx, op, a, b, db, origin);
}
static void tracefunc(void *, const char *);
void gr_sql_trace(sqlite3Ruby *db, VALUE handler) {
  db->trace_handler = handler;
  sqlite3_trace(db->db, handler ? tracefunc : NULL, db);
}
VALUE gr_sql_hash(void);
void gr_sql_hash_set(VALUE, VALUE, VALUE);
void gr_sql_push(VALUE, VALUE);
VALUE gr_sql_apply(VALUE, VALUE);
#undef rb_ary_new2
#define rb_ary_new2(n) gr_sql_array(0, NULL)
#define rb_ary_push gr_sql_push
#define rb_hash_new gr_sql_hash
#define rb_hash_aset gr_sql_hash_set
#define rb_apply(receiver, id, params) gr_sql_apply(receiver, params)
#define rb_sqlite3_push_callback_frame(x) ((void)(x))
#define rb_sqlite3_pop_callback_frame(x) 0
// The guest applies its own default_internal encoding at dispatch.
#undef rb_enc_associate_index
#define rb_enc_associate_index(value, index) ((void)(value))
static void rb_sqlite3_func(sqlite3_context *, int, sqlite3_value **);
int gr_sql_create_function(sqlite3 *db, const char *name, int arity, int flags, uintptr_t slot) {
  return sqlite3_create_function(db, name, arity, flags, (void *)slot,
                                 rb_sqlite3_func, NULL, NULL);
}
static VALUE exec_batch(VALUE, VALUE, VALUE);
VALUE gr_sql_batch(VALUE db, VALUE sql, VALUE hashes) {
  return exec_batch(db, sql, hashes);
}
int gr_sql_exec(sqlite3 *, const char *, int (*)(void *, int, char **, char **),
                void *, char **);
#define sqlite3_exec gr_sql_exec
// database.c uses "01" and "11". Both adapters always pass the optional
// schema slot, using nil for main. No Ruby varargs cross the ABI.
#undef rb_scan_args
static int gr_sql_args(int argc, VALUE *argv, VALUE **slots, size_t n) {
  if (argc < 0 || (size_t)argc > n)
    gr_sql_fail();
  for (size_t i = 0; i < n; i++)
    *slots[i] = i < (size_t)argc ? argv[i] : Qnil;
  return argc;
}
#define rb_scan_args(n, a, fmt, ...)                                           \
  gr_sql_args(n, a, (VALUE *[]){__VA_ARGS__},                                  \
              sizeof((VALUE *[]){__VA_ARGS__}) / sizeof(VALUE *))
#define rb_exc_new_str(...) Qnil
#define rb_iv_set(...) Qnil
#define rb_exc_raise(...) gr_sql_fail()
#endif
#undef rb_str_new_cstr
#define rb_str_new_cstr(s) gr_sql_text(s, strlen(s))

#ifdef GR_SQL_STMT
VALUE gr_sql_hash(void);
void gr_sql_aset(VALUE, const char *, VALUE);
void gr_sql_push(VALUE, VALUE);
#undef RB_TYPE_P
#undef SYMBOL_P
#undef SIZET2NUM
#undef rb_ary_new2
#define rb_ary_new2(n) gr_sql_array(0, NULL)
#define rb_ary_push gr_sql_push
#define SIZET2NUM gr_sql_num
#define RB_TYPE_P(v, t) (gr_sql_type(v) == (t))
#define SYMBOL_P(v) 0
#define rb_hash_new gr_sql_hash
#define rb_hash_aset(h, k, v) gr_sql_aset(h, (const char *)(k), v)
#endif

#ifdef GR_SQL_BACKUP
// Only this translation unit receives a native backup slot as self.
// The VM keeps the two Database objects rooted, never SDK frame addresses.
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(v, type, d, p) ((p) = (type *)(v))
#undef RB_OBJ_WRITE
#define RB_OBJ_WRITE(self, slot, value) (*(slot) = Qnil)
#define rb_sqlite3_push_callback_frame(x) ((void)(x))
#define rb_sqlite3_pop_callback_frame(x) 0
static VALUE initialize(VALUE, VALUE, VALUE, VALUE, VALUE);
static VALUE step(VALUE, VALUE);
static VALUE remaining(VALUE);
static VALUE pagecount(VALUE);
static VALUE finish(VALUE);
void gr_backup_init(void *slot, VALUE dst, VALUE dest_name, VALUE src, VALUE src_name) {
    initialize((VALUE)slot, dst, dest_name, src, src_name);
}
VALUE gr_backup_step(void *slot, VALUE n) { return step((VALUE)slot, n); }
VALUE gr_backup_remaining(void *slot) { return remaining((VALUE)slot); }
VALUE gr_backup_pagecount(void *slot) { return pagecount((VALUE)slot); }
void gr_backup_finish(void *slot) { finish((VALUE)slot); }
#endif

#ifdef GR_SQL_STMT
#if SQLITE_VERSION_NUMBER >= 3014000
char *gr_sql_expanded(sqlite3_stmt *);
#define sqlite3_expanded_sql gr_sql_expanded
static VALUE get_expanded_sql(VALUE);
VALUE gr_sql_get_expanded_sql(VALUE id) { return get_expanded_sql(id); }
#endif
int gr_sql_prepare_v2(sqlite3 *, const char *, int, sqlite3_stmt **, const char **);
#define sqlite3_prepare_v2 gr_sql_prepare_v2
int gr_sql_step(sqlite3_stmt *);
#define sqlite3_step gr_sql_step
#endif

#ifdef GR_SQL_AGG
#include "sqlite_aggregate.h"
#endif
