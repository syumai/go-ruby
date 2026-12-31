#ifdef GR_OSSL
#include "mri.h"
#include "ossl.h"
#undef Qnil
#undef Qtrue
#undef Qfalse
#undef RTEST
#undef NIL_P
#define Qnil ((VALUE)0)
#define Qtrue gr_ssl_bool(1)
#define Qfalse gr_ssl_bool(0)
#define NIL_P(v) (!(v))
#define RTEST(v) ((v) == Qtrue)
VALUE gr_ssl_bool(int);
void gr_ssl_register(const char *, void (*)(void));
#define GR_SSL_METHOD(c, n, f, a)                                              \
  do {                                                                         \
    if (!strcmp(#f, "ossl_debug_get") || !strcmp(#f, "ossl_get_errors") ||                                    \
        !strcmp(#f, "ossl_crypto_fixed_length_secure_compare") ||              \
        !strcmp(#f, "ossl_rand_bytes") || !strcmp(#f, "kdf_pbkdf2_hmac") ||    \
        !strcmp(#f, "kdf_scrypt") || !strcmp(#f, "kdf_hkdf") || !strcmp(#f, "ossl_hmac_initialize") ||      \
        !strcmp(#f, "ossl_hmac_update") || !strcmp(#f, "ossl_hmac_digest") ||  \
        !strcmp(#f, "ossl_cipher_initialize") ||                               \
        !strcmp(#f, "ossl_cipher_encrypt") ||                                  \
        !strcmp(#f, "ossl_cipher_decrypt") ||                                  \
        !strcmp(#f, "ossl_cipher_set_iv_length") ||                           \
        !strcmp(#f, "ossl_cipher_pkcs5_keyivgen") ||                          \
        !strcmp(#f, "ossl_cipher_set_padding") ||                             \
        !strcmp(#f, "ossl_cipher_set_key") ||                                  \
        !strcmp(#f, "ossl_cipher_set_iv") ||                                   \
        !strcmp(#f, "ossl_cipher_set_auth_tag") ||                             \
        !strcmp(#f, "ossl_cipher_set_auth_tag_len") ||                         \
        !strcmp(#f, "ossl_cipher_set_ccm_data_len") ||                         \
        !strcmp(#f, "ossl_cipher_set_auth_data") ||                            \
        !strcmp(#f, "ossl_cipher_get_auth_tag") ||                             \
        !strcmp(#f, "ossl_cipher_update") || !strcmp(#f, "ossl_cipher_final")) \
      gr_ssl_register(#f, (void (*)(void))f);                                  \
  } while (0)
#undef rb_define_method
#undef rb_define_module_function
#define rb_define_method GR_SSL_METHOD
#define rb_define_singleton_method GR_SSL_METHOD
#define rb_define_module_function GR_SSL_METHOD
#define rb_attr(...) ((void)0)
#define rb_ext_ractor_safe(...) ((void)0)
void gr_ssl_fail(int) __attribute__((noreturn));
#define rb_raise(...) gr_ssl_fail(0)
#define rb_jump_tag(...) gr_ssl_fail(0)
#undef StringValue
#undef StringValueCStr
#undef RSTRING_PTR
#undef RSTRING_LEN
#undef RSTRING_LENINT
#undef NUM2LEN
#undef NUM2INT
#undef NUM2LONG
#undef rb_str_new
#undef rb_scan_args
VALUE gr_ssl_new(const char *, long);
char *gr_ssl_ptr(VALUE);
long gr_ssl_len(VALUE);
long gr_ssl_num(VALUE);
void gr_ssl_size(VALUE, long);
int gr_ssl_kwargs(VALUE, const ID *, int, int, VALUE *);
int gr_ssl_scan(int, VALUE *, const char *, VALUE **);
#define rb_scan_args(c, a, f, ...)                                             \
  gr_ssl_scan(c, a, f, (VALUE *[]){__VA_ARGS__})
#define rb_get_kwargs gr_ssl_kwargs
#define StringValue(v) (v)
#define StringValueCStr gr_ssl_ptr
#define RSTRING_PTR gr_ssl_ptr
#define RSTRING_LEN gr_ssl_len
#define RSTRING_LENINT(v) ((int)gr_ssl_len(v))
#undef NUM2UINT64T
#define NUM2UINT64T(v) ((uint64_t)gr_ssl_num(v))
#define NUM2LEN gr_ssl_num
#define NUM2INT(v) ((int)gr_ssl_num(v))
#define NUM2LONG gr_ssl_num
#define rb_str_new gr_ssl_new
#define rb_str_set_len gr_ssl_size
#define rb_str_buf_new(n) gr_ssl_new(NULL, n)
#define rb_str_capacity gr_ssl_len
#define rb_str_modify(...) gr_ssl_fail(1)
#define rb_str_modify_expand(...) gr_ssl_fail(1)
#if defined(GR_OSSL_INIT) || defined(GR_OSSL_DIGEST)
VALUE gr_ssl_array(void);
VALUE gr_ssl_push(VALUE, VALUE);
#undef rb_ary_new
#undef rb_ary_push
#undef rb_str_new2
#define rb_ary_new() gr_ssl_array()
#define rb_ary_push gr_ssl_push
#define rb_str_new2(s) gr_ssl_cstr(s)
static inline VALUE gr_ssl_cstr(const char *s) {
  return gr_ssl_new(s, strlen(s));
}
#endif
#ifdef GR_OSSL_INIT
#define rb_eArgError Qnil
#define rb_exc_raise(...) gr_ssl_fail(0)
#define rb_vsprintf(...) Qnil
#define rb_warn(...) ((void)0)
#define rb_exc_new_str(...) Qnil
#define Init_ossl_asn1() ((void)0)
#define Init_ossl_bn() ((void)0)
#define Init_ossl_config() ((void)0)
#define Init_ossl_digest() ((void)0)
#define Init_ossl_engine() ((void)0)
#define Init_ossl_hpke() ((void)0)
#define Init_ossl_ns_spki() ((void)0)
#define Init_ossl_ocsp() ((void)0)
#define Init_ossl_pkcs12() ((void)0)
#define Init_ossl_pkcs7() ((void)0)
#define Init_ossl_pkey() ((void)0)
#define Init_ossl_provider() ((void)0)
#define Init_ossl_ssl() ((void)0)
#define Init_ossl_ts() ((void)0)
#define Init_ossl_x509() ((void)0)
#else
#undef ALLOCV
#undef ALLOCV_END
#define ALLOCV(tmp, n) ((tmp) = gr_ssl_new(NULL, n), (void *)gr_ssl_ptr(tmp))
#define ALLOCV_END(tmp) ((void)(tmp))
#define ossl_err_state_save(es) ((void)(es))
#define ossl_err_state_restore(es) ((void)(es))
#define ossl_nogvl(fn, args, u, ctx, state) (*(state) = 0, fn(args))
#define ossl_clear_error ERR_clear_error
#define rb_obj_is_kind_of(...) 0
const EVP_MD *gr_ssl_md(VALUE, volatile VALUE *);
#define ossl_evp_md_fetch gr_ssl_md
void **gr_ssl_slot(int);
void gr_ssl_reset(void);
void gr_ssl_set(ID, VALUE);
VALUE gr_ssl_get(ID);
#define rb_ivar_set(o, i, v) gr_ssl_set(i, v)
#define rb_attr_get(o, i) gr_ssl_get(i)
#define ossl_want_uninitialized(...) gr_ssl_reset()
#undef RTYPEDDATA_DATA
#undef TypedData_Get_Struct
#undef TypedData_Wrap_Struct
#define TypedData_Wrap_Struct(...) (gr_ssl_fail(1), Qnil)
#ifdef GR_OSSL_CIPHER
#define GR_CIPHER 1
#else
#define GR_CIPHER 0
#endif
#ifdef GR_OSSL_KDF
_Noreturn void gr_kdf_error(const char *);
#define ossl_raise(klass, operation) gr_kdf_error(operation)
#elif defined(GR_OSSL_CIPHER)
#define ossl_raise(klass, ...) gr_ssl_fail(!strcmp(#klass, "eAuthTagError") ? 2 : 1)
#else
#define ossl_raise(...) gr_ssl_fail(GR_CIPHER)
#endif
#ifdef GR_OSSL_CIPHER
// An EVP_CIPHER fetched from the provider is retained separately from
// its EVP_CIPHER_CTX for the duration of the operation.
#undef TypedData_Wrap_Struct
#define TypedData_Wrap_Struct(...) ((VALUE)gr_ssl_slot(2))
#define RTYPEDDATA_DATA(o) (*gr_ssl_slot((o) == (VALUE)gr_ssl_slot(2) ? 2 : 1))
#else
#define RTYPEDDATA_DATA(o) (*gr_ssl_slot(GR_CIPHER))
#endif
#define TypedData_Get_Struct(o, t, d, p) ((p) = (t *)RTYPEDDATA_DATA(o))
#endif
#endif
