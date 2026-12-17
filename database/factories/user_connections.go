package factories

import (
	"app/models"
	"go.laravel.com/factory"
)

var UserFollow = factory.New(func(*factory.Faker) models.UserFollow {
	return models.UserFollow{}
}).For("follower", User).For("followed", User)

var UserBlock = factory.New(func(*factory.Faker) models.UserBlock {
	return models.UserBlock{}
}).For("blocker", User).For("blocked", User)
