package crawler

import (
	"net/netip"
	"strings"
	"testing"
)

func testRules() Rules {
	return Rules{StartURL: "https://example.com/list", Mode: "list", LinkSelector: ".posts a", NextSelector: "a.next", TitleSelector: "h1", BodySelector: "article", SummarySelector: "meta[name=description]", RemoveSelector: ".ad", MaxPages: 2, MaxArticles: 5, DelayMS: 1000}
}

func TestRulesExtractSanitizedContentAndResolveLinks(t *testing.T) {
	rules := testRules()
	page := Page{URL: "https://example.com/posts/first", HTML: `<html><head><meta name="description" content="摘要"></head><body><h1>标题 <em>一</em></h1><article><p>正文<script>alert(1)</script></p><aside class="ad">广告</aside><img src="../cover.jpg" onerror="alert(1)"><a href="/about">关于</a><iframe src="https://evil.example"></iframe></article></body></html>`}
	result, err := Extract(page, rules)
	if err != nil {
		t.Fatal(err)
	}
	if result.Title != "标题 一" || result.Summary != "摘要" || result.SourceURL != page.URL {
		t.Fatal(result)
	}
	for _, bad := range []string{"<script", "onerror", "广告", "<iframe"} {
		if strings.Contains(result.Body, bad) {
			t.Fatalf("unsafe or excluded content %s: %s", bad, result.Body)
		}
	}
	for _, want := range []string{"https://example.com/cover.jpg", "https://example.com/about", "正文"} {
		if !strings.Contains(result.Body, want) {
			t.Fatalf("missing %s: %s", want, result.Body)
		}
	}
}

func TestListRulesDeduplicateAndConfineURLs(t *testing.T) {
	links, next, err := Links(Page{URL: "https://example.com/list", HTML: `<div class="posts"><a href="/one#x">一</a><a href="/one#other">重复</a><a href="//other.example/a">跨站</a><a href="javascript:alert(1)">脚本</a><a href="/two">二</a><a>无地址</a></div><a class="next" href="?page=2">下一页</a>`}, testRules())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(links, ",") != "https://example.com/one,https://example.com/two" || next != "https://example.com/list?page=2" {
		t.Fatal(links, next)
	}
}

func TestRulesRejectInvalidSelectorsAndEmptyContent(t *testing.T) {
	rules := testRules()
	rules.BodySelector = "["
	if field, err := rules.Validate(); err == nil || field != "body_selector" {
		t.Fatal(field, err)
	}
	rules = testRules()
	rules.DelayMS = 0
	if _, err := rules.Validate(); err == nil {
		t.Fatal("accepted unbounded frequency")
	}
	rules = testRules()
	for _, body := range []string{"<h1>标题</h1>", "<h1>标题</h1><article><script>bad</script></article>", "<h1>" + strings.Repeat("字", 256) + "</h1><article>内容</article>"} {
		if _, err := Extract(Page{URL: rules.StartURL, HTML: body}, rules); err == nil {
			t.Fatal("accepted invalid article")
		}
	}
}

func TestURLNormalizationAndPublicAddresses(t *testing.T) {
	for _, raw := range []string{"file:///etc/passwd", "https://user:pass@example.com/", "http://127.0.0.1", "http://10.0.0.1", "http://169.254.169.254", "http://[::1]", "http://localhost", "http://server.local", "https://example.com:8443/", "http://2130706433", "http://[::ffff:127.0.0.1]"} {
		if _, err := NormalizeURL(raw); err == nil {
			t.Fatalf("accepted %s", raw)
		}
	}
	got, err := NormalizeURL("https://EXAMPLE.com:443/post#section")
	if err != nil || got != "https://example.com/post" {
		t.Fatal(got, err)
	}
	for _, raw := range []string{"8.8.8.8", "1.1.1.1", "2606:4700:4700::1111"} {
		if !publicIP(netip.MustParseAddr(raw)) {
			t.Fatal(raw)
		}
	}
	for _, raw := range []string{"0.0.0.0", "127.0.0.1", "10.1.1.1", "100.64.0.1", "192.0.2.1", "198.18.0.1", "224.0.0.1", "::1", "fc00::1", "fe80::1", "2001:db8::1", "2002:7f00:1::", "::ffff:192.168.1.1"} {
		if publicIP(netip.MustParseAddr(raw)) {
			t.Fatal(raw)
		}
	}
	if _, err := ResolveURL("https://example.com/list", "https://elsewhere.example/article"); err == nil {
		t.Fatal("accepted another origin")
	}
}

func TestNormalizePublicIPv6AndInternationalDomain(t *testing.T) {
	for _, pair := range [][2]string{
		{"https://[2606:4700:4700::1111]:443/post#section", "https://[2606:4700:4700::1111]/post"},
		{"https://例子.com/", "https://xn--fsqu00a.com/"},
	} {
		got, err := NormalizeURL(pair[0])
		if err != nil || got != pair[1] {
			t.Fatalf("%s: got %q, err %v", pair[0], got, err)
		}
	}
}
