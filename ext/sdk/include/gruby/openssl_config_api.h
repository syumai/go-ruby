// Only the upstream in-memory parser is reachable. Never call the file
// constructor or load configuration modules in the host process.
#include "openssl_api.h"
_Noreturn void gr_config_error(const char *, ...);
#undef ossl_raise
#define ossl_raise(k, ...) gr_config_error(__VA_ARGS__)
static void config_load_bio(CONF *, BIO *);
void gr_config_load(CONF *config, BIO *input) {
  config_load_bio(config, input);
}
