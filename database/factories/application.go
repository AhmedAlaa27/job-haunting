package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Application makes a saved application. Its default user and company are unrelated,
// so tests that care about ownership pass both: .For("user", u).For("company", c).
var Application = factory.New(func(fake *factory.Faker) models.Application {
	return models.Application{
		Title:           fake.Words(3),
		Source:          models.SourceLinkedIn,
		Status:          models.StatusSaved,
		StatusChangedAt: fake.Now(),
	}
}).For("user", User).For("company", Company)
