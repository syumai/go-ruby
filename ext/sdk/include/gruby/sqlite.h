// Per-VM handles. A guest integer is a generation ID, never a pointer.
// Free all remaining statements before releasing the corresponding database.
#include <ruby.h>
#include <sqlite3.h>
#define G_DB_COUNT 16
#define G_STMT_COUNT 64
#include <sys/types.h>
#include <time.h>
#define SQLITE3_RUBY
typedef pid_t rb_pid_t;
#include <database.h>
#include <statement.h>
typedef struct {
  int64_t db_ids[G_DB_COUNT], stmt_ids[G_STMT_COUNT];
  int64_t serial;
  sqlite3Ruby dbs[G_DB_COUNT];
  sqlite3StmtRuby stmts[G_STMT_COUNT];
} g_sql;
static void g_sql_close(g_sql *state, sqlite3Ruby *db) {
  for (int i = 0; i < G_STMT_COUNT; ++i) {
    sqlite3StmtRuby *s = &state->stmts[i];
    if (s->db == db) {
      sqlite3_finalize(s->st);
      state->stmt_ids[i] = 0;
      memset(s, 0, sizeof(*s));
    }
  }
  if (db->db)
    sqlite3_close_v2(db->db);
  state->db_ids[db - state->dbs] = 0;
  memset(db, 0, sizeof(*db));
}
static void g_sql_free(void *data) {
  g_sql *state = data;
  for (int i = 0; i < G_DB_COUNT; ++i)
    g_sql_close(state, &state->dbs[i]);
}
static g_sql *g_sql_state(void) {
  return gruby_vm_data(sizeof(g_sql), g_sql_free);
}
#define SQL_ERROR rb_define_class("SQLite3::SQLException", rb_cObject)
static sqlite3Ruby *g_sql_db(VALUE v) {
  if (NIL_P(v))
    rb_raise(SQL_ERROR, "cannot use a closed database");
  g_sql *state = g_sql_state();
  int64_t id = NUM2LL(v);
  for (int i = 0; id > 0 && i < G_DB_COUNT; ++i)
    if (state->db_ids[i] == id)
      return &state->dbs[i];
  rb_raise(SQL_ERROR, "closed database");
}
static sqlite3StmtRuby *g_sql_stmt(VALUE v) {
  g_sql *state = g_sql_state();
  int64_t id = NUM2LL(v);
  for (int i = 0; id > 0 && i < G_STMT_COUNT; ++i)
    if (state->stmt_ids[i] == id)
      return &state->stmts[i];
  rb_raise(SQL_ERROR, "closed statement");
}
static void g_sql_check(sqlite3 *db, int status) {
  if (status == SQLITE_OK)
    return;
  if ((status & 255) == SQLITE_INTERRUPT)
    rb_raise(rb_define_class("SQLite3::InterruptException", rb_cObject), "%s",
             sqlite3_errmsg(db));
  VALUE klass =
      (status & 255) == SQLITE_CONSTRAINT
          ? rb_define_class("SQLite3::ConstraintException", rb_cObject)
          : SQL_ERROR;
  rb_raise(klass, "%s", sqlite3_errmsg(db));
}
#define REQUIRE_OPEN_DB(ctx)                                                   \
  do {                                                                         \
    if (!(ctx)->db)                                                            \
      rb_raise(SQL_ERROR, "closed database");                                  \
  } while (0)
#define REQUIRE_OPEN_STMT(ctx)                                                 \
  do {                                                                         \
    if (!(ctx)->st)                                                            \
      rb_raise(SQL_ERROR, "empty statement");                                  \
  } while (0)
