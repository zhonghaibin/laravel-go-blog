package models_test

import (
	"app/models"
	"strings"
	"testing"
)

func TestPostReadingSummaryDoesNotContainMarkup(t *testing.T) {
	post := models.Post{Body: `<p><strong>` + strings.Repeat("字", 401) + `</strong></p>`, BodyFormat: "html"}.ForReading()
	if strings.Contains(post.Excerpt, "<") || post.ReadingMinutes != 2 {
		t.Fatalf("invalid article metadata: %#v", post)
	}
	custom := models.Post{Body: "正文", Summary: "自定义摘要"}.ForReading()
	if custom.Excerpt != "自定义摘要" {
		t.Fatal("custom summary was ignored")
	}
}
