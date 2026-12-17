package factories

import (
	"app/models"
	"go.laravel.com/factory"
)

var NavigationItem = factory.New(func(fake *factory.Faker) models.NavigationItem {
	return models.NavigationItem{Label: fake.Word(), Kind: "link", URL: "/", Position: "header", Enabled: true, Version: 1}
})
