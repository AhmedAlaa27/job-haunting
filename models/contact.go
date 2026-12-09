package models

import "time"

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

	Company *Company `json:"company,omitzero" model:"belongs_to"`
}
