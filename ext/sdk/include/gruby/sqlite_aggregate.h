// This header is included only while compiling the upstream aggregator.c.
// SQLite owns one factory per registration. The wrapper's private instance
// list contains native handles, never pointers into a suspended Ruby frame.
#include <stdlib.h>
typedef struct {
  uintptr_t handle;
} gr_agg_instance;
typedef struct {
  uintptr_t slot;
  size_t count;
  gr_agg_instance *items[256];
} gr_agg_factory;

static void rb_sqlite3_aggregator_step(sqlite3_context *, int, sqlite3_value **);
static void rb_sqlite3_aggregator_final(sqlite3_context *);
static void gr_agg_free(void *data) {
  gr_agg_factory *factory = data;
  for (size_t i = 0; i < factory->count; ++i)
    free(factory->items[i]);
  free(factory);
}
int gr_sql_create_aggregate(sqlite3 *db, const char *name, int arity, uintptr_t slot) {
  gr_agg_factory *factory = calloc(1, sizeof(*factory));
  if (!factory)
    return SQLITE_NOMEM;
  factory->slot = slot;
  return sqlite3_create_function_v2(db, name, arity, SQLITE_UTF8, factory, NULL,
                                   rb_sqlite3_aggregator_step,
                                   rb_sqlite3_aggregator_final, gr_agg_free);
}

VALUE gr_sql_protect_aggregate(VALUE (*)(VALUE), VALUE, int *);
void gr_sql_push(VALUE, VALUE);
VALUE gr_sql_agg_new(uintptr_t);
VALUE gr_sql_agg_step(uintptr_t, VALUE);
VALUE gr_sql_agg_final(uintptr_t);

// The C extension uses MRI's zero-initialized Qfalse to mean "not yet
// started" and a distinct Qnil after destruction. These sentinels never
// cross the ABI. SQL NULL is still converted in database.c.
#undef Qfalse
#undef Qnil
#define Qfalse ((VALUE)0)
#define Qnil ((VALUE)4)
#define rb_sqlite3_protect_callback gr_sql_protect_aggregate
#undef rb_cClass
#define rb_cClass ((VALUE)0)
#undef rb_funcall
static VALUE gr_agg_call(VALUE obj, const char *method) {
  if (!obj) // class setup in rb_sqlite3_aggregator_init
    return Qnil;
  if (!strcmp(method, "new")) {
    gr_agg_factory *factory = (gr_agg_factory *)obj;
    if (factory->count == 256)
      gr_sql_fail();
    return gr_sql_agg_new(factory->slot);
  }
  return gr_sql_agg_final(obj);
}
#define rb_funcall(obj, name, argc, ...) gr_agg_call(obj, (const char *)(name))
#define rb_apply(obj, name, args) gr_sql_agg_step(obj, args)

static VALUE gr_agg_alloc(void) {
  gr_agg_instance *item = calloc(1, sizeof(*item));
  if (!item)
    gr_sql_fail();
  return (VALUE)item;
}
#define rb_class_new_instance(...) gr_agg_alloc()
#undef rb_ivar_get
// Private lists use the low bit, which is clear on every SDK VALUE and
// heap allocation. This distinguishes them from argument arrays.
static VALUE gr_agg_get(VALUE obj, const char *field) {
  if (!strcmp(field, "-instances"))
    return obj | 1;
  if (!strcmp(field, "-handler_instance"))
    return ((gr_agg_instance *)obj)->handle;
  return obj;
}
#define rb_ivar_get(obj, id) gr_agg_get(obj, (const char *)(id))
#define rb_ivar_set(obj, id, value) (((gr_agg_instance *)(obj))->handle = (value))
static gr_agg_factory *gr_agg_list(VALUE list) {
  return (gr_agg_factory *)(list & ~(VALUE)1);
}
static void gr_agg_push(VALUE ary, VALUE item) {
  if (ary & 1) {
    gr_agg_factory *factory = gr_agg_list(ary);
    factory->items[factory->count++] = (gr_agg_instance *)item;
  } else {
    gr_sql_push(ary, item);
  }
}
static void gr_agg_remove(VALUE list, long index) {
  gr_agg_factory *factory = gr_agg_list(list);
  free(factory->items[index]);
  factory->items[index] = factory->items[--factory->count];
}
#undef rb_ary_new2
#define rb_ary_new2(n) gr_sql_array(0, NULL)
#define rb_ary_push gr_agg_push
#undef RARRAY_LEN
#undef RARRAY_AREF
#define RARRAY_LEN(ary) ((long)gr_agg_list(ary)->count)
#define RARRAY_AREF(ary, i) ((VALUE)gr_agg_list(ary)->items[i])
#define rb_ary_delete_at gr_agg_remove
#define rb_fatal(...) gr_sql_fail()