void gr_sql_check(sqlite3 *db, int status) { g_sql_check(db, status); }
_Noreturn void gr_sql_fail(void) {
  rb_raise(SQL_ERROR, "invalid SQLite operation");
}
void *gr_sql_get(uintptr_t v, int db) {
  if (db)
    return g_sql_db((VALUE)v);
  return g_sql_stmt((VALUE)v);
}
uintptr_t gr_sql_bool(int b) { return (uintptr_t)(b ? Qtrue : Qfalse); }
uintptr_t gr_sql_num(long long n) { return (uintptr_t)g_num(n); }
long long gr_sql_long(uintptr_t v) { return NUM2LL((VALUE)v); }
double gr_sql_double(uintptr_t v) { return NUM2DBL((VALUE)v); }
uintptr_t gr_sql_float(double n) { return (uintptr_t)rb_float_new(n); }
char gr_sql_tag(uintptr_t v) { return TYPE((VALUE)v); }
int gr_sql_enc(uintptr_t v) { return g_string((VALUE)v)->encoding; }
long gr_sql_len(uintptr_t v) { return RSTRING_LEN((VALUE)v); }
char *gr_sql_ptr(uintptr_t v) { return RSTRING_PTR((VALUE)v); }
uintptr_t gr_sql_text(const char *p, long n) {
  return (uintptr_t)rb_utf8_str_new(p, n);
}
uintptr_t gr_sql_blob(const char *p, long n) {
  return (uintptr_t)rb_str_new(p, n);
}
uintptr_t gr_sql_array(long n, const uintptr_t *items) {
  VALUE out = rb_ary_new2(n);
  for (long i = 0; i < n; i++)
    rb_ary_push(out, (VALUE)items[i]);
  return (uintptr_t)out;
}
uintptr_t gr_sql_hash(void) { return (uintptr_t)rb_hash_new(); }
void gr_sql_aset(uintptr_t h, const char *key, uintptr_t v) {
  rb_hash_aset((VALUE)h, g_symbol(key), (VALUE)v);
}
void gr_sql_push(uintptr_t a, uintptr_t v) { rb_ary_push((VALUE)a, (VALUE)v); }
typedef uintptr_t (*sql_fn1)(uintptr_t);
static sql_fn1 call_changes;
#define changes(a) ((VALUE)call_changes((uintptr_t)(a)))
static sql_fn1 call_total_changes;
#define total_changes(a) ((VALUE)call_total_changes((uintptr_t)(a)))
static sql_fn1 call_last_insert_row_id;
#define last_insert_row_id(a) ((VALUE)call_last_insert_row_id((uintptr_t)(a)))
static sql_fn1 call_transaction_active_p;
#define transaction_active_p(a)                                                \
  ((VALUE)call_transaction_active_p((uintptr_t)(a)))
static sql_fn1 call_errmsg;
#define errmsg(a) ((VALUE)call_errmsg((uintptr_t)(a)))
static sql_fn1 call_errcode_;
#define errcode_(a) ((VALUE)call_errcode_((uintptr_t)(a)))
static sql_fn1 call_sqlite3_rb_close;
#define sqlite3_rb_close(a) ((VALUE)call_sqlite3_rb_close((uintptr_t)(a)))
static sql_fn1 call_step;
#define step(a) ((VALUE)call_step((uintptr_t)(a)))
static sql_fn1 call_reset_bang;
#define reset_bang(a) ((VALUE)call_reset_bang((uintptr_t)(a)))
static sql_fn1 call_clear_bindings_bang;
#define clear_bindings_bang(a) ((VALUE)call_clear_bindings_bang((uintptr_t)(a)))
static sql_fn1 call_done_p;
#define done_p(a) ((VALUE)call_done_p((uintptr_t)(a)))
static sql_fn1 call_column_count;
#define column_count(a) ((VALUE)call_column_count((uintptr_t)(a)))
static sql_fn1 call_bind_parameter_count;
#define bind_parameter_count(a)                                                \
  ((VALUE)call_bind_parameter_count((uintptr_t)(a)))
typedef uintptr_t (*sql_fn2)(uintptr_t, uintptr_t);
typedef uintptr_t (*sql_var_fn)(int, uintptr_t *, uintptr_t);
static sql_var_fn call_serialize, call_deserialize;
static sql_fn2 call_set_statement_timeout, call_set_extended_result_codes;
static sql_fn2 call_set_busy_timeout;
#define set_busy_timeout(a, b)                                                 \
  ((VALUE)call_set_busy_timeout((uintptr_t)(a), (uintptr_t)(b)))
static sql_fn2 call_column_name;
#define column_name(a, b)                                                      \
  ((VALUE)call_column_name((uintptr_t)(a), (uintptr_t)(b)))
