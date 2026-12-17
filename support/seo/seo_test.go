package seo

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"app/models"
	"go.laravel.com/head"
)

func testSite() Site {
	return Site{Name: "日常随笔", Description: "站点介绍", BaseURL: "https://site.example.com", Image: "https://site.example.com/cover.jpg", Indexable: true}
}

func renderMetadata(t *testing.T, site Site, metadata head.Head) string {
	t.Helper()
	requestURL, _ := url.Parse("https://untrusted.example/posts/42?tracking=1")
	ctx := head.NewContext(t.Context(), head.Config{Defaults: site.Defaults()}, head.Page{Name: site.Name, Root: "https://untrusted.example", URL: requestURL})
	output, err := head.Render(ctx, metadata)
	if err != nil {
		t.Fatal(err)
	}
	return output
}

func TestSEOArticleMetadataUsesCanonicalOriginAndOverrides(t *testing.T) {
	site := testSite()
	now := time.Date(2026, 12, 16, 10, 30, 0, 0, time.UTC)
	post := models.Post{ID: 42, Title: "原标题", Body: "文章正文", Status: models.PostPublished, SEOTitle: "搜索标题", SEODescription: `描述与<script>alert(1)</script>`, CreatedAt: now, UpdatedAt: now}
	output := renderMetadata(t, site, site.Post(post, "作者"))
	for _, expected := range []string{`<title>搜索标题</title>`, `href="https://site.example.com/posts/42"`, `property="og:type" content="article"`, `name="twitter:card" content="summary_large_image"`, `"@type":"Article"`, `"datePublished":"2026-12-16T10:30:00Z"`, `&lt;script&gt;`} {
		if !strings.Contains(output, expected) {
			t.Errorf("missing %q in %s", expected, output)
		}
	}
	if strings.Contains(output, "untrusted.example") || strings.Contains(output, "<script>alert(1)</script>") {
		t.Fatal("untrusted origin or markup leaked into metadata")
	}
	post.SEOTitle, post.SEODescription = "", ""
	fallback := renderMetadata(t, site, site.Post(post, "作者"))
	if !strings.Contains(fallback, "原标题 · 日常随笔") || !strings.Contains(fallback, `name="description" content="文章正文"`) {
		t.Fatal(fallback)
	}
}

func TestSEOPrivateArticlesHaveNoindexAndNoStructuredData(t *testing.T) {
	for _, mode := range []string{"draft", "post_noindex", "site_noindex"} {
		t.Run(mode, func(t *testing.T) {
			site := testSite()
			post := models.Post{ID: 42, Title: "标题", Body: "正文", Status: models.PostPublished}
			if mode == "draft" {
				post.Status = models.PostDraft
			}
			if mode == "post_noindex" {
				post.SEONoindex = true
			}
			if mode == "site_noindex" {
				site.Indexable = false
			}
			output := renderMetadata(t, site, site.Post(post, "作者"))
			if !strings.Contains(output, `name="robots" content="noindex, nofollow"`) || strings.Contains(output, "application/ld+json") {
				t.Fatal(output)
			}
		})
	}
}

func TestSEOListingCanonicalNormalizesAliasesAndFilters(t *testing.T) {
	site := testSite()
	output := renderMetadata(t, site, site.Listing(1, "", ""))
	if !strings.Contains(output, `href="https://site.example.com/"`) {
		t.Fatal(output)
	}
	output = renderMetadata(t, site, site.Listing(2, "技术", "Go"))
	if !strings.Contains(output, `category=%E6%8A%80%E6%9C%AF&amp;page=2&amp;search=Go`) || !strings.Contains(output, `name="robots" content="noindex, follow"`) {
		t.Fatal(output)
	}
}

func TestSEORejectsInvalidConfiguration(t *testing.T) {
	for _, origin := range []string{"", "//example.com", "ftp://example.com", "https://user:secret@example.com", "https://example.com/site", "https://example.com?x=1", "https://example.com?", "https://example.com#fragment", "https://example.com#"} {
		site := testSite()
		site.BaseURL = origin
		if site.Validate() == nil {
			t.Errorf("accepted invalid origin %q", origin)
		}
	}
	site := testSite()
	if err := site.Validate(); err != nil {
		t.Fatal(err)
	}
	site.Image = "javascript:alert(1)"
	if site.Validate() == nil {
		t.Fatal("accepted unsafe image URL")
	}
}

func TestSEOContentPagesUseStableCanonicalAndRespectVisibility(t *testing.T) {
	site := testSite()
	page := models.Page{Title: "关于我们", Slug: "about", Body: "页面介绍正文", Status: models.PagePublished}
	output := renderMetadata(t, site, site.Page(page))
	for _, expected := range []string{"关于我们 · 日常随笔", "页面介绍正文", `href="https://site.example.com/pages/about"`, `"@type":"WebPage"`} {
		if !strings.Contains(output, expected) {
			t.Fatalf("missing %q in %s", expected, output)
		}
	}
	page.SEOTitle, page.SEODescription = "独立搜索标题", "自定义描述"
	output = renderMetadata(t, site, site.Page(page))
	if !strings.Contains(output, "<title>独立搜索标题</title>") || !strings.Contains(output, `content="自定义描述"`) {
		t.Fatal(output)
	}
	for _, mode := range []string{"draft", "page_noindex", "site_noindex"} {
		t.Run(mode, func(t *testing.T) {
			site, page := site, page
			switch mode {
			case "draft":
				page.Status = models.PageDraft
			case "page_noindex":
				page.SEONoindex = true
			case "site_noindex":
				site.Indexable = false
			}
			output := renderMetadata(t, site, site.Page(page))
			if !strings.Contains(output, `name="robots" content="noindex, nofollow"`) || strings.Contains(output, "application/ld+json") {
				t.Fatal(output)
			}
		})
	}
}
