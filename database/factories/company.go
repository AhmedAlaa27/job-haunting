package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Company = factory.New(func(fake *factory.Faker) models.Company {
	return models.Company{Name: fake.Unique().Company()}
}).For("user", User)