static sql_fn2 call_column_decltype;
#define column_decltype(a, b)                                                  \
  ((VALUE)call_column_decltype((uintptr_t)(a), (uintptr_t)(b)))
typedef uintptr_t (*sql_fn3)(uintptr_t, uintptr_t, uintptr_t);
static sql_fn3 call_prepare;
#define prepare(a, b, c)                                                       \
  ((VALUE)call_prepare((uintptr_t)(a), (uintptr_t)(b), (uintptr_t)(c)))
static sql_fn3 call_bind_param;
#define bind_param(a, b, c)                                                    \
  ((VALUE)call_bind_param((uintptr_t)(a), (uintptr_t)(b), (uintptr_t)(c)))
typedef uintptr_t (*sql_fn4)(uintptr_t, uintptr_t, uintptr_t, uintptr_t);
static sql_fn4 call_rb_sqlite3_open_v2;
#define rb_sqlite3_open_v2(a, b, c, d)                                         \
  ((VALUE)call_rb_sqlite3_open_v2((uintptr_t)(a), (uintptr_t)(b),              \
                                  (uintptr_t)(c), (uintptr_t)(d)))
static sql_fn1 call_memused;
static sql_fn1 call_stats_as_hash;
static sql_fn1 call_get_sql;
static sql_fn1 call_named_params;
static sql_fn2 call_database_name;
void gr_sql_register(const char *name, void (*fn)(void)) {
  if (!strcmp(name, "database_name"))
    call_database_name = (sql_fn2)fn;
  if (!strcmp(name, "named_params"))
    call_named_params = (sql_fn1)fn;
  if (!strcmp(name, "get_sql"))
    call_get_sql = (sql_fn1)fn;
  if (!strcmp(name, "stats_as_hash"))
    call_stats_as_hash = (sql_fn1)fn;
  if (!strcmp(name, "memused"))
    call_memused = (sql_fn1)fn;
  if (!strcmp(name, "changes"))
    call_changes = (sql_fn1)fn;
  if (!strcmp(name, "total_changes"))
    call_total_changes = (sql_fn1)fn;
  if (!strcmp(name, "last_insert_row_id"))
    call_last_insert_row_id = (sql_fn1)fn;
  if (!strcmp(name, "transaction_active_p"))
    call_transaction_active_p = (sql_fn1)fn;
  if (!strcmp(name, "errmsg"))
    call_errmsg = (sql_fn1)fn;
  if (!strcmp(name, "errcode_"))
    call_errcode_ = (sql_fn1)fn;
  if (!strcmp(name, "sqlite3_rb_close"))
    call_sqlite3_rb_close = (sql_fn1)fn;
  if (!strcmp(name, "step"))
    call_step = (sql_fn1)fn;
  if (!strcmp(name, "reset_bang"))
    call_reset_bang = (sql_fn1)fn;
  if (!strcmp(name, "clear_bindings_bang"))
    call_clear_bindings_bang = (sql_fn1)fn;
  if (!strcmp(name, "done_p"))
    call_done_p = (sql_fn1)fn;
  if (!strcmp(name, "column_count"))
    call_column_count = (sql_fn1)fn;
  if (!strcmp(name, "bind_parameter_count"))
    call_bind_parameter_count = (sql_fn1)fn;
  if (!strcmp(name, "serialize"))
    call_serialize = (sql_var_fn)fn;
  if (!strcmp(name, "deserialize"))
    call_deserialize = (sql_var_fn)fn;
  if (!strcmp(name, "set_statement_timeout"))
    call_set_statement_timeout = (sql_fn2)fn;
  if (!strcmp(name, "set_extended_result_codes"))
    call_set_extended_result_codes = (sql_fn2)fn;
  if (!strcmp(name, "set_busy_timeout"))
    call_set_busy_timeout = (sql_fn2)fn;
  if (!strcmp(name, "column_name"))
    call_column_name = (sql_fn2)fn;
  if (!strcmp(name, "column_decltype"))
    call_column_decltype = (sql_fn2)fn;
  if (!strcmp(name, "prepare"))
    call_prepare = (sql_fn3)fn;
  if (!strcmp(name, "bind_param"))
    call_bind_param = (sql_fn3)fn;
  if (!strcmp(name, "rb_sqlite3_open_v2"))
    call_rb_sqlite3_open_v2 = (sql_fn4)fn;
}
// No host paths, virtual tables, external functions or disk-backed scratch.
static int g_sql_auth(void *ctx, int op, const char *a, const char *b,
                      const char *db, const char *origin) {
  switch (op) {
  case SQLITE_ATTACH:
    // SQLite implements deserialize via a synchronous internal ATTACH x.
    // The gem maintains this counter only inside sqlite3_deserialize.
    // No guest SQL or user callbacks run in that interval. Keep the
    // attachment limit at zero, and deny every guest-issued ATTACH.
    return ((sqlite3Ruby *)ctx)->deserializing && a && !strcmp(a, "x") &&
                   !b && !db && !origin
               ? SQLITE_OK
               : SQLITE_DENY;
  case SQLITE_DETACH:
  case SQLITE_CREATE_VTABLE:
  case SQLITE_DROP_VTABLE:
    return SQLITE_DENY;
  case SQLITE_FUNCTION:
    if (b && !sqlite3_stricmp(b, "load_extension"))
      return SQLITE_DENY;
    break;
  case SQLITE_PRAGMA:
    if (a && (!sqlite3_stricmp(a, "temp_store") ||
              !sqlite3_stricmp(a, "temp_store_directory") ||
              !sqlite3_stricmp(a, "data_store_directory") ||
              !sqlite3_stricmp(a, "writable_schema")))
      return SQLITE_DENY;
  }
  return SQLITE_OK;
}
static VALUE g_sql_open(VALUE mod) {
  g_sql *state = g_sql_state();
  for (int i = 0; i < G_DB_COUNT; ++i) {
    sqlite3Ruby *d = &state->dbs[i];
    if (d->db)
      continue;
    VALUE id = g_num(state->db_ids[i] = ++state->serial);
    rb_sqlite3_open_v2(id, rb_str_new_cstr(":memory:"),
                       INT2NUM(SQLITE_OPEN_MEMORY | SQLITE_OPEN_READWRITE |
                               SQLITE_OPEN_CREATE),
                       Qnil);
    sqlite3_limit(d->db, SQLITE_LIMIT_COLUMN, 256);
    sqlite3_limit(d->db, SQLITE_LIMIT_ATTACHED, 0);
    sqlite3_limit(d->db, SQLITE_LIMIT_LENGTH, 65535);
    if (sqlite3_exec(d->db, "PRAGMA temp_store=MEMORY", NULL, NULL, NULL) !=
            SQLITE_OK ||
        sqlite3_set_authorizer(d->db, g_sql_auth, d) != SQLITE_OK) {
      g_sql_close(state, d);
      rb_raise(SQL_ERROR, "SQLite configuration failed");
    }
    return id;
  }
  rb_raise(SQL_ERROR, "too many open databases");
}
static VALUE g_sql_disconnect(VALUE mod, VALUE db) {
  g_sql_close(g_sql_state(), g_sql_db(db));
  return Qnil;
}
static VALUE g_sql_prepare(VALUE mod, VALUE db, VALUE sql) {
  g_sql *state = g_sql_state();
  REQUIRE_OPEN_DB(g_sql_db(db));
  Check_Type(sql, T_STRING);
  if (RSTRING_LEN(sql) > 30000 || memchr(sql->ptr, 0, sql->len))
    rb_raise(rb_eArgError, "invalid SQL length or embedded NUL");
  VALUE text = rb_str_new(sql->ptr, (long)sql->len);
  for (int i = 0; i < G_STMT_COUNT; ++i) {
    sqlite3StmtRuby *s = &state->stmts[i];
    if (s->st)
      continue;
    memset(s, 0, sizeof(*s));
    VALUE id = g_num(state->stmt_ids[i] = ++state->serial);
    VALUE rest = prepare(id, db, text);
    REQUIRE_OPEN_STMT(s);
    return rb_ary_new_from_args(2, id, rest);
  }
  rb_raise(SQL_ERROR, "too many open statements");
}
static VALUE g_sql_bind(VALUE mod, VALUE stmt, VALUE key, VALUE value) {
  if (TYPE(key) == T_STRING) {
    if (key->len < 2 || key->len > 1024 || key->ptr[0] != ':' ||
        memchr(key->ptr, 0, key->len))
      rb_raise(rb_eArgError, "invalid bind name");
    key = rb_str_new(key->ptr, (long)key->len);
  } else if (TYPE(key) != 'i' || NUM2LL(key) <= 0 || NUM2LL(key) > INT_MAX) {
    rb_raise(rb_eArgError, "invalid bind index");
  }
  return bind_param(stmt, key, value);
}
static VALUE g_sql_close_stmt(VALUE mod, VALUE stmt) {
  sqlite3StmtRuby *s = g_sql_stmt(stmt);
  sqlite3_rb_close(stmt);
  g_sql *state = g_sql_state();
  state->stmt_ids[s - state->stmts] = 0;
  memset(s, 0, sizeof(*s));
  return Qnil;
}
#define G_SQL_UNARY(fn)                                                        \
  static VALUE g_sql_##fn(VALUE mod, VALUE v) { return fn(v); }
