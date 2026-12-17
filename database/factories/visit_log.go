package factories

import (
	"app/models"
	"go.laravel.com/factory"
)

var VisitLog = factory.New(func(fake *factory.Faker) models.VisitLog {
	return models.VisitLog{
		Path: "/", IPAddress: "192.0.2.1", UserAgent: "VisitTest/1.0",
		StatusCode: 200, DurationMS: 12, VisitedAt: fake.Now().UTC(),
	}
})
