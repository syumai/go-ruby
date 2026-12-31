// Per-VM handles. A guest integer is a generation ID, never a pointer.
// Free all remaining statements before releasing the corresponding database.
#include <ruby.h>
#include <sqlite3.h>
// SQLite version-3.49.1 ext/misc/uint.c, statically linked.
// SQLITE_CORE makes the extension use the same SQLite as the connection.
#define SQLITE_CORE 1
#include "sqlite_uint.inc"
#undef SQLITE_CORE
#define G_DB_COUNT 16
#define G_STMT_COUNT 64
#include <sys/types.h>
#include <time.h>
#define SQLITE3_RUBY
typedef pid_t rb_pid_t;
#include <database.h>
#include <statement.h>
#define HAVE_SQLITE3_BACKUP_INIT 1
#include <backup.h>
#define G_BACKUP_COUNT 16
extern void gr_backup_init(void *, uintptr_t, uintptr_t, uintptr_t, uintptr_t);
extern uintptr_t gr_backup_step(void *, uintptr_t);
extern uintptr_t gr_backup_remaining(void *);
extern uintptr_t gr_backup_pagecount(void *);
extern void gr_backup_finish(void *);
// Only a suspended SQLite worker owns these buffers. A nested synchronous
// call copies bytes while its guest memory mapping is valid.
#define G_SQL_TRANSFER_LIMIT (8u << 20)
typedef struct {
  const char *source;
  size_t length, remaining;
  struct g_value result;
  bool accepting;
} g_sql_transfer;
static _Thread_local g_sql_transfer *g_transfer;
static _Thread_local VALUE g_trace_handler, g_authorizer, g_dispatcher;
typedef struct {
  g_sql_transfer transfers[G_DB_COUNT];
  int64_t db_ids[G_DB_COUNT], stmt_ids[G_STMT_COUNT];
  int64_t backup_ids[G_BACKUP_COUNT];
  sqlite3BackupRuby backups[G_BACKUP_COUNT];
  int64_t serial;
  unsigned callback_active;
  const gruby_state *owner[G_DB_COUNT];
  int handlers[G_DB_COUNT];
  int load_enabled[G_DB_COUNT];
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
  rb_sqlite3_backup_finish_all(db, 0);
  if (db->db)
    sqlite3_close_v2(db->db);
  state->handlers[db - state->dbs] = 0;
  state->load_enabled[db - state->dbs] = 0;
  state->db_ids[db - state->dbs] = 0;
  memset(db, 0, sizeof(*db));
}
static void g_sql_free(void *data) {
  g_sql *state = data;
  for (int i = 0; i < G_DB_COUNT; ++i)
    g_sql_close(state, &state->dbs[i]);
}
static g_sql *g_sql_state(void) {
  g_sql *state = gruby_vm_data(sizeof(g_sql), g_sql_free);
  return state;
}
static void g_sql_check_idle(g_sql *state, sqlite3Ruby *db) {
  if (!state->callback_active)
    return;
  // The original worker can still unwrap its own DB during the upstream
  // call. A reentrant SDK invocation always has a separate frame.
  if (db && state->owner[db - state->dbs] == &gruby_sdk_state)
    return;
  // Other connections can run during a suspended callback (including
  // a finalizer). A backup may lock both endpoints. Never enter either
  // side while a worker holds a SQLite mutex.
  int busy = !db || (state->callback_active & (1u << (db - state->dbs)));
  for (int i = 0; !busy && i < G_BACKUP_COUNT; i++)
    busy = state->backups[i].p != NULL;
  if (busy)
    rb_raise(rb_define_class("SQLite3::BusyException", rb_cObject),
             "cannot reenter an active SQLite connection");
}
#define SQL_ERROR rb_define_class("SQLite3::SQLException", rb_cObject)
static sqlite3Ruby *g_sql_db(VALUE v) {
  if (NIL_P(v))
    rb_raise(SQL_ERROR, "cannot use a closed database");
  g_sql *state = g_sql_state();
  int64_t id = NUM2LL(v);
  for (int i = 0; id > 0 && i < G_DB_COUNT; ++i)
    if (state->db_ids[i] == id) {
      g_sql_check_idle(state, &state->dbs[i]);
      return &state->dbs[i];
    }
  rb_raise(SQL_ERROR, "closed database");
}
static sqlite3StmtRuby *g_sql_stmt(VALUE v) {
  g_sql *state = g_sql_state();
  int64_t id = NUM2LL(v);
  for (int i = 0; id > 0 && i < G_STMT_COUNT; ++i)
    if (state->stmt_ids[i] == id) {
      g_sql_check_idle(state, state->stmts[i].db);
      return &state->stmts[i];
    }
  rb_raise(SQL_ERROR, "closed statement");
}
static void g_sql_check(sqlite3 *db, int status) {
  if (status == SQLITE_OK)
    return;
  if ((status & 255) == SQLITE_AUTH)
    rb_raise(rb_define_class("SQLite3::AuthorizationException", rb_cObject),
             "%s", sqlite3_errmsg(db));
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
static g_sql_transfer *g_sql_pending(VALUE id) {
  g_sql *state = g_sql_state();
  int64_t key = NUM2LL(id);
  for (int i = 0; i < G_DB_COUNT; i++)
    if (key > 0 && (state->callback_active & (1u << i)) && state->db_ids[i] == key)
      return &state->transfers[i];
  rb_raise(SQL_ERROR, "no suspended SQLite callback");
}
static VALUE g_sql_receive(VALUE mod, VALUE id, VALUE buffer) {
  g_sql_transfer *t = g_sql_pending(id);
  rb_str_modify(buffer);
  if (!t->source || !buffer->borrowed || buffer->len != t->length)
    rb_raise(SQL_ERROR, "unexpected SQLite callback buffer");
  memcpy(buffer->ptr, t->source, t->length);
  t->source = NULL;
  return Qnil;
}
static VALUE g_sql_supply(VALUE mod, VALUE id, VALUE value) {
  g_sql_transfer *t = g_sql_pending(id);
  Check_Type(value, T_STRING);
  if (!t->accepting || t->result.ptr || !value->borrowed ||
      value->len > G_SQL_TRANSFER_LIMIT || value->len > t->remaining)
    rb_raise(SQL_ERROR, "invalid or oversized SQLite callback result");
  char *copy = malloc(value->len + 1);
  if (!copy)
    g_fail();
  memcpy(copy, value->ptr, value->len);
  copy[value->len] = 0;
  t->remaining -= value->len;
  t->result = (struct g_value){.type = T_STRING, .ptr = copy,
      .len = value->len, .capacity = value->len, .encoding = value->encoding};
  return Qnil;
}
static VALUE g_sql_string(const char *p, long n, bool text) {
  if (g_transfer && n > 0 && (size_t)n + gruby_sdk_state.offset > 24576) {
    if (!p || n > G_SQL_TRANSFER_LIMIT || (size_t)n > g_transfer->remaining)
      g_fail();
    g_transfer->remaining -= n;
    g_transfer->source = p;
    g_transfer->length = n;
    VALUE ref = rb_funcall(g_dispatcher, "__sql_receive", 2, g_num(n), text ? Qtrue : Qfalse);
    if (g_transfer->source || TYPE(ref) != 'o')
      g_fail();
    return ref;
  }
  return text ? rb_utf8_str_new(p, n) : rb_str_new(p, n);
}
uintptr_t gr_sql_text(const char *p, long n) {
  return (uintptr_t)g_sql_string(p, n, true);
}
uintptr_t gr_sql_blob(const char *p, long n) {
  return (uintptr_t)g_sql_string(p, n, false);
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
static sql_fn2 call_enable_load_extension, call_load_extension_internal;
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
  if (!strcmp(name, "enable_load_extension"))
    call_enable_load_extension = (sql_fn2)fn;
  if (!strcmp(name, "load_extension_internal"))
    call_load_extension_internal = (sql_fn2)fn;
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
extern int gr_sql_authorize(void *, int, const char *, const char *,
                            const char *, const char *);
// Set only while preparing a fixed memory-only schema command. The
// schema name is a bound parameter, never SQL or a host filename.
static _Thread_local sqlite3Ruby *g_schema_target;
// No host paths, virtual tables, external functions or disk-backed scratch.
static int g_sql_auth(void *ctx, int op, const char *a, const char *b,
                      const char *db, const char *origin) {
  switch (op) {
  case SQLITE_ATTACH:
    if (ctx == g_schema_target && a && !strcmp(a, ":memory:") && !origin)
      return SQLITE_OK;
    // SQLite implements deserialize via a synchronous internal ATTACH x.
    // The gem maintains this counter only inside sqlite3_deserialize.
    // Reentry is prohibited during this interval. Raw guest SQL cannot
    // obtain either exception.
    return ((sqlite3Ruby *)ctx)->deserializing && a && !strcmp(a, "x") &&
                   !b && !db && !origin
               ? SQLITE_OK
               : SQLITE_DENY;
  case SQLITE_DETACH:
    return ctx == g_schema_target && !origin ? SQLITE_OK : SQLITE_DENY;
  case SQLITE_CREATE_VTABLE:
  case SQLITE_DROP_VTABLE:
    return SQLITE_DENY;
  case SQLITE_FUNCTION:
    if (b && !sqlite3_stricmp(b, "load_extension"))
      return SQLITE_DENY;
    break;
  case SQLITE_PRAGMA:
    // Heap limits affect every VM linked to this copy of SQLite.
    if (a && b && (!sqlite3_stricmp(a, "hard_heap_limit") ||
                   !sqlite3_stricmp(a, "soft_heap_limit")))
      return SQLITE_DENY;
    if (a && (!sqlite3_stricmp(a, "temp_store") ||
              !sqlite3_stricmp(a, "temp_store_directory") ||
              !sqlite3_stricmp(a, "data_store_directory") ||
              !sqlite3_stricmp(a, "writable_schema")))
      return SQLITE_DENY;
  }
  // The guest can restrict statements further, never override a denial.
  if (((sqlite3Ruby *)ctx)->authorizer)
    return gr_sql_authorize(ctx, op, a, b, db, origin);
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
    sqlite3_limit(d->db, SQLITE_LIMIT_LENGTH, G_SQL_TRANSFER_LIMIT);
    if (sqlite3_db_config(d->db, SQLITE_DBCONFIG_DEFENSIVE, 1, NULL) != SQLITE_OK ||
        sqlite3_exec(d->db, "PRAGMA temp_store=MEMORY", NULL, NULL, NULL) !=
            SQLITE_OK ||
        sqlite3_set_authorizer(d->db, g_sql_auth, d) != SQLITE_OK) {
      g_sql_close(state, d);
      rb_raise(SQL_ERROR, "SQLite configuration failed");
    }
    return id;
  }
  rb_raise(SQL_ERROR, "too many open databases");
}
static VALUE g_sql_memory_schema(VALUE mod, VALUE db, VALUE schema, VALUE attach) {
  sqlite3Ruby *ctx = g_sql_db(db);
  const char *name = StringValueCStr(schema);
  if (!*name || strlen(name) > 63 || !sqlite3_stricmp(name, "main") ||
      !sqlite3_stricmp(name, "temp"))
    rb_raise(SQL_ERROR, "invalid database name");
  if (!sqlite3_get_autocommit(ctx->db) || ctx->backups || ctx->deserializing)
    rb_raise(rb_define_class("SQLite3::BusyException", rb_cObject),
             "database is busy");

  sqlite3_stmt *stmt = NULL;
  const char *sql = RTEST(attach) ? "ATTACH DATABASE ':memory:' AS ?1"
                                  : "DETACH DATABASE ?1";
  int limit = sqlite3_limit(ctx->db, SQLITE_LIMIT_ATTACHED, 4);
  g_schema_target = ctx;
  int rc = sqlite3_prepare_v2(ctx->db, sql, -1, &stmt, NULL);
  g_schema_target = NULL;
  if (rc == SQLITE_OK)
    rc = sqlite3_bind_text(stmt, 1, name, -1, SQLITE_TRANSIENT);
  if (rc == SQLITE_OK)
    rc = sqlite3_step(stmt);
  int finalized = sqlite3_finalize(stmt);
  sqlite3_limit(ctx->db, SQLITE_LIMIT_ATTACHED, limit);
  g_sql_check(ctx->db, rc == SQLITE_DONE ? finalized : rc);
  return Qnil;
}
static VALUE g_sql_interrupt(VALUE mod, VALUE db) {
  // SQLite explicitly permits interrupt from a different thread. Only
  // inspect the stable VM handle table while the callback worker waits.
  g_sql *state = gruby_vm_data(sizeof(g_sql), g_sql_free);
  int64_t id = NUM2LL(db);
  for (int i = 0; id > 0 && i < G_DB_COUNT; ++i) {
    if (state->db_ids[i] == id && state->dbs[i].db) {
      sqlite3_interrupt(state->dbs[i].db);
      return Qnil;
    }
  }
  rb_raise(SQL_ERROR, "closed database");
}
static VALUE g_sql_error_offset(VALUE mod, VALUE db) {
#if SQLITE_VERSION_NUMBER >= 3038000
  return INT2NUM(sqlite3_error_offset(g_sql_db(db)->db));
#else
  return INT2NUM(-1);
#endif
}
static VALUE g_sql_disconnect(VALUE mod, VALUE db) {
  g_sql *state = g_sql_state();
  sqlite3Ruby *ctx = g_sql_db(db);
  rb_sqlite3_backup_finish_all(ctx, 0);
  // Invalidate the public ID immediately. A live statement still owns
  // its connection and may run callbacks until its own finalization.
  state->db_ids[ctx - state->dbs] = 0;
  if (!sqlite3_next_stmt(ctx->db, NULL))
    g_sql_close(state, ctx);
  return Qnil;
}
static VALUE g_sql_prepare(VALUE mod, VALUE db, VALUE sql) {
  g_sql *state = g_sql_state();
  sqlite3Ruby *ctx = g_sql_db(db);
  REQUIRE_OPEN_DB(ctx);
  Check_Type(sql, T_STRING);
  if (RSTRING_LEN(sql) > 30000 || memchr(sql->ptr, 0, sql->len))
    rb_raise(rb_eArgError, "invalid SQL length or embedded NUL");
  VALUE text = rb_str_new(sql->ptr, (long)sql->len);
  for (int i = 0; i < G_STMT_COUNT; ++i) {
    sqlite3StmtRuby *s = &state->stmts[i];
    // A suspended authorizer owns its slot even before sqlite3_prepare_v2
    // has populated st. Never reuse it for a nested query.
    if (s->st || (s->db && (state->callback_active & (1u << (s->db - state->dbs)))))
      continue;
    memset(s, 0, sizeof(*s));
    s->db = ctx;
    VALUE id = g_num(state->stmt_ids[i] = ++state->serial);
    VALUE rest = prepare(id, db, text);
    if (!s->st) {
      state->stmt_ids[i] = 0;
      memset(s, 0, sizeof(*s));
      id = Qnil;
    }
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
  sqlite3Ruby *db = s->db;
  sqlite3_rb_close(stmt);
  g_sql *state = g_sql_state();
  state->stmt_ids[s - state->stmts] = 0;
  memset(s, 0, sizeof(*s));
  if (!state->db_ids[db - state->dbs] && !sqlite3_next_stmt(db->db, NULL))
    g_sql_close(state, db);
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
extern uintptr_t gr_sql_get_expanded_sql(uintptr_t);
#if SQLITE_VERSION_NUMBER >= 3014000
char *gr_sql_expanded(sqlite3_stmt *stmt) {
  char *text = sqlite3_expanded_sql(stmt);
  if (!text || gruby_sdk_state.count >= 4096 ||
      strlen(text) + gruby_sdk_state.offset + 1 >= sizeof(gruby_sdk_state.strings)) {
    sqlite3_free(text);
    rb_raise(SQL_ERROR, "expanded SQL exceeds SDK limits");
  }
  return text;
}
static VALUE g_sql_expanded_sql(VALUE mod, VALUE stmt) {
  return (VALUE)gr_sql_get_expanded_sql((uintptr_t)stmt);
}
#endif
static VALUE g_sql_get_sql(VALUE mod, VALUE stmt) {
  return (VALUE)call_get_sql((uintptr_t)stmt);
}
static VALUE g_sql_named_params(VALUE mod, VALUE stmt) {
  return (VALUE)call_named_params((uintptr_t)stmt);
}
static VALUE g_sql_database_name(VALUE mod, VALUE stmt, VALUE index) {
  return (VALUE)call_database_name((uintptr_t)stmt, (uintptr_t)index);
}
extern void gr_sql_trace(sqlite3Ruby *, uintptr_t);
extern int gr_sql_create_aggregate(sqlite3 *, const char *, int, uintptr_t);
extern int gr_sql_create_function(sqlite3 *, const char *, int, int, uintptr_t);
extern uintptr_t gr_sql_batch(uintptr_t, uintptr_t, uintptr_t);
void gr_sql_hash_set(uintptr_t hash, uintptr_t key, uintptr_t value) {
  rb_hash_aset((VALUE)hash, (VALUE)key, (VALUE)value);
}
static VALUE g_sql_register_function(VALUE mod, VALUE db, VALUE name, VALUE arity, VALUE flags) {
  g_sql *state = g_sql_state();
  sqlite3Ruby *dest = g_sql_db(db);
  int *count = &state->handlers[dest - state->dbs];
  long long argc = NUM2LL(arity), f = NIL_P(flags) ? SQLITE_UTF8 : NUM2LL(flags);
  Check_Type(name, T_STRING);
  if (!name->len || name->len > 255 || argc < -1 || argc > 127 ||
      f < 0 || (f & ~SQLITE_DETERMINISTIC) < 1 || (f & ~SQLITE_DETERMINISTIC) > 5)
    rb_raise(rb_eArgError, "invalid function registration");
  if (*count >= 4096)
    rb_raise(SQL_ERROR, "too many registered handlers");
  // sqlite3_user_data holds only a nonzero registry index, never a
  // guest object or a pointer into a transient SDK frame.
  int slot = *count + 1;
  const char *key = StringValueCStr(name);
  int status = NIL_P(flags)
      ? gr_sql_create_aggregate(dest->db, key, (int)argc, slot)
      : gr_sql_create_function(dest->db, key, (int)argc, (int)f, slot);
  g_sql_check(dest->db, status);
  *count = slot;
  return INT2NUM(slot);
}
extern int rb_comparator_func(void *, int, const void *, int, const void *);
static VALUE g_sql_register_collation(VALUE mod, VALUE db, VALUE name, VALUE enabled) {
  g_sql *state = g_sql_state();
  sqlite3Ruby *dest = g_sql_db(db);
  int *count = &state->handlers[dest - state->dbs];
  Check_Type(name, T_STRING);
  if (!name->len || name->len > 255)
    rb_raise(rb_eArgError, "invalid collation name");
  if (*count >= 4096 && RTEST(enabled))
    rb_raise(SQL_ERROR, "too many registered handlers");
  int slot = RTEST(enabled) ? *count + 1 : 0;
  g_sql_check(dest->db, sqlite3_create_collation(dest->db, StringValueCStr(name),
              SQLITE_UTF8, (void *)(uintptr_t)slot, slot ? rb_comparator_func : NULL));
  if (slot)
    *count = slot;
  return INT2NUM(slot);
}
uintptr_t gr_sql_agg_new(uintptr_t slot) {
  if (!g_dispatcher)
    g_fail();
  VALUE id = rb_funcall(g_dispatcher, "__sql_new", 1, g_num(slot));
  return (uintptr_t)NUM2LL(id);
}
uintptr_t gr_sql_agg_step(uintptr_t id, uintptr_t args) {
  if (!g_dispatcher)
    g_fail();
  rb_funcall(g_dispatcher, "__sql_step", 2, g_num(id), (VALUE)args);
  return 0;
}
static uintptr_t g_sql_invoke_result(const char *name, uintptr_t slot, VALUE params) {
  if (!g_dispatcher || !g_transfer)
    g_fail();
  g_transfer->accepting = true;
  VALUE args[] = {g_num(slot), params};
  VALUE reply = rb_funcallv(g_dispatcher, name, params ? 2 : 1, args);
  g_transfer->accepting = false;
  return (uintptr_t)(g_transfer->result.ptr ? &g_transfer->result : reply);
}
uintptr_t gr_sql_agg_final(uintptr_t id) {
  return g_sql_invoke_result("__sql_final", id, NULL);
}
uintptr_t gr_sql_apply(uintptr_t slot, uintptr_t params) {
  return g_sql_invoke_result("__sql_function", slot, (VALUE)params);
}
static _Thread_local int g_callback_failed;

uintptr_t gr_sql_invoke(uintptr_t receiver, const char *method, int n,
                        const uintptr_t *args) {
  if (g_dispatcher && n == 2 && !strcmp(method, "compare"))
    return (uintptr_t)rb_funcall(g_dispatcher, rb_intern("__sql_compare"), 3,
                                 g_num(receiver), (VALUE)args[0], (VALUE)args[1]);
  if (!receiver || strcmp(method, "call") || (n != 1 && n != 5))
    g_fail();
  VALUE values[5];
  for (int i = 0; i < n; ++i)
    values[i] = (VALUE)args[i];
  return (uintptr_t)rb_funcallv((VALUE)receiver, n == 1 ? "__sql_trace" : "__sql_authorize", n, values);
}

static void g_sql_clear_transfer(void) {
  if (g_transfer) {
    // Upstream passes SQLITE_TRANSIENT, so SQLite has copied the bytes.
    free(g_transfer->result.ptr);
    *g_transfer = (g_sql_transfer){.remaining = g_transfer->remaining};
  }
}
// A guest raise, throw, cancellation or wire overflow must never longjmp
// across sqlite3_step. Return through SQLite, then unwind the SDK frame.
uintptr_t gr_sql_protect(uintptr_t (*body)(uintptr_t), uintptr_t data, int *failed) {
  jmp_buf guard;
  jmp_buf *previous = gruby_sdk_state.guard;
  *failed = g_callback_failed;
  if (*failed)
    return 0;
  gruby_sdk_state.guard = &guard;
  if (setjmp(guard)) {
    gruby_sdk_state.guard = previous;
    g_sql_clear_transfer();
    *failed = g_callback_failed = 1;
    return 0;
  }
  uintptr_t result = body(data);
  g_sql_clear_transfer();
  gruby_sdk_state.guard = previous;
  return result;
}

// xStep and xFinal consume their arguments synchronously. Reuse the
// temporary arrays and strings once the guest has copied them. A new
// wire reference must survive in case a later response refers to it.
uintptr_t gr_sql_protect_aggregate(uintptr_t (*body)(uintptr_t), uintptr_t data,
                                  int *failed) {
  gruby_state *frame = &gruby_sdk_state;
  size_t count = frame->count, offset = frame->offset;
  int used = frame->used, refs = frame->nrefs;
  uintptr_t result = gr_sql_protect(body, data, failed);
  if (frame->nrefs == refs) {
    frame->count = count;
    frame->offset = offset;
    frame->used = used;
  }
  return result;
}

// Only resumable calls set the thread-local handlers. The arguments
// stay rooted in the guest and are detached before the worker returns.
static sqlite3Ruby *g_sql_enter(g_sql *state, sqlite3 *conn) {
  for (int i = 0; i < G_DB_COUNT; i++) {
    sqlite3Ruby *db = &state->dbs[i];
    if (db->db != conn)
      continue;
    state->callback_active |= 1u << i;
    state->owner[i] = &gruby_sdk_state;
    g_callback_failed = 0;
    if (g_dispatcher) {
      g_transfer = &state->transfers[i];
      // Bound total copies per statement step or batch, including nested SQL functions.
      g_transfer->remaining = 4 * G_SQL_TRANSFER_LIMIT;
    }
    db->authorizer = g_authorizer;
    if (g_trace_handler)
      gr_sql_trace(db, (uintptr_t)g_trace_handler);
    return db;
  }
  g_fail();
}
static void g_sql_leave(g_sql *state, sqlite3Ruby *db) {
  if (g_trace_handler)
    gr_sql_trace(db, 0);
  g_sql_clear_transfer();
  g_transfer = NULL;
  db->authorizer = Qnil;
  state->callback_active &= ~(1u << (db - state->dbs));
  state->owner[db - state->dbs] = NULL;
  if (g_callback_failed)
    g_fail();
}
int gr_sql_prepare_v2(sqlite3 *conn, const char *sql, int n,
                      sqlite3_stmt **stmt, const char **tail) {
  if (!g_authorizer)
    return sqlite3_prepare_v2(conn, sql, n, stmt, tail);
  g_sql *state = g_sql_state();
  sqlite3Ruby *db = g_sql_enter(state, conn);
  int status = sqlite3_prepare_v2(conn, sql, n, stmt, tail);
  g_sql_leave(state, db);
  return status;
}
int gr_sql_step(sqlite3_stmt *stmt) {
  int status = sqlite3_step(stmt);
  if (g_callback_failed)
    g_fail();
  return status;
}
static void g_sql_callbacks(VALUE dispatcher, VALUE flags) {
  int mask = NUM2INT(flags);
  g_dispatcher = dispatcher;
  g_trace_handler = (mask & 1) ? dispatcher : Qnil;
  g_authorizer = (mask & 2) ? dispatcher : Qnil;
}
int gr_sql_exec(sqlite3 *conn, const char *sql,
                int (*callback)(void *, int, char **, char **),
                void *ctx, char **message) {
  g_sql *state = g_sql_state();
  sqlite3Ruby *db = g_sql_enter(state, conn);
  int status = sqlite3_exec(conn, sql, callback, ctx, message);
  if (g_callback_failed && message) {
    sqlite3_free(*message);
    *message = NULL;
  }
  g_sql_leave(state, db);
  return status;
}
static VALUE g_sql_callback_batch(VALUE mod, VALUE db, VALUE sql, VALUE owner, VALUE flags) {
  Check_Type(sql, T_STRING);
  StringValueCStr(sql);
  g_sql_callbacks(owner, flags);
  VALUE hashes = (NUM2INT(flags) & 4) ? Qtrue : Qfalse;
  return (VALUE)gr_sql_batch((uintptr_t)db, (uintptr_t)sql, (uintptr_t)hashes);
}
static VALUE g_sql_callback_step(VALUE mod, VALUE stmt, VALUE owner, VALUE flags) {
  g_sql_callbacks(owner, flags);
  g_sql *state = g_sql_state();
  // Keep the connection reserved through upstream column conversion.
  // A guest allocation can run a finalizer while column pointers are live.
  sqlite3Ruby *db = g_sql_enter(state, g_sql_stmt(stmt)->db->db);
  jmp_buf guard;
  jmp_buf *previous = gruby_sdk_state.guard;
  gruby_sdk_state.guard = &guard;
  if (setjmp(guard)) {
    gruby_sdk_state.guard = previous;
    g_sql_leave(state, db);
    g_fail();
  }
  VALUE row = step(stmt);
  gruby_sdk_state.guard = previous;
  g_sql_leave(state, db);
  return row;
}
static VALUE g_sql_authorized_prepare(VALUE mod, VALUE db, VALUE sql, VALUE auth) {
  g_authorizer = auth;
  return g_sql_prepare(mod, db, sql);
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
static VALUE g_sql_deserialize_body(VALUE db, VALUE data, VALUE schema, sqlite3Ruby *ctx) {
  if (!call_deserialize || sqlite3_libversion_number() < 3054000)
    rb_raise(SQL_ERROR, "SQLite deserialization requires SQLite 3.54 or later");
  if (!NIL_P(schema) && sqlite3_stricmp(StringValueCStr(schema), "main"))
    rb_raise(SQL_ERROR, "only main can be deserialized");
  Check_Type(data, T_STRING);
  if (ctx->backups)
    rb_raise(rb_define_class("SQLite3::BusyException", rb_cObject),
             "cannot deserialize with an unfinished backup");
  if (sqlite3_next_stmt(ctx->db, NULL) || !sqlite3_get_autocommit(ctx->db))
    rb_raise(SQL_ERROR, "database is busy");
  uintptr_t args[] = {(uintptr_t)data, (uintptr_t)schema};
  return (VALUE)call_deserialize(2, args, (uintptr_t)db);
}
static VALUE g_sql_deserialize(VALUE self, VALUE db, VALUE data, VALUE schema) {
  return g_sql_deserialize_body(db, data, schema, g_sql_db(db));
}
// Keep the internal ATTACH exception scoped to the upstream C call.
// The guest tracer can inspect the SQL but cannot reenter the destination.
static VALUE g_sql_traced_deserialize(VALUE self, VALUE db, VALUE data, VALUE schema,
                                      VALUE tracer) {
  g_sql *state = g_sql_state();
  sqlite3Ruby *dest = g_sql_db(db);
  g_trace_handler = tracer;
  g_sql_enter(state, dest->db);
  jmp_buf guard;
  jmp_buf *previous = gruby_sdk_state.guard;
  gruby_sdk_state.guard = &guard;
  if (setjmp(guard)) {
    gruby_sdk_state.guard = previous;
    g_sql_leave(state, dest);
    g_fail();
  }
  VALUE value = g_sql_deserialize_body(db, data, schema, dest);
  gruby_sdk_state.guard = previous;
  g_sql_leave(state, dest);
  return value;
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
// Per-connection permission applies only to bundled initializers. Do not
// change SQLite's SQL-level load_extension setting or inspect host paths.
static int *g_sql_permission(sqlite3 *db) {
  g_sql *state = g_sql_state();
  for (int i = 0; i < G_DB_COUNT; ++i)
    if (db && state->dbs[i].db == db && state->db_ids[i])
      return &state->load_enabled[i];
  rb_raise(SQL_ERROR, "closed database");
}
int gr_sql_enable(sqlite3 *db, int enabled) {
  *g_sql_permission(db) = enabled != 0;
  return SQLITE_OK;
}
int gr_sql_load(sqlite3 *db, const char *name, const char *entry, char **err) {
  *err = NULL;
  if (!*g_sql_permission(db))
    rb_raise(SQL_ERROR, "extension loading is disabled");
  if (entry || strcmp(name, "uint"))
    rb_raise(SQL_ERROR, "unknown bundled SQLite extension");
  return sqlite3_uint_init(db, err, NULL);
}
static VALUE g_sql_enable_load_extension(VALUE self, VALUE db, VALUE enabled) {
  return (VALUE)call_enable_load_extension((uintptr_t)db, (uintptr_t)enabled);
}
static VALUE g_sql_load_extension_internal(VALUE self, VALUE db, VALUE name) {
  Check_Type(name, T_STRING);
  if (memchr(RSTRING_PTR(name), 0, RSTRING_LEN(name)))
    rb_raise(rb_eArgError, "extension name contains null byte");
  // The guest string may be borrowed without a trailing NUL.
  VALUE copy = rb_str_new(RSTRING_PTR(name), RSTRING_LEN(name));
  return (VALUE)call_load_extension_internal((uintptr_t)db, (uintptr_t)copy);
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
static sqlite3BackupRuby *g_sql_backup(VALUE v) {
  g_sql *state = g_sql_state();
  g_sql_check_idle(state, NULL);
  int64_t id = NUM2LL(v);
  for (int i = 0; id > 0 && i < G_BACKUP_COUNT; ++i)
    if (state->backup_ids[i] == id && state->backups[i].p)
      return &state->backups[i];
  return NULL;
}
static sqlite3BackupRuby *g_require_backup(VALUE v) {
  sqlite3BackupRuby *b = g_sql_backup(v);
  if (!b)
    rb_raise(rb_define_class("SQLite3::Exception", rb_cObject),
             "cannot use a closed backup");
  return b;
}
static VALUE g_sql_backup_init(VALUE mod, VALUE dst, VALUE dest_name, VALUE src,
                               VALUE src_name) {
  g_sql *state = g_sql_state();
  g_sql_check_idle(state, NULL);
  StringValueCStr(dest_name);
  StringValueCStr(src_name);
  g_sql_db(src);
  sqlite3Ruby *d = g_sql_db(dst);
  if (d->deserializing)
    rb_raise(rb_define_class("SQLite3::BusyException", rb_cObject),
             "cannot backup to a connection during deserialize");
  for (int i = 0; i < G_BACKUP_COUNT; ++i) {
    sqlite3BackupRuby *b = &state->backups[i];
    if (b->p)
      continue;
    VALUE id = g_num(++state->serial);
    gr_backup_init(b, (uintptr_t)dst, (uintptr_t)dest_name, (uintptr_t)src,
                   (uintptr_t)src_name);
    state->backup_ids[i] = state->serial;
    return id;
  }
  rb_raise(SQL_ERROR, "too many open backups");
}
static VALUE g_sql_backup_step(VALUE mod, VALUE v, VALUE pages) {
  long long n = NUM2LL(pages);
  if (n < INT_MIN || n > INT_MAX)
    rb_raise(rb_define_class("RangeError", rb_cObject), "page count out of range");
  return (VALUE)gr_backup_step(g_require_backup(v), (uintptr_t)pages);
}
static VALUE g_sql_backup_remaining(VALUE mod, VALUE v) {
  return (VALUE)gr_backup_remaining(g_require_backup(v));
}
static VALUE g_sql_backup_pagecount(VALUE mod, VALUE v) {
  return (VALUE)gr_backup_pagecount(g_require_backup(v));
}
static VALUE g_sql_backup_finish(VALUE mod, VALUE v) {
  sqlite3BackupRuby *b = g_sql_backup(v);
  if (!b)
    return Qfalse;
  gr_backup_finish(b);
  return Qtrue;
}
// Record the actual declaration from Init_sqlite3_native. The source
// checks both the host Ruby APIs and sqlite3_threadsafe().
static VALUE g_sql_ractor_safe(VALUE self) {
  return sqlite3_threadsafe() ? Qtrue : Qfalse;
}
void gr_sql_ractor_safe(int enabled) {
  if (enabled) {
    VALUE mod = rb_define_module_under(rb_define_module("SQLite3"), "NativeMemory");
    rb_define_singleton_method(mod, "ractor_safe", g_sql_ractor_safe, 0);
  }
}
static VALUE g_sql_packaged_version(VALUE self) {
  if (!sqlite3_compileoption_used("ENABLE_DBSTAT_VTAB") ||
      !sqlite3_compileoption_used("ENABLE_DBPAGE_VTAB") ||
      !sqlite3_compileoption_used("USE_URI") ||
      !sqlite3_compileoption_used("OMIT_LOAD_EXTENSION"))
    rb_raise(rb_eArgError, "incompatible packaged SQLite options");
  return INT2NUM(sqlite3_libversion_number());
}
void gr_sql_packaged(int packaged) {
  if (packaged) {
    VALUE mod = rb_define_module_under(rb_define_module("SQLite3"), "NativeMemory");
    rb_define_singleton_method(mod, "packaged_version", g_sql_packaged_version, 0);
  }
}
extern void Init_sqlite3_native(void);
#undef GRUBY_INIT
#define GRUBY_INIT Init_gruby_sqlite
void Init_gruby_sqlite(void) {
  Init_sqlite3_native();
  VALUE mod =
      rb_define_module_under(rb_define_module("SQLite3"), "NativeMemory");
#define G_SQL_METHOD(fn, n) rb_define_singleton_method(mod, #fn, g_sql_##fn, n)
  G_SQL_METHOD(backup_init, 4);
  G_SQL_METHOD(backup_step, 2);
  G_SQL_METHOD(backup_remaining, 1);
  G_SQL_METHOD(backup_pagecount, 1);
  G_SQL_METHOD(backup_finish, 1);
  G_SQL_METHOD(open, 0);
  G_SQL_METHOD(memory_schema, 3);
  G_SQL_METHOD(disconnect, 1);
  G_SQL_METHOD(interrupt, 1);
  G_SQL_METHOD(error_offset, 1);
  G_SQL_METHOD(prepare, 2);
  G_SQL_METHOD(bind, 3);
  G_SQL_METHOD(receive, 2);
  G_SQL_METHOD(supply, 2);
  G_SQL_METHOD(close_stmt, 1);
  if (call_memused)
    G_SQL_METHOD(memused, 1);
  if (call_stats_as_hash)
    G_SQL_METHOD(stats_as_hash, 1);
#if SQLITE_VERSION_NUMBER >= 3014000
  G_SQL_METHOD(expanded_sql, 1);
#endif
  if (call_get_sql)
    G_SQL_METHOD(get_sql, 1);
  if (call_named_params)
    G_SQL_METHOD(named_params, 1);
  if (call_database_name)
    G_SQL_METHOD(database_name, 2);
  G_SQL_METHOD(step, 1);
  G_SQL_METHOD(register_function, 4);
  G_SQL_METHOD(register_collation, 3);
  gruby_define_callback_method(mod, "callback_batch", g_sql_callback_batch, 4);
  gruby_define_callback_method(mod, "callback_step", g_sql_callback_step, 3);
  gruby_define_callback_method(mod, "authorized_prepare", g_sql_authorized_prepare, 3);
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
  gruby_define_callback_method(mod, "traced_deserialize", g_sql_traced_deserialize, 4);
  G_SQL_METHOD(set_statement_timeout, 2);
  G_SQL_METHOD(set_extended_result_codes, 2);
  G_SQL_METHOD(enable_load_extension, 2);
  G_SQL_METHOD(load_extension_internal, 2);
  G_SQL_METHOD(set_busy_timeout, 2);
}
