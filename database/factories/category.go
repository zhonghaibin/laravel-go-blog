package factories

import (
	"app/models"
	"go.laravel.com/factory"
)

var Category = factory.New(func(fake *factory.Faker) models.Category {
	name := fake.Unique().Word()
	return models.Category{Name: name, NameKey: models.CategoryKey(name), IsVisible: true, Version: 1}
})
