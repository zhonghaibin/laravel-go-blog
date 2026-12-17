package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Album = factory.New(func(fake *factory.Faker) models.Album {
	return models.Album{Title: fake.Sentence()}
})
var Photo = factory.New(func(fake *factory.Faker) models.Photo {
	return models.Photo{Path: "albums/" + fake.UUID() + ".png", MimeType: "image/png", Width: 1, Height: 1, Size: 100}
}).For("album", Album)
