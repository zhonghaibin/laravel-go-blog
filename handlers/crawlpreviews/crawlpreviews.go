package crawlpreviews

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
	"app/services"
	"app/support/crawler"
)

type Input struct {
	URL string `json:"url"`
}

func (f *Input) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.URL, rule.Required.Message(lang.Text("validation.required")), rule.Max(2000).Message(lang.Text("validation.max.string"))).Label(lang.Text("crawlers.preview_url")).Invalid(lang.Text("validation.invalid")))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Input]()
	if err != nil {
		return web.Fail(err)
	}
	source, err := model.FromRoute[models.CrawlerSource](r.WithContext(db.Writer(r)), "source")
	if err != nil {
		return web.Fail(err)
	}
	page, err := services.From(r).Crawler.Fetch(r, source.Rules.V.StartURL, form.URL)
	if err != nil {
		return web.Fail(web.Errorf(422, "%s", err.Error()))
	}
	article, err := crawler.Extract(page, source.Rules.V)
	if err != nil {
		return web.Fail(web.Errorf(422, "%s", err.Error()))
	}
	return web.JSON(article)
}
