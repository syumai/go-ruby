package internal

import (
	"encoding/base64"
	"encoding/json"
	"github.com/syumai/go-ruby/ext"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/microcosm-cc/bluemonday"
	"github.com/syumai/rubywasm2go/base"
	"golang.org/x/net/html"
)

func railsPolicy() *bluemonday.Policy {
	return bluemonday.UGCPolicy().RequireNoFollowOnLinks(false).RequireNoFollowOnFullyQualifiedLinks(false).AllowAttrs("class").Globally()
}

var htmlPolicy = railsPolicy()

// Preserve quotes in text for ActionView's context-dependent escaping.
// Attribute values and angle brackets remain escaped by the sanitizer.
func railsHTML(input string, attrs []string) string {
	return filteredHTML(input, attrs, nil)
}
func filteredHTML(input string, attrs, tags []string) string {
	// Rails keeps the text inside discarded script and style elements.
	// Escape raw text before the policy sees it so markup stays inert.
	if strings.Contains(input, "<") {
		z := html.NewTokenizer(strings.NewReader(input))
		var out strings.Builder
		rawText := false
		for {
			typ := z.Next()
			if typ == html.ErrorToken {
				break
			}
			if typ == html.StartTagToken || typ == html.EndTagToken {
				raw := string(z.Raw())
				tag, _ := z.TagName()
				if string(tag) == "script" || string(tag) == "style" {
					rawText = typ == html.StartTagToken
					continue
				}
				out.WriteString(raw)
			} else if rawText && typ == html.TextToken {
				out.WriteString(html.EscapeString(string(z.Raw())))
			} else {
				out.Write(z.Raw())
			}
		}
		input = out.String()
	}
	policy := htmlPolicy
	if attrs != nil {
		policy = railsPolicy()
		for _, a := range attrs {
			if a == "target" {
				policy.AllowAttrs("target").OnElements("a")
			}
		}
	}
	z := html.NewTokenizer(strings.NewReader(policy.Sanitize(input)))
	var b strings.Builder
	for {
		typ := z.Next()
		if typ == html.ErrorToken {
			return b.String()
		}
		raw := string(z.Raw())
		var token html.Token
		if typ == html.StartTagToken || typ == html.EndTagToken || typ == html.SelfClosingTagToken {
			token = z.Token()
			if tags != nil && !slices.Contains(tags, token.Data) {
				continue
			}
		}
		if typ == html.TextToken {
			raw = strings.ReplaceAll(strings.ReplaceAll(raw, "&#34;", "\""), "&#39;", "'")
		} else if attrs != nil && (typ == html.StartTagToken || typ == html.SelfClosingTagToken) {
			t := token
			kept := t.Attr[:0]
			for _, a := range t.Attr {
				if slices.Contains(attrs, a.Key) {
					kept = append(kept, a)
				}
			}
			t.Attr = kept
			raw = t.String()
		}
		b.WriteString(raw)
	}
}

var textPolicy = bluemonday.StrictPolicy()

func (r *Reactor) SetSendMail(send func(string, []string, []byte) error) {
	r.files.(*guestFS).sendMail = send
}

type serviceRequest struct {
	Cwd                                                   string
	Stdin                                                 []byte
	From                                                  string
	Recipients                                            []string
	Width, Height                                         int
	Op, HTML, Format, Selector, Mode, Driver, SQL, Action string
	Payload                                               string
	ID, Target                                            int
	Args                                                  []any
	Attributes, Tags                                      []string
}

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
	// stat can run before Ruby has loaded any libraries, including JSON.
	// A raw absolute path (never a JSON object) asks for just the mode.
	var first [1]byte
	if n, _ := src.ReadAt(first[:], 0); n == 1 && first[0] == '/' {
		path, err := io.ReadAll(io.LimitReader(src, 1<<20))
		if err != nil || len(path) == 1<<20 {
			return nil, os.ErrInvalid
		}
		return f.respond(name, flags, f.guestMode(string(path))["value"])
	}
	var q serviceRequest
	dec := json.NewDecoder(io.LimitReader(src, 16<<20))
	dec.UseNumber()
	if err = dec.Decode(&q); err != nil {
		return nil, os.ErrInvalid
	}
	var text string
	switch q.Op {
	case "tcp":
		return f.respond(name, flags, f.tcp.request(q))
	case "fcntl":
		if f.fcntl == nil {
			return f.respond(name, flags, response{"error": "ENOTSUP"})
		}
		return f.respond(name, flags, f.fcntl(q.ID, q.Mode, q.Target))
	case "flock":
		if f.tryFlock == nil {
			return f.respond(name, flags, response{"error": "ENOTSUP"})
		}
		return f.respond(name, flags, f.tryFlock(q.ID, q.Mode))
	case "mkfifo":
		return f.respond(name, flags, f.mkfifoGuest(q.Payload, q.ID))
	case "chmod":
		return f.respond(name, flags, f.chmodGuest(q.Payload, q.ID))
	case "ruby":
		return f.childProcess(name, flags, q)
	case "extension":
		if len(q.Payload) > base64.StdEncoding.EncodedLen(ext.Limit) {
			return f.respond(name, flags, response{"error": "extension input too large"})
		}
		input, e := base64.StdEncoding.DecodeString(q.Payload)
		if e != nil {
			return f.respond(name, flags, response{"error": "invalid extension input"})
		}
		result, e := f.linked.Call(q.Driver, q.ID, input)
		if e != nil {
			return f.respond(name, flags, response{"error": e.Error()})
		}
		return f.respond(name, flags, response{"value": base64.StdEncoding.EncodeToString(result)})
	case "sql":
		return f.respond(name, flags, f.db.run(q.Driver, q.ID, q.Action, q.SQL, q.Args))
	case "smtp":
		if f.sendMail == nil || len(q.Recipients) == 0 || len(q.Recipients) > 100 || len(q.Payload) > 12<<20 {
			return f.respond(name, flags, response{"error": "SMTP disabled or message exceeds limits"})
		}
		message, e := base64.StdEncoding.DecodeString(q.Payload)
		if e != nil || f.sendMail(q.From, q.Recipients, message) != nil {
			return f.respond(name, flags, response{"error": "SMTP delivery failed"})
		}
		return f.respond(name, flags, response{"delivered": true})
	case "variant":
		return f.respond(name, flags, variant(q))
	case "dom":
		return f.respond(name, flags, domQuery(q.HTML, q.Format, q.Mode, q.Selector))
	case "sanitize":
		text = filteredHTML(q.HTML, q.Attributes, q.Tags)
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
	return f.respond(name, flags, map[string]string{"text": text})
}
func (f *guestFS) respond(name string, flags int, reply any) (base.File, error) {
	data, err := json.Marshal(reply)
	if err != nil {
		return nil, err
	}
	if err = f.transport.WriteFile(name, data, 0600); err != nil {
		return nil, err
	}
	return f.transport.OpenFile(name, flags, 0600)
}

// GrubyNative implements the optional synchronous WASI extension hook.
func (f *guestFS) GrubyNative(memory, frame []byte) int32 {
	return f.linked.LinearCall(memory, frame)
}