static VALUE g_sql_memused(VALUE mod, VALUE stmt) {
  return (VALUE)call_memused((uintptr_t)stmt);
}
static VALUE g_sql_stats_as_hash(VALUE mod, VALUE stmt) {
  return (VALUE)call_stats_as_hash((uintptr_t)stmt);
}
static VALUE g_sql_get_sql(VALUE mod, VALUE stmt) {
  return (VALUE)call_get_sql((uintptr_t)stmt);
}
static VALUE g_sql_named_params(VALUE mod, VALUE stmt) {
  return (VALUE)call_named_params((uintptr_t)stmt);
}
static VALUE g_sql_database_name(VALUE mod, VALUE stmt, VALUE index) {
  return (VALUE)call_database_name((uintptr_t)stmt, (uintptr_t)index);
}
G_SQL_UNARY(step)
G_SQL_UNARY(done_p)
G_SQL_UNARY(reset_bang)
G_SQL_UNARY(clear_bindings_bang)
G_SQL_UNARY(bind_parameter_count)
G_SQL_UNARY(column_count)
G_SQL_UNARY(changes)
G_SQL_UNARY(total_changes)
G_SQL_UNARY(last_insert_row_id)
G_SQL_UNARY(transaction_active_p)
G_SQL_UNARY(errmsg)
G_SQL_UNARY(errcode_)
static VALUE g_sql_can_deserialize(VALUE self) {
  return call_serialize && call_deserialize && sqlite3_libversion_number() >= 3054000
             ? Qtrue
             : Qfalse;
}
static VALUE g_sql_serialize(VALUE self, VALUE db, VALUE schema) {
  sqlite3Ruby *ctx = g_sql_db(db);
  const char *name = NIL_P(schema) ? "main" : StringValueCStr(schema);
  if (!call_serialize || sqlite3_db_readonly(ctx->db, name) < 0)
    rb_raise(SQL_ERROR, "unable to serialize database %s", name);
  // Reject oversized images before the gem allocates an owned SQLite
  // buffer. A wire overflow must never jump past sqlite3_free.
#if SQLITE_VERSION_NUMBER >= 3036000 && !defined(SQLITE_OMIT_DESERIALIZE)
  sqlite3_int64 size = -1;
  sqlite3_serialize(ctx->db, name, &size, SQLITE_SERIALIZE_NOCOPY);
  if (size < 0 || size > 64000 || gruby_sdk_state.count > 4080 ||
      (size_t)size + gruby_sdk_state.offset + 16 >= sizeof(gruby_sdk_state.strings))
    rb_raise(SQL_ERROR, "cannot serialize database %s within SDK limits", name);
  uintptr_t args[] = {(uintptr_t)schema};
  return (VALUE)call_serialize(1, args, (uintptr_t)db);
#else
  rb_raise(SQL_ERROR, "SQLite serialization not supported");
#endif
}
static VALUE g_sql_deserialize(VALUE self, VALUE db, VALUE data, VALUE schema) {
  sqlite3Ruby *ctx = g_sql_db(db);
  if (!call_deserialize || sqlite3_libversion_number() < 3054000)
    rb_raise(SQL_ERROR, "SQLite deserialization requires SQLite 3.54 or later");
  if (!NIL_P(schema) && sqlite3_stricmp(StringValueCStr(schema), "main"))
    rb_raise(SQL_ERROR, "only main can be deserialized");
  Check_Type(data, T_STRING);
  if (sqlite3_next_stmt(ctx->db, NULL) || !sqlite3_get_autocommit(ctx->db))
    rb_raise(SQL_ERROR, "database is busy");
  uintptr_t args[] = {(uintptr_t)data, (uintptr_t)schema};
  return (VALUE)call_deserialize(2, args, (uintptr_t)db);
}
static VALUE g_sql_set_statement_timeout(VALUE self, VALUE db, VALUE value) {
  if (!RB_INTEGER_TYPE_P(value) || value->type == 'U' || NUM2LL(value) < 0 ||
      NUM2LL(value) > INT_MAX)
    rb_raise(rb_eArgError, "invalid statement timeout");
  return (VALUE)call_set_statement_timeout((uintptr_t)db, (uintptr_t)value);
}
static VALUE g_sql_set_extended_result_codes(VALUE self, VALUE db, VALUE value) {
  return (VALUE)call_set_extended_result_codes((uintptr_t)db, (uintptr_t)value);
}
static VALUE g_sql_set_busy_timeout(VALUE self, VALUE db, VALUE value) {
  if (!RB_INTEGER_TYPE_P(value) || value->type == 'U' || NUM2LL(value) < 0 ||
      NUM2LL(value) > INT_MAX)
    rb_raise(rb_eArgError, "invalid busy timeout");
  return set_busy_timeout(db, value);
}
static VALUE g_sql_column_name(VALUE mod, VALUE v, VALUE idx) {
  return column_name(v, idx);
}
static VALUE g_sql_column_decltype(VALUE mod, VALUE v, VALUE idx) {
  return column_decltype(v, idx);
}
extern void Init_sqlite3_native(void);
#undef GRUBY_INIT
#define GRUBY_INIT Init_gruby_sqlite
void Init_gruby_sqlite(void) {
  Init_sqlite3_native();
  VALUE mod =
      rb_define_module_under(rb_define_module("SQLite3"), "NativeMemory");
#define G_SQL_METHOD(fn, n) rb_define_singleton_method(mod, #fn, g_sql_##fn, n)
  G_SQL_METHOD(open, 0);
  G_SQL_METHOD(disconnect, 1);
  G_SQL_METHOD(prepare, 2);
  G_SQL_METHOD(bind, 3);
  G_SQL_METHOD(close_stmt, 1);
  if (call_memused)
    G_SQL_METHOD(memused, 1);
  if (call_stats_as_hash)
    G_SQL_METHOD(stats_as_hash, 1);
  if (call_get_sql)
    G_SQL_METHOD(get_sql, 1);
  if (call_named_params)
    G_SQL_METHOD(named_params, 1);
  if (call_database_name)
    G_SQL_METHOD(database_name, 2);
  G_SQL_METHOD(step, 1);
  G_SQL_METHOD(done_p, 1);
  G_SQL_METHOD(reset_bang, 1);
  G_SQL_METHOD(clear_bindings_bang, 1);
  G_SQL_METHOD(bind_parameter_count, 1);
  G_SQL_METHOD(column_count, 1);
  G_SQL_METHOD(column_name, 2);
  G_SQL_METHOD(column_decltype, 2);
  G_SQL_METHOD(changes, 1);
  G_SQL_METHOD(total_changes, 1);
  G_SQL_METHOD(last_insert_row_id, 1);
  G_SQL_METHOD(transaction_active_p, 1);
  G_SQL_METHOD(errmsg, 1);
  G_SQL_METHOD(errcode_, 1);
  G_SQL_METHOD(can_deserialize, 0);
  G_SQL_METHOD(serialize, 2);
  G_SQL_METHOD(deserialize, 3);
  G_SQL_METHOD(set_statement_timeout, 2);
  G_SQL_METHOD(set_extended_result_codes, 2);
  G_SQL_METHOD(set_busy_timeout, 2);
}
