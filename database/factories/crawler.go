package factories

import (
	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
	"app/support/crawler"
)

var CrawlerSource = factory.New(func(fake *factory.Faker) models.CrawlerSource {
	return models.CrawlerSource{Name: fake.Sentence(), Enabled: true, Rules: db.JSON[crawler.Rules]{V: crawler.Rules{StartURL: "https://example.com/list", Mode: "list", LinkSelector: ".posts a", NextSelector: "a.next", TitleSelector: "h1", BodySelector: "article", MaxPages: 2, MaxArticles: 5, DelayMS: 500}}, Version: 1}
})
