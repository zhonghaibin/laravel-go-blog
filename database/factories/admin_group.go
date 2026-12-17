package factories

import (
	"app/models"
	"go.laravel.com/factory"
	"strings"
)

var AdminGroup = factory.New(func(fake *factory.Faker) models.AdminGroup {
	name := fake.Unique().Word()
	return models.AdminGroup{Name: name, NameKey: strings.ToLower(name), Enabled: true, Version: 1}
})
