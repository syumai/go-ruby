#include <stdint.h>
typedef struct {
  int sign;
  int64_t exponent;
  size_t count;
  uint32_t digits[256];
} gr_decimal;
typedef int (*gr_decimal_op)(const gr_decimal *, const gr_decimal *, gr_decimal *);
void gr_dec_register(gr_decimal_op);
