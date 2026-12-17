package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Post = factory.New(func(fake *factory.Faker) models.Post {
	return models.Post{
		CommentsEnabled: true,
		Title:           fake.Sentence(),
		Body:            fake.Paragraph(),
	}
}).For("user", User)
