// Only borrowed, call-local native objects cross these internal entry
// points. Guest arguments are decoded and type checked in openssl_cert.h.
#include "openssl_api.h"
#undef TypedData_Get_Struct
#define TypedData_Get_Struct(o, t, d, p) ((p) = (t *)(o))
#if defined(GR_OSSL_CERT) || defined(GR_OSSL_REQ)
#define GetPKeyPtr(o) ((EVP_PKEY *)(o))
#define ossl_pkey_check_public_key(k) do { if (EVP_PKEY_missing_parameters(k)) gr_ssl_fail(0); } while (0)
#define GetPrivPKeyPtr(o) ((EVP_PKEY *)(o))
#define GetX509NamePtr(o) ((X509_NAME *)(o))
#define GetX509ExtPtr(o) ((X509_EXTENSION *)(o))
#endif
#ifdef GR_OSSL_CERT
static VALUE ossl_x509_set_version(VALUE, VALUE);
static VALUE ossl_x509_set_subject(VALUE, VALUE);
static VALUE ossl_x509_set_issuer(VALUE, VALUE);
static VALUE ossl_x509_add_extension(VALUE, VALUE);
static VALUE ossl_x509_sign(VALUE, VALUE, VALUE);
static VALUE ossl_x509_verify(VALUE, VALUE);
static VALUE ossl_x509_check_private_key(VALUE, VALUE);
VALUE gr_ssl_output(BIO *);
#define ossl_membio2str gr_ssl_output
static VALUE ossl_x509_to_text(VALUE);
static VALUE ossl_x509_to_der(VALUE);
static VALUE ossl_x509_tbs_bytes(VALUE);
void gr_cert_identity(X509 *cert, VALUE version, X509_NAME *subject, X509_NAME *issuer) {
  ossl_x509_set_version((VALUE)cert, version);
  ossl_x509_set_subject((VALUE)cert, (VALUE)subject);
  ossl_x509_set_issuer((VALUE)cert, (VALUE)issuer);
}
void gr_cert_add(X509 *cert, X509_EXTENSION *ext) {
  ossl_x509_add_extension((VALUE)cert, (VALUE)ext);
}
VALUE gr_cert_op(X509 *cert, int op, EVP_PKEY *key, VALUE digest) {
  VALUE self = (VALUE)cert;
  switch (op) {
    case 0: return ossl_x509_to_der(self);
    case 1:
      ossl_x509_sign(self, (VALUE)key, digest);
      return ossl_x509_to_der(self);
    case 2: return ossl_x509_verify(self, (VALUE)key);
    case 3: return ossl_x509_check_private_key(self, (VALUE)key);
    case 4: return ossl_x509_tbs_bytes(self);
    case 5: return ossl_x509_to_text(self);
    default: gr_ssl_fail(0);
  }
}
#elif defined(GR_OSSL_ATTR)
static VALUE ossl_x509attr_to_der(VALUE);
VALUE gr_attribute_der(X509_ATTRIBUTE *attr) {
  return ossl_x509attr_to_der((VALUE)attr);
}
#elif defined(GR_OSSL_REQ)
#define GetX509AttrPtr(o) ((X509_ATTRIBUTE *)(o))
static VALUE ossl_x509req_set_version(VALUE, VALUE);
static VALUE ossl_x509req_set_subject(VALUE, VALUE);
static VALUE ossl_x509req_set_public_key(VALUE, VALUE);
static VALUE ossl_x509req_sign(VALUE, VALUE, VALUE);
static VALUE ossl_x509req_verify(VALUE, VALUE);
static VALUE ossl_x509req_add_attribute(VALUE, VALUE);
static VALUE ossl_x509req_to_der(VALUE);
void gr_req_fields(X509_REQ *req, VALUE version, X509_NAME *subject, EVP_PKEY *key) {
  ossl_x509req_set_version((VALUE)req, version);
  ossl_x509req_set_subject((VALUE)req, (VALUE)subject);
  ossl_x509req_set_public_key((VALUE)req, (VALUE)key);
}
void gr_req_add(X509_REQ *req, X509_ATTRIBUTE *attr) {
  ossl_x509req_add_attribute((VALUE)req, (VALUE)attr);
}
VALUE gr_req_op(X509_REQ *req, int op, EVP_PKEY *key, VALUE digest) {
  VALUE self = (VALUE)req;
  if (op == 2)
    return ossl_x509req_verify(self, (VALUE)key);
  if (op == 1)
    ossl_x509req_sign(self, (VALUE)key, digest);
  return ossl_x509req_to_der(self);
}
#else
VALUE gr_ssl_output(BIO *);
VALUE gr_ssl_oid(const ASN1_OBJECT *);
VALUE gr_ssl_asn1_string(const ASN1_STRING *);
#define ossl_membio2str gr_ssl_output
#define ossl_asn1obj_to_string gr_ssl_oid
#define asn1str_to_str gr_ssl_asn1_string
// Values with a to_der method are converted in the guest before dispatch.
#define ossl_to_der_if_possible(v) (v)
static VALUE ossl_x509ext_set_oid(VALUE, VALUE);
static VALUE ossl_x509ext_set_value(VALUE, VALUE);
static VALUE ossl_x509ext_set_critical(VALUE, VALUE);
void gr_ext_set(X509_EXTENSION *ext, int field, VALUE value) {
  switch (field) {
    case 0: ossl_x509ext_set_oid((VALUE)ext, value); break;
    case 1: ossl_x509ext_set_value((VALUE)ext, value); break;
    case 2: ossl_x509ext_set_critical((VALUE)ext, value); break;
    default: gr_ssl_fail(0);
  }
}
static VALUE ossl_x509ext_get_oid(VALUE);
static VALUE ossl_x509ext_get_value(VALUE);
static VALUE ossl_x509ext_get_value_der(VALUE);
static VALUE ossl_x509ext_get_critical(VALUE);
static VALUE ossl_x509ext_to_der(VALUE);
VALUE gr_cert_ext_der(X509_EXTENSION *ext) {
  return ossl_x509ext_to_der((VALUE)ext);
}
void gr_cert_ext_fields(X509_EXTENSION *ext, VALUE *out) {
  VALUE self = (VALUE)ext;
  out[0] = ossl_x509ext_to_der(self);
  out[1] = ossl_x509ext_get_oid(self);
  out[2] = ossl_x509ext_get_value(self);
  out[3] = ossl_x509ext_get_value_der(self);
  out[4] = ossl_x509ext_get_critical(self);
}
#endif
