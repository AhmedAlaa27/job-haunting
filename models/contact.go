package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Contact struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	CompanyID   *int64    `json:"company_id"`
	Name        string    `json:"name"`
	JobTitle    *string   `json:"job_title"`
	Email       *string   `json:"email"`
	Phone       *string   `json:"phone"`
	LinkedInURL *string   `json:"linkedin_url" db:"linkedin_url"`
	Notes       *string   `json:"notes"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User         *User               `json:"user,omitzero" model:"belongs_to"`
	Company      *Company            `json:"company,omitzero" model:"belongs_to"`
	Applications []LinkedApplication `json:"applications,omitzero" model:"belongs_to_many,table=application_contacts"`
}

// ContactRole is what a contact does in one application's process.
type ContactRole string

const (
	RoleRecruiter     ContactRole = "recruiter"
	RoleHiringManager ContactRole = "hiring_manager"
	RoleReferrer      ContactRole = "referrer"
	RoleInterviewer   ContactRole = "interviewer"
	RoleOther         ContactRole = "other"
)

var ContactRoles = []ContactRole{RoleRecruiter, RoleHiringManager, RoleReferrer, RoleInterviewer, RoleOther}

// ContactLink is the extra column on a row of application_contacts.
type ContactLink struct {
	Role ContactRole `json:"role"`
}

// LinkedContact is a contact on an application, with its role there. Embedding
// Contact promotes its fields, so linked.Name reads the contact's name.
type LinkedContact struct {
	Contact
	Join ContactLink `json:"join" model:"join"`
}

// LinkedApplication is an application a contact is on, with the contact's role there.
type LinkedApplication struct {
	Application
	Join ContactLink `json:"join" model:"join"`
}

// ManageContact lets only the owner see or change a contact; anyone else gets a 404.
func ManageContact(contact *Contact) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID != contact.UserID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
