package crawler

import (
	"errors"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/andybalholm/cascadia"
	"golang.org/x/net/html"

	"app/lang"
	"app/support/richtext"
)

type Rules struct {
	StartURL        string `json:"start_url"`
	Mode            string `json:"mode"`
	LinkSelector    string `json:"link_selector"`
	NextSelector    string `json:"next_selector"`
	TitleSelector   string `json:"title_selector"`
	BodySelector    string `json:"body_selector"`
	SummarySelector string `json:"summary_selector"`
	RemoveSelector  string `json:"remove_selector"`
	MaxPages        int    `json:"max_pages"`
	MaxArticles     int    `json:"max_articles"`
	DelayMS         int    `json:"delay_ms"`
}

type State struct {
	NextURL     string   `json:"next_url"`
	SeenPages   []string `json:"seen_pages"`
	ArticleURLs []string `json:"article_urls"`
	Cursor      int      `json:"cursor"`
}

type Article struct {
	SourceURL string `json:"source_url"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	Summary   string `json:"summary"`
}

func (rules Rules) Validate() (string, error) {
	if _, err := NormalizeURL(rules.StartURL); err != nil {
		return "start_url", err
	}
	if rules.Mode != "list" && rules.Mode != "article" {
		return "mode", errors.New(lang.Text("crawlers.mode_invalid"))
	}
	if rules.MaxPages < 1 || rules.MaxPages > 10 || rules.MaxArticles < 1 || rules.MaxArticles > 50 || rules.DelayMS < 500 || rules.DelayMS > 10000 {
		return "max_articles", errors.New(lang.Text("crawlers.limits_invalid"))
	}
	for _, field := range []struct {
		name, value string
		required    bool
	}{
		{"link_selector", rules.LinkSelector, rules.Mode == "list"}, {"next_selector", rules.NextSelector, false},
		{"title_selector", rules.TitleSelector, true}, {"body_selector", rules.BodySelector, true},
		{"summary_selector", rules.SummarySelector, false}, {"remove_selector", rules.RemoveSelector, false},
	} {
		if strings.TrimSpace(field.value) == "" {
			if field.required {
				return field.name, errors.New(lang.Text("crawlers.selector_required"))
			}
			continue
		}
		if len(field.value) > 500 {
			return field.name, errors.New(lang.Text("crawlers.selector_invalid"))
		}
		if _, err := cascadia.Compile(field.value); err != nil {
			return field.name, errors.New(lang.Text("crawlers.selector_invalid"))
		}
	}
	return "", nil
}

func Links(page Page, rules Rules) ([]string, string, error) {
	root, err := html.Parse(strings.NewReader(page.HTML))
	if err != nil {
		return nil, "", err
	}
	selector, err := cascadia.Compile(rules.LinkSelector)
	if err != nil {
		return nil, "", errors.New(lang.Text("crawlers.selector_invalid"))
	}
	links := []string{}
	seen := map[string]bool{}
	for _, node := range selector.MatchAll(root) {
		href := attribute(node, "href")
		if href == "" {
			continue
		}
		link, err := ResolveURL(page.URL, href)
		if err != nil || seen[link] {
			continue
		}
		seen[link] = true
		links = append(links, link)
		if len(links) >= rules.MaxArticles {
			break
		}
	}
	next := ""
	if rules.NextSelector != "" {
		selected, err := cascadia.Compile(rules.NextSelector)
		if err != nil {
			return nil, "", errors.New(lang.Text("crawlers.selector_invalid"))
		}
		if node := selected.MatchFirst(root); node != nil {
			if href := attribute(node, "href"); href != "" {
				next, _ = ResolveURL(page.URL, href)
			}
		}
	}
	return links, next, nil
}

func Extract(page Page, rules Rules) (Article, error) {
	if _, err := rules.Validate(); err != nil {
		return Article{}, err
	}
	root, err := html.Parse(strings.NewReader(page.HTML))
	if err != nil {
		return Article{}, err
	}
	titleRule, _ := cascadia.Compile(rules.TitleSelector)
	bodyRule, _ := cascadia.Compile(rules.BodySelector)
	titleNode, bodyNode := titleRule.MatchFirst(root), bodyRule.MatchFirst(root)
	if titleNode == nil || bodyNode == nil {
		return Article{}, errors.New(lang.Text("crawlers.content_missing"))
	}
	title := nodeText(titleNode)
	summary := ""
	if rules.SummarySelector != "" {
		rule, _ := cascadia.Compile(rules.SummarySelector)
		if node := rule.MatchFirst(root); node != nil {
			summary = nodeText(node)
			if node.Data == "meta" {
				summary = attribute(node, "content")
			}
		}
	}
	if rules.RemoveSelector != "" {
		rule, _ := cascadia.Compile(rules.RemoveSelector)
		for _, node := range rule.MatchAll(bodyNode) {
			if node == bodyNode {
				return Article{}, errors.New(lang.Text("crawlers.content_missing"))
			}
			if node.Parent != nil {
				node.Parent.RemoveChild(node)
			}
		}
	}
	base, err := NormalizeURL(page.URL)
	if err != nil {
		return Article{}, err
	}
	var rewrite func(*html.Node)
	rewrite = func(node *html.Node) {
		if node.Type == html.ElementNode {
			for i := range node.Attr {
				if node.Attr[i].Key == "href" || node.Attr[i].Key == "src" {
					// Content links may point to another public website; only fetched links are confined to the source.
					resolved := resolveContentURL(base, node.Attr[i].Val)
					node.Attr[i].Val = resolved
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			rewrite(child)
		}
	}
	rewrite(bodyNode)
	var content strings.Builder
	if err := html.Render(&content, bodyNode); err != nil {
		return Article{}, err
	}
	body := richtext.Sanitize(content.String())
	document := richtext.Render(body, "html")
	if title == "" || utf8.RuneCountInString(title) > 255 || document.Text == "" || utf8.RuneCountInString(document.Text) > 60000 || utf8.RuneCountInString(body) > 200000 {
		return Article{}, errors.New(lang.Text("crawlers.content_invalid"))
	}
	if summary == "" {
		summary = document.Text
	}
	return Article{SourceURL: page.URL, Title: title, Body: body, Summary: strings.TrimSuffix(richtext.Excerpt(strings.TrimSpace(summary), 299), "…")}, nil
}

func resolveContentURL(base, value string) string {
	root, err := url.Parse(base)
	if err != nil {
		return ""
	}
	ref, err := url.Parse(strings.TrimSpace(value))
	if err != nil {
		return ""
	}
	resolved, err := NormalizeURL(root.ResolveReference(ref).String())
	if err != nil {
		return ""
	}
	return resolved
}

func attribute(node *html.Node, name string) string {
	for _, attr := range node.Attr {
		if attr.Key == name {
			return strings.TrimSpace(attr.Val)
		}
	}
	return ""
}

func nodeText(node *html.Node) string {
	var text strings.Builder
	var visit func(*html.Node)
	visit = func(node *html.Node) {
		if node.Type == html.ElementNode && (node.Data == "script" || node.Data == "style" || node.Data == "noscript") {
			return
		}
		if node.Type == html.TextNode {
			text.WriteString(node.Data)
			text.WriteByte(' ')
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			visit(child)
		}
	}
	visit(node)
	return strings.Join(strings.Fields(text.String()), " ")
}
