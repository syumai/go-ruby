package internal

import (
	"github.com/andybalholm/cascadia"
	"github.com/antchfx/htmlquery"
	"github.com/antchfx/xmlquery"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"strings"
)

type domNode struct {
	Name, Text, Markup string
	Attrs              map[string]string
}

func domQuery(input, format, mode, selector string) (reply response) {
	fail := response{"error": "invalid document or unsupported selector"}
	defer func() {
		if recover() != nil {
			reply = fail
		}
	}()
	if len(input) > 4<<20 || len(selector) > 2048 {
		return fail
	}
	nodes := []domNode{}
	size := 0
	appendNode := func(n domNode) bool {
		size += len(n.Markup) + len(n.Text)
		if len(nodes) >= 4096 || size > 12<<20 {
			return false
		}
		nodes = append(nodes, n)
		return true
	}
	if (mode == "fragment" || mode == "tree") && format == "html" {
		// Keep indexes rather than recursively encoding a potentially deep tree.
		root := &html.Node{Type: html.ElementNode, Data: "div", DataAtom: atom.Div}
		if mode == "tree" {
			var err error
			root, err = html.Parse(strings.NewReader(input))
			if err != nil {
				return fail
			}
		} else {
			children, err := html.ParseFragment(strings.NewReader(input), root)
			if err != nil {
				return fail
			}
			for _, v := range children {
				root.AppendChild(v)
			}
		}
		matches := []int{}
		var sel cascadia.Selector
		if selector != "" {
			var err error
			sel, err = cascadia.Compile(selector)
			if err != nil {
				return fail
			}
		}
		parents := []int{}
		var visit func(*html.Node, int) bool
		visit = func(v *html.Node, parent int) bool {
			name := v.Data
			if v.Type == html.TextNode {
				name = "text"
			} else if v.Type == html.CommentNode {
				name = "comment"
			}
			n := domNode{name, htmlquery.InnerText(v), htmlquery.OutputHTML(v, true), map[string]string{}}
			for _, a := range v.Attr {
				n.Attrs[a.Key] = a.Val
			}
			index := len(nodes)
			if sel != nil && v.Type == html.ElementNode && sel.Match(v) {
				matches = append(matches, index)
			}
			if !appendNode(n) {
				return false
			}
			parents = append(parents, parent)
			for child := v.FirstChild; child != nil; child = child.NextSibling {
				if !visit(child, index) {
					return false
				}
			}
			return true
		}
		for v := root.FirstChild; v != nil; v = v.NextSibling {
			if !visit(v, -1) {
				return fail
			}
		}
		return response{"nodes": nodes, "parents": parents, "matches": matches}
	}
	if format == "xml" {
		root, err := xmlquery.Parse(strings.NewReader(input))
		if err != nil {
			return fail
		}
		list := []*xmlquery.Node{root}
		if mode == "xpath" {
			list, err = xmlquery.QueryAll(root, selector)
		} else if mode != "document" {
			return fail
		}
		if err != nil {
			return fail
		}
		for _, v := range list {
			n := domNode{v.Data, v.InnerText(), v.OutputXML(true), map[string]string{}}
			for _, a := range v.Attr {
				n.Attrs[a.Name.Local] = a.Value
			}
			if !appendNode(n) {
				return fail
			}
		}
	} else {
		root, err := html.Parse(strings.NewReader(input))
		if err != nil {
			return fail
		}
		list := []*html.Node{root}
		switch mode {
		case "css":
			sel, err := cascadia.Compile(selector)
			if err != nil {
				return fail
			}
			list = sel.MatchAll(root)
		case "xpath":
			list, err = htmlquery.QueryAll(root, selector)
			if err != nil {
				return fail
			}
		case "document":
		default:
			return fail
		}
		for _, v := range list {
			n := domNode{v.Data, htmlquery.InnerText(v), htmlquery.OutputHTML(v, true), map[string]string{}}
			for _, a := range v.Attr {
				n.Attrs[a.Key] = a.Val
			}
			if !appendNode(n) {
				return fail
			}
		}
	}
	return response{"nodes": nodes}
}
