package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Contact = factory.New(func(fake *factory.Faker) models.Contact {
	return models.Contact{Name: fake.Name()}
}).For("user", User)
