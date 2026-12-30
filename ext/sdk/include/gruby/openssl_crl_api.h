// Only the dispatcher can supply native pointers. No guest handles are
// cast to X509_CRL or X509_REVOKED.
#include "openssl_api.h"
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(o, t, d, p) ((p) = (t *)(o))
#define GetX509ExtPtr(o) ((X509_EXTENSION *)(o))
VALUE gr_revoked_der(const X509_REVOKED *);
#ifdef GR_OSSL_REVOKED
static VALUE ossl_x509revoked_to_der(VALUE);
static VALUE ossl_x509revoked_add_extension(VALUE, VALUE);
VALUE gr_revoked_der(const X509_REVOKED *rev) {
  return ossl_x509revoked_to_der((VALUE)rev);
}
void gr_revoked_add(X509_REVOKED *rev, X509_EXTENSION *ext) {
  ossl_x509revoked_add_extension((VALUE)rev, (VALUE)ext);
}
#else
#define GetX509NamePtr(o) ((X509_NAME *)(o))
#define GetPrivPKeyPtr(o) ((EVP_PKEY *)(o))
#define GetPKeyPtr(o) ((EVP_PKEY *)(o))
#define ossl_pkey_check_public_key(k) do { if (EVP_PKEY_missing_parameters(k)) gr_ssl_fail(0); } while (0)
#define ossl_membio2str gr_ssl_output
VALUE gr_ssl_output(BIO *);
// The upstream lookup consumes its serial and duplicates the result.
// Transfer ownership of a temporary ASN1_INTEGER and return a DER copy.
#define num_to_asn1integer(n, dest) ((ASN1_INTEGER *)(n))
#define ossl_x509revoked_new(rev) gr_revoked_der(rev)
static VALUE ossl_x509crl_set_version(VALUE, VALUE);
static VALUE ossl_x509crl_set_issuer(VALUE, VALUE);
static VALUE ossl_x509crl_add_extension(VALUE, VALUE);
static VALUE ossl_x509crl_by_serial(VALUE, VALUE);
static VALUE ossl_x509crl_sign(VALUE, VALUE, VALUE);
static VALUE ossl_x509crl_verify(VALUE, VALUE);
static VALUE ossl_x509crl_to_der(VALUE);
static VALUE ossl_x509crl_to_text(VALUE);
void gr_crl_set(X509_CRL *crl, VALUE version, X509_NAME *issuer) {
  ossl_x509crl_set_version((VALUE)crl, version);
  ossl_x509crl_set_issuer((VALUE)crl, (VALUE)issuer);
}
void gr_crl_add(X509_CRL *crl, X509_EXTENSION *ext) {
  ossl_x509crl_add_extension((VALUE)crl, (VALUE)ext);
}
VALUE gr_crl_lookup(X509_CRL *crl, ASN1_INTEGER *serial) {
  return ossl_x509crl_by_serial((VALUE)crl, (VALUE)serial);
}
VALUE gr_crl_op(X509_CRL *crl, int op, EVP_PKEY *key, VALUE digest) {
  VALUE self = (VALUE)crl;
  switch (op) {
    case 1: ossl_x509crl_sign(self, (VALUE)key, digest); break;
    case 2: return ossl_x509crl_verify(self, (VALUE)key);
    case 3: break;
    case 4: return ossl_x509crl_to_text(self);
    default: gr_ssl_fail(0);
  }
  return ossl_x509crl_to_der(self);
}
#endif
