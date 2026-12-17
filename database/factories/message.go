package factories

import (
	"app/models"
	"go.laravel.com/factory"
)

var Message = factory.New(func(fake *factory.Faker) models.Message {
	return models.Message{ClientID: fake.UUID(), Subject: fake.Sentence(), Body: fake.Paragraph()}
}).For("sender", User).For("recipient", User)
