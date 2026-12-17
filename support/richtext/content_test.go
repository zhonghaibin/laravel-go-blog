package richtext

import (
	"strings"
	"testing"
)

func TestRichTextKeepsFormattingAndRemovesUnsafeContent(t *testing.T) {
	input := `<h2 onclick="bad()">标题</h2><p><strong>加粗</strong><em>斜体</em><u>下划线</u></p><script>bad()</script><iframe src="https://example.com"></iframe><a href="javascript:bad()">文字</a><img src="data:image/svg+xml,unsafe" onerror="bad()"><img src="https://example.com/photo.jpg" alt="说明"><pre><code>fmt.Println("你好")</code></pre>`
	output := Render(input, "html")
	for _, unsafe := range []string{"<script", "<iframe", "onclick", "onerror", "javascript:", "data:image"} {
		if strings.Contains(output.HTML, unsafe) {
			t.Errorf("unsafe content remains: %s", unsafe)
		}
	}
	for _, expected := range []string{`<h2 id="section-1">标题</h2>`, "<strong>加粗</strong>", "<em>斜体</em>", "<u>下划线</u>", "<pre><code>", `src="https://example.com/photo.jpg"`} {
		if !strings.Contains(output.HTML, expected) {
			t.Errorf("formatting lost: %s", expected)
		}
	}
	if len(output.Headings) != 1 || output.Headings[0].Text != "标题" {
		t.Fatalf("unexpected headings: %#v", output.Headings)
	}
}

func TestPlainTextIsNeverInterpretedAsHTML(t *testing.T) {
	output := Render("第一行\n<script>这只是旧文章里的文字</script> & 内容", "plain")
	if strings.Contains(output.HTML, "<script>") || !strings.Contains(output.HTML, "&lt;script&gt;") || !strings.Contains(output.HTML, "<br/>") {
		t.Fatalf("plain text changed into markup: %s", output.HTML)
	}
	if !strings.Contains(output.Text, "这只是旧文章里的文字") {
		t.Fatal("legacy text was lost")
	}
}

func TestRichTextRejectsVisuallyEmptyContent(t *testing.T) {
	for _, input := range []string{"<p><br></p>", "<p>&nbsp;\u200b</p>", "<script>bad()</script>", `<img src="https://example.com/image.png">`} {
		if text := Render(input, "html").Text; text != "" {
			t.Errorf("unexpected text %q for %q", text, input)
		}
	}
}

func TestRichTextLinksAndHeadingsAreSafeAndStable(t *testing.T) {
	input := `<h2 id="user-supplied">第一节</h2><h3>第一节</h3><a href="https://example.com" target="_self">链接</a>`
	output := Render(input, "html")
	if strings.Contains(output.HTML, "user-supplied") || !strings.Contains(output.HTML, `id="section-2"`) || !strings.Contains(output.HTML, "noreferrer") || !strings.Contains(output.HTML, "nofollow") || !strings.Contains(output.HTML, `target="_blank"`) {
		t.Fatalf("unexpected safe HTML: %s", output.HTML)
	}
	if again := Render(output.HTML, "html"); again.HTML != output.HTML {
		t.Fatalf("render is not stable: %s", again.HTML)
	}
}

func TestExcerptCountsChineseCharacters(t *testing.T) {
	if got := Excerpt("这是一段中文摘要", 4); got != "这是一段…" {
		t.Fatalf("unexpected excerpt: %s", got)
	}
}
