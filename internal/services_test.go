package internal

import (
	"strings"
	"testing"
)

func TestRailsHTML(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`<script><img src=x onerror=alert(1)></script>`, `&lt;img src=x onerror=alert(1)&gt;`},
		{`<a href="javascript:alert(1)" onclick="x">hello</a>`, "hello"},
		{`<b class="greeting">"hello"</b>`, `<b class="greeting">"hello"</b>`},
	} {
		if got := railsHTML(tc.input, nil); got != tc.want {
			t.Errorf("%q became %q, want %q", tc.input, got, tc.want)
		}
	}
	if got := railsHTML(`<a class="x" href="/test" onclick="x">ok</a>`, []string{"href", "onclick"}); strings.Contains(got, "onclick") || strings.Contains(got, "class") || !strings.Contains(got, `href="/test"`) {
		t.Fatal(got)
	}
}

func TestRailsMarkupRestrictions(t *testing.T) {
	got := filteredHTML(`<div><strong class="ok" id="x">world</strong></div>`, []string{"class"}, []string{"strong"})
	if got != `<strong class="ok">world</strong>` {
		t.Fatal(got)
	}
}
