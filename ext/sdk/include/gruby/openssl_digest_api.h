#define GR_OSSL_DIGEST
#include "openssl_api.h"
// Upstream stores provider-fetched digests in a typed holder. Here its
// lifetime ends with this SDK call, including when initialization fails.
#undef ossl_evp_md_fetch
#define ossl_evp_md_fetch ossl_evp_md_fetch_native
EVP_MD **gr_digest_slot(void);
#undef TypedData_Wrap_Struct
#undef TypedData_Get_Struct
#undef RTYPEDDATA_DATA
#define TypedData_Wrap_Struct(...) ((VALUE)gr_digest_slot())
#define TypedData_Get_Struct(o, t, d, ptr) ((ptr) = (t *)(o))
#define RTYPEDDATA_DATA(o) (*gr_digest_slot())
static VALUE ossl_digest_update(VALUE, VALUE);
static VALUE ossl_digest_finish(VALUE);
#ifdef HAVE_EVP_DIGESTSQUEEZE
static VALUE ossl_digest_squeeze(VALUE, VALUE);
#endif
VALUE gr_digest_finish(EVP_MD_CTX *ctx, VALUE data, VALUE length) {
  ossl_digest_update((VALUE)ctx, data);
  if (NIL_P(length))
    return ossl_digest_finish((VALUE)ctx);
#ifdef HAVE_EVP_DIGESTSQUEEZE
  return ossl_digest_squeeze((VALUE)ctx, length);
#else
  gr_ssl_fail(0);
#endif
}
static VALUE ossl_s_digests(VALUE);
VALUE gr_digests(void) { return ossl_s_digests(Qnil); }
