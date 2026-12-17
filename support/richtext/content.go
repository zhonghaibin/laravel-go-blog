package richtext

import (
	"fmt"
	"html"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/microcosm-cc/bluemonday"
	nethtml "golang.org/x/net/html"
)

type Heading struct {
	ID    string `json:"id"`
	Text  string `json:"text"`
	Level int    `json:"level"`
}

type Document struct {
	HTML     string
	Text     string
	Headings []Heading
}

var policy = newPolicy()

func newPolicy() *bluemonday.Policy {
	p := bluemonday.NewPolicy()
	p.AllowElements("p", "br", "h2", "h3", "h4", "strong", "b", "em", "i", "s", "u", "del", "ul", "ol", "li", "blockquote", "pre", "code", "a", "img", "hr")
	p.AllowAttrs("href").OnElements("a")
	p.AllowAttrs("title").OnElements("a", "img")
	p.AllowAttrs("src").Matching(regexp.MustCompile(`(?i)^https?://`)).OnElements("img")
	p.AllowAttrs("alt").OnElements("img")
	p.AllowAttrs("start").Matching(regexp.MustCompile(`^[1-9][0-9]{0,5}$`)).OnElements("ol")
	p.AllowURLSchemes("http", "https", "mailto")
	p.AllowRelativeURLs(false)
	p.RequireNoFollowOnLinks(true)
	p.RequireNoReferrerOnLinks(true)
	p.AddTargetBlankToFullyQualifiedLinks(true)
	return p
}

func Sanitize(body string) string {
	return policy.Sanitize(body)
}

func Render(body, format string) Document {
	safe := "<p>" + strings.ReplaceAll(html.EscapeString(strings.ReplaceAll(body, "\r\n", "\n")), "\n", "<br>") + "</p>"
	if format == "html" {
		safe = Sanitize(body)
	}
	document := Document{Headings: []Heading{}}
	root, err := nethtml.Parse(strings.NewReader(safe))
	if err != nil {
		return document
	}
	var text strings.Builder
	var visit func(*nethtml.Node)
	visit = func(node *nethtml.Node) {
		if node.Type == nethtml.TextNode {
			text.WriteString(node.Data)
		}
		if node.Type == nethtml.ElementNode {
			if node.Data == "img" {
				node.Attr = append(node.Attr, nethtml.Attribute{Key: "loading", Val: "lazy"}, nethtml.Attribute{Key: "referrerpolicy", Val: "no-referrer"})
			}
			switch node.Data {
			case "p", "br", "li", "blockquote", "pre", "h2", "h3", "h4", "hr":
				text.WriteByte(' ')
			}
			if (node.Data == "h2" || node.Data == "h3" || node.Data == "h4") && len(document.Headings) < 100 {
				id := fmt.Sprintf("section-%d", len(document.Headings)+1)
				node.Attr = append(node.Attr, nethtml.Attribute{Key: "id", Val: id})
				document.Headings = append(document.Headings, Heading{ID: id, Text: nodeText(node), Level: int(node.Data[1] - '0')})
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
		if node.Type == nethtml.ElementNode && node.Data != "strong" && node.Data != "em" && node.Data != "a" && node.Data != "code" && node.Data != "u" && node.Data != "s" && node.Data != "b" && node.Data != "i" {
			text.WriteByte(' ')
		}
	}
	visit(root)
	document.Text = strings.Join(strings.FieldsFunc(text.String(), func(r rune) bool { return unicode.IsSpace(r) || r == '\u200b' || r == '\ufeff' }), " ")
	var renderBody func(*nethtml.Node)
	renderBody = func(node *nethtml.Node) {
		if node.Type == nethtml.ElementNode && node.Data == "body" {
			var output strings.Builder
			for child := node.FirstChild; child != nil; child = child.NextSibling {
				_ = nethtml.Render(&output, child)
			}
			document.HTML = output.String()
			return
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			renderBody(child)
		}
	}
	renderBody(root)
	return document
}

func nodeText(node *nethtml.Node) string {
	var output strings.Builder
	var visit func(*nethtml.Node)
	visit = func(n *nethtml.Node) {
		if n.Type == nethtml.TextNode {
			output.WriteString(n.Data)
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(node)
	return strings.Join(strings.Fields(output.String()), " ")
}

func Excerpt(text string, limit int) string {
	if utf8.RuneCountInString(text) <= limit {
		return text
	}
	return string([]rune(text)[:limit]) + "…"
}
