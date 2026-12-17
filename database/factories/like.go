package factories

import (
	"app/models"
	"go.laravel.com/factory"
)

var PostLike = factory.New(func(fake *factory.Faker) models.PostLike {
	return models.PostLike{CreatedAt: fake.Now().UTC()}
}).For("post", Post).For("user", User)

var CommentLike = factory.New(func(fake *factory.Faker) models.CommentLike {
	return models.CommentLike{CreatedAt: fake.Now().UTC()}
}).For("comment", Comment).For("user", User)
