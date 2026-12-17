package factories

import (
	"app/models"
	"go.laravel.com/factory"
)

var Comment = factory.New(func(fake *factory.Faker) models.Comment {
	return models.Comment{Body: fake.Paragraph(), Status: models.CommentPending, Version: 1}
}).For("user", User).For("post", Post)
