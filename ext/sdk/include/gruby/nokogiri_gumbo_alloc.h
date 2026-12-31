// Preincluded only for the two Gumbo translation units that allocate storage.
#include <stdlib.h>
void *gr_gumbo_malloc(size_t);
void *gr_gumbo_realloc(void *, size_t);
void gr_gumbo_free(void *);
#define malloc gr_gumbo_malloc
#define realloc gr_gumbo_realloc
#define free gr_gumbo_free
