package models

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Company struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	Website   *string   `json:"website"`
	Location  *string   `json:"location"`
	Notes     *string   `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User              *User         `json:"user,omitzero" model:"belongs_to"`
	Applications      []Application `json:"applications,omitzero" model:"has_many"`
	ApplicationsCount *int          `json:"applications_count,omitzero" model:"count"`
	Contacts          []Contact     `json:"contacts,omitzero" model:"has_many"`
}

// ManageCompany lets only the owner see or change a company. Anyone else gets a 404,
// so the app never reveals that the record exists.
func ManageCompany(company *Company) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID != company.UserID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

// FirstOrCreateCompany finds the user's company by name, ignoring case, or creates
// it. Forms use it to let a company be picked or typed in as new.
func FirstOrCreateCompany(ctx context.Context, userID int64, name string) (Company, error) {
	company, err := model.Query[Company]().
		WhereEq("user_id", userID).
		WhereRaw("lower(name) = lower(?)", name).
		First(ctx)
	if !errors.Is(err, sql.ErrNoRows) {
		return company, err
	}

	company = Company{UserID: userID, Name: name}

	return company, model.Create(ctx, &company)
}
