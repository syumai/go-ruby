// Both libxml instances retain ownership of their own trees. Only byte
// ranges and bounded diagnostics cross the private schema module boundary.
#include <stddef.h>
typedef struct {
  const char *data;
  size_t size;
  char name[256];
} gr_schema_part;
typedef struct {
  int domain, code, level, line, column;
  char message[512], path[384];
} g_schema_issue;

int gr_schema_run(int, const gr_schema_part *, int, const gr_schema_part *, g_schema_issue *);
static int g_schema_local(xmlNodePtr node, int imports) {
  for (; node; node = node->next) {
    if (node->type != XML_ELEMENT_NODE) continue;
    if (xmlStrEqual(node->name, BAD_CAST "include") ||
        xmlStrEqual(node->name, BAD_CAST "externalRef") ||
        xmlStrEqual(node->name, BAD_CAST "redefine") ||
        xmlStrEqual(node->name, BAD_CAST "override")) return 0;
    for (xmlAttrPtr a = node->properties; a; a = a->next)
      if (xmlStrEqual(a->name, BAD_CAST "schemaLocation") &&
          !(imports && !a->ns && xmlStrEqual(node->name, BAD_CAST "import") &&
            node->ns && xmlStrEqual(node->ns->href, BAD_CAST "http://www.w3.org/2001/XMLSchema")))
        return 0;
    if (!g_schema_local(node->children, imports)) return 0;
  }
  return 1;
}
