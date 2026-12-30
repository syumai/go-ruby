// Per-VM handles. A guest integer is a generation ID, never a pointer.
// Free all remaining statements before releasing the corresponding database.
#include <ruby.h>
#include <sqlite3.h>
#define G_DB_COUNT 16
#define G_STMT_COUNT 64
typedef struct { int64_t id; sqlite3 *db; int flags; } sqlite3Ruby, *sqlite3RubyPtr;
typedef struct {
  int64_t id;
  sqlite3RubyPtr db;
  sqlite3_stmt *st;
  int done_p;
} sqlite3StmtRuby, *sqlite3StmtRubyPtr;
typedef struct {
  int64_t serial;
  sqlite3Ruby dbs[G_DB_COUNT];
  sqlite3StmtRuby stmts[G_STMT_COUNT];
} g_sql;
static void g_sql_close(g_sql *state, sqlite3Ruby *db) {
  for (int i = 0; i < G_STMT_COUNT; ++i) {
    sqlite3StmtRuby *s = &state->stmts[i];
    if (s->db == db) {
      sqlite3_finalize(s->st);
      memset(s, 0, sizeof(*s));
    }
  }
  if (db->db) sqlite3_close_v2(db->db);
  memset(db, 0, sizeof(*db));
}
static void g_sql_free(void *data) {
  g_sql *state = data;
  for (int i = 0; i < G_DB_COUNT; ++i) g_sql_close(state, &state->dbs[i]);
}
static g_sql *g_sql_state(void) {
  return gruby_vm_data(sizeof(g_sql), g_sql_free);
}
#define SQL_ERROR rb_define_class("SQLite3::SQLException", rb_cObject)
static sqlite3Ruby *g_sql_db(VALUE v) {
  g_sql *state = g_sql_state();
  int64_t id = NUM2LL(v);
  for (int i = 0; id > 0 && i < G_DB_COUNT; ++i)
    if (state->dbs[i].id == id) return &state->dbs[i];
  rb_raise(SQL_ERROR, "closed database");
}
static sqlite3StmtRuby *g_sql_stmt(VALUE v) {
  g_sql *state = g_sql_state();
  int64_t id = NUM2LL(v);
  for (int i = 0; id > 0 && i < G_STMT_COUNT; ++i)
    if (state->stmts[i].id == id) return &state->stmts[i];
  rb_raise(SQL_ERROR, "closed statement");
}
static void g_sql_check(sqlite3 *db, int status) {
  if (status == SQLITE_OK) return;
  VALUE klass = (status & 255) == SQLITE_CONSTRAINT ?
      rb_define_class("SQLite3::ConstraintException", rb_cObject) : SQL_ERROR;
  rb_raise(klass, "%s", sqlite3_errmsg(db));
}
#define REQUIRE_OPEN_DB(ctx) do { if (!(ctx)->db) rb_raise(SQL_ERROR, "closed database"); } while (0)
#define REQUIRE_CLOSED_DB(ctx) do { if ((ctx)->db) g_fail(); } while (0)
#define REQUIRE_OPEN_STMT(ctx) do { if (!(ctx)->st) rb_raise(SQL_ERROR, "empty statement"); } while (0)
#define REQUIRE_LIVE_DB(ctx) REQUIRE_OPEN_DB((ctx)->db)
#define SQLITE3_RB_DATABASE_READONLY 1
#define CHECK g_sql_check
#define CHECK_PREPARE(db, status, sql) g_sql_check(db, status)
#define CHECK_MSG(db, status, msg) do { sqlite3_free(msg); rb_raise(SQL_ERROR, "could not open memory database"); } while (0)
#define LL2NUM g_num
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(v, type, desc, var) ((var) = g_sql_db(v))
#include "database_ops.h"

#undef TypedData_Get_Struct
#define TypedData_Get_Struct(v, type, desc, var) ((var) = g_sql_stmt(v))
#define sqlite3_database_unwrap g_sql_db
#define HAVE_SQLITE3_PREPARE_V2 1
#define RSTRING_LENINT(v) ((int)RSTRING_LEN(v))
#define timespecclear(x) ((void)0)
typedef int rb_sqlite3_callback_frame_t;
#define rb_sqlite3_push_callback_frame(x) ((void)(x))
#define rb_sqlite3_pop_callback_frame(x) 0
#define rb_jump_tag(x) g_fail()
typedef int rb_encoding;
#define rb_default_internal_encoding() NULL
#define rb_str_export_to_enc(v,enc) (v)
#define rb_obj_freeze(v) ((void)(v))
#define interned_utf8_cstr rb_utf8_str_new_cstr
#define ALLOCV_N(type, tmp, size) ((tmp) = Qnil, (type[256]){0})
#define ALLOCV_END(tmp) ((void)(tmp))
#define CLASS_OF(v) 0
#define cSqlite3Blob 1
#define rb_enc_get_index(v) ((v)->encoding)
#define rb_ascii8bit_encindex() 's'
#define UTF16_LE_P(v) 0
#define UTF16_BE_P(v) 0
#define UTF8_P(v) 1
#define rb_enc_str_asciionly_p(v) 0
#define rb_str_encode(v, ...) (v)
#define T_BIGNUM 'U'
#define T_FIXNUM 'i'
#define T_FLOAT 'd'
#define FIX2LONG NUM2LL
#define bignum_to_int64(v,n) 0
#define rb_class2name(x) "unsupported value"
#define rb_path2class(x) SQL_ERROR
#define rb_str_plus(a,b) (g_fail(), Qnil)
#include "statement_ops.h"

