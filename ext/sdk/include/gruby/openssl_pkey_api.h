// Only ossl_pkey_read_generic and its helpers are reachable. The password
// callback receives a bounded SDK byte string and must never read a tty.
#include "mri.h"
#include "ossl.h"
int gr_ssl_password(char *, int, int, void *);
#define ossl_pem_passwd_cb gr_ssl_password
#define ossl_clear_error ERR_clear_error
