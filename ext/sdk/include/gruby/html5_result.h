// The upstream Gumbo parser owns all pointers. Copy bounded diagnostics
// before releasing its output and returning to the guest bridge.
typedef struct {
  int line, column, offset, length;
  char code[80];
} gr_html_issue;
typedef struct {
  int quirks, count, form;
  const char *encoding;
  char doctype[256], failure[128], messages[16384];
  gr_html_issue issues[32];
} gr_html_result;
xmlDocPtr gr_gumbo_doc(const char *, size_t, int, int, int, const char *, int, int, gr_html_result *);