// No host paths, virtual tables, external functions or disk-backed scratch.
static int g_sql_auth(void *ctx, int op, const char *a, const char *b,
                      const char *db, const char *origin) {
  switch (op) {
  case SQLITE_ATTACH: case SQLITE_DETACH: case SQLITE_CREATE_VTABLE:
  case SQLITE_DROP_VTABLE: return SQLITE_DENY;
  case SQLITE_FUNCTION:
    if (b && !sqlite3_stricmp(b, "load_extension")) return SQLITE_DENY;
    break;
  case SQLITE_PRAGMA:
    if (a && (!sqlite3_stricmp(a,"temp_store") || !sqlite3_stricmp(a,"temp_store_directory") ||
              !sqlite3_stricmp(a,"data_store_directory") || !sqlite3_stricmp(a,"writable_schema")))
      return SQLITE_DENY;
  }
  return SQLITE_OK;
}
static VALUE g_sql_open(VALUE mod) {
  g_sql *state = g_sql_state();
  for (int i = 0; i < G_DB_COUNT; ++i) {
    sqlite3Ruby *d = &state->dbs[i];
    if (d->db) continue;
    VALUE id = g_num(d->id = ++state->serial);
    rb_sqlite3_open_v2(id, rb_str_new_cstr(":memory:"),
        INT2NUM(SQLITE_OPEN_MEMORY | SQLITE_OPEN_READWRITE | SQLITE_OPEN_CREATE), Qnil);
    sqlite3_limit(d->db, SQLITE_LIMIT_COLUMN, 256);
    sqlite3_limit(d->db, SQLITE_LIMIT_ATTACHED, 0);
    sqlite3_limit(d->db, SQLITE_LIMIT_LENGTH, 65535);
    if (sqlite3_exec(d->db, "PRAGMA temp_store=MEMORY", NULL, NULL, NULL) != SQLITE_OK ||
        sqlite3_set_authorizer(d->db, g_sql_auth, NULL) != SQLITE_OK) {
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
    if (s->st) continue;
    memset(s, 0, sizeof(*s));
    VALUE id = g_num(s->id = ++state->serial);
    VALUE rest = prepare(id, db, text);
    REQUIRE_OPEN_STMT(s);
    return rb_ary_new_from_args(2, id, rest);
  }
  rb_raise(SQL_ERROR, "too many open statements");
}
static VALUE g_sql_bind(VALUE mod, VALUE stmt, VALUE key, VALUE value) {
  if (TYPE(key) == T_STRING) {
    if (key->len < 2 || key->len > 1024 || key->ptr[0] != ':' || memchr(key->ptr, 0, key->len))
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
  memset(s, 0, sizeof(*s));
  return Qnil;
}
#define G_SQL_UNARY(fn) static VALUE g_sql_##fn(VALUE mod, VALUE v) { return fn(v); }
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
static VALUE g_sql_set_busy_timeout(VALUE self, VALUE db, VALUE value) {
  if (!RB_INTEGER_TYPE_P(value) || value->type == 'U' || NUM2LL(value) < 0 || NUM2LL(value) > INT_MAX)
    rb_raise(rb_eArgError, "invalid busy timeout");
  return set_busy_timeout(db, value);
}
static VALUE g_sql_column_name(VALUE mod, VALUE v, VALUE idx) { return column_name(v, idx); }
static VALUE g_sql_column_decltype(VALUE mod, VALUE v, VALUE idx) { return column_decltype(v, idx); }
void Init_gruby_sqlite(void) {
  VALUE mod = rb_define_module_under(rb_define_module("SQLite3"), "NativeMemory");
#define G_SQL_METHOD(fn, n) rb_define_singleton_method(mod, #fn, g_sql_##fn, n)
  G_SQL_METHOD(open, 0);
  G_SQL_METHOD(disconnect, 1);
  G_SQL_METHOD(prepare, 2);
  G_SQL_METHOD(bind, 3);
  G_SQL_METHOD(close_stmt, 1);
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
  G_SQL_METHOD(set_busy_timeout, 2);
}
