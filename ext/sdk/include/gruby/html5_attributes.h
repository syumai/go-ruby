// HTML permits attribute names that XML consumes as namespace declarations
// or cannot parse at all. Keep such names out of XML syntax. Escape the
// marker itself too, so an author cannot supply an alias for another name.
#define GR_HTML5_ESCAPE "gruby-html5-"
static int g_html5_attribute(xmlAttrPtr attr, int encode) {
  static const char hex[] = "0123456789abcdef";
  const char *name = (const char *)attr->name;
  const size_t marker = sizeof(GR_HTML5_ESCAPE) - 1;
  int escaped = !strncmp(name, GR_HTML5_ESCAPE, marker);
  size_t len = strlen(name);
  char *result;
  if (encode) {
    int declaration = attr->ns && xmlStrEqual(attr->ns->href, BAD_CAST "http://www.w3.org/2000/xmlns/");
    if (attr->ns && !declaration) return 1;
    if (!declaration && !escaped && strcmp(name, "xmlns") && strncmp(name, "xmlns:", 6) &&
        !xmlValidateNCName(attr->name, 0)) return 1;
    const char *prefix = declaration && strcmp(name, "xmlns") ? "xmlns:" : "";
    size_t extra = strlen(prefix);
    if (len > 1048576) return 0;
    result = malloc(marker + 2 * (len + extra) + 1);
    if (!result) return 0;
    memcpy(result, GR_HTML5_ESCAPE, marker);
    char *p = result + marker;
    for (size_t i = 0; i < len + extra; ++i) {
      unsigned char c = i < extra ? prefix[i] : name[i - extra];
      *p++ = hex[c >> 4];
      *p++ = hex[c & 15];
    }
    *p = 0;
    attr->ns = NULL;
  } else {
    if (!escaped || attr->ns) return 1;
    if (len <= marker || (len - marker) % 2) return 0;
    len = (len - marker) / 2;
    result = malloc(len + 1);
    if (!result) return 0;
    for (size_t i = 0; i < len; ++i) {
      const char *a = strchr(hex, name[marker + 2*i]);
      const char *b = strchr(hex, name[marker + 2*i + 1]);
      if (!a || !b) { free(result); return 0; }
      unsigned char c = (unsigned char)((a - hex) * 16 + (b - hex));
      if (c <= 32 || strchr("\"'<>/=", c)) { free(result); return 0; }
      result[i] = (char)c;
    }
    result[len] = 0;
    if (!xmlCheckUTF8(BAD_CAST result)) { free(result); return 0; }
  }
  xmlNodeSetName((xmlNodePtr)attr, BAD_CAST result);
  int ok = xmlStrEqual(attr->name, BAD_CAST result);
  free(result);
  return ok;
}

static int g_html5_attributes(xmlNodePtr node, int encode) {
  if (!node || node->type != XML_ELEMENT_NODE) return 1;
  for (xmlAttrPtr a = node->properties; a; a = a->next)
    if (!g_html5_attribute(a, encode)) return 0;
  for (xmlNodePtr child = node->children; child; child = child->next)
    if (!g_html5_attributes(child, encode)) return 0;
  return 1;
}
