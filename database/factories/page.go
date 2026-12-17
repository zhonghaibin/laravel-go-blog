package factories

import (
	"app/models"
	"go.laravel.com/factory"
)

var Page = factory.New(func(fake *factory.Faker) models.Page {
	return models.Page{
		Title: fake.Sentence(),
		Slug:  "page-" + fake.UUID(),
		Body:  fake.Paragraph(),
	}
}).For("user", User)
