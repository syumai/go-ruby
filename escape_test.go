package ruby_test

import (
	"testing"

	ruby "github.com/syumai/go-ruby"
)

func TestCRubyEscapeExtensions(t *testing.T) {
	r, err := ruby.Run(t.Context(), `
    require "cgi/escape"
    value = Object.new
    def value.to_str = "a%20b"
    raise unless CGI.method(:escapeURIComponent).source_location.nil?
    raise unless CGI.escapeURIComponent(value) == "a%2520b"
    raise unless CGI.unescapeURIComponent(value) == "a b"
    raise unless CGI.escapeHTML(%q{<a href="&">}) == "&lt;a href=&quot;&amp;&quot;&gt;"
    raise unless "本<&>".encode("EUC-JP", xml: :text).encode("UTF-8") == "本&lt;&amp;&gt;"
    raise unless %q{"<&}.encode(xml: :attr) == %q{"&quot;&lt;&amp;"}
  `, ruby.Config{})
	if err != nil || r.Status != 0 {
		t.Fatal(r, err)
	}
}
