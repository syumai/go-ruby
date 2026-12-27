package internal

import (
	"encoding/json"
	"io"
	"os"
	"strings"

	"github.com/microcosm-cc/bluemonday"
	"github.com/syumai/go-ruby/internal/internal/wasm2go/base"
	"golang.org/x/net/html"
)

var htmlPolicy = bluemonday.UGCPolicy()
var textPolicy = bluemonday.StrictPolicy()

// The guest cannot load libxml2. Parse HTML with the Go HTML5 tokenizer.
func (f *guestFS) service(name string, flags int) (base.File, error) {
	if flags&(os.O_WRONLY|os.O_RDWR) != 0 {
		return nil, os.ErrPermission
	}
	src, err := f.transport.OpenFile(".service-in", os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	defer src.Close()
	var q struct{ Op, HTML string }
	if err = json.NewDecoder(io.LimitReader(src, 16<<20)).Decode(&q); err != nil {
		return nil, os.ErrInvalid
	}
	var text string
	switch q.Op {
	case "sanitize":
		text = htmlPolicy.Sanitize(q.HTML)
	case "strip":
		text = textPolicy.Sanitize(q.HTML)
	case "parse":
		doc, e := html.Parse(strings.NewReader(q.HTML))
		if e != nil {
			return nil, e
		}
		var b strings.Builder
		if e = html.Render(&b, doc); e != nil {
			return nil, e
		}
		text = b.String()
	default:
		return nil, os.ErrInvalid
	}
	data, err := json.Marshal(map[string]string{"text": text})
	if err != nil {
		return nil, err
	}
	if err = f.transport.WriteFile(name, data, 0600); err != nil {
		return nil, err
	}
	return f.transport.OpenFile(name, flags, 0600)
}
