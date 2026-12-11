package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
)

// Status is an application's stage in the hiring pipeline (DESIGN.md §8.1).
type Status string

const (
	StatusSaved     Status = "saved"
	StatusApplied   Status = "applied"
	StatusScreening Status = "screening"
	StatusInterview Status = "interview"
	StatusOffer     Status = "offer"
	StatusRejected  Status = "rejected"
	StatusGhosted   Status = "ghosted"
)

// Statuses lists every status in pipeline order.
var Statuses = []Status{
	StatusSaved, StatusApplied, StatusScreening, StatusInterview, StatusOffer, StatusRejected, StatusGhosted,
}

type Source string

const (
	SourceLinkedIn    Source = "linkedin"
	SourceWuzzuf      Source = "wuzzuf"
	SourceForasna     Source = "forasna"
	SourceBayt        Source = "bayt"
	SourceIndeed      Source = "indeed"
	SourceGlassdoor   Source = "glassdoor"
	SourceGulfTalent  Source = "gulftalent"
	SourceNaukrigulf  Source = "naukrigulf"
	SourceTanqeeb     Source = "tanqeeb"
	SourceFacebook    Source = "facebook"
	SourceReferral    Source = "referral"
	SourceRecruiter   Source = "recruiter"
	SourceCompanySite Source = "company_site"
	SourceJobFair     Source = "job_fair"
	SourceJobBoard    Source = "job_board"
	SourceOther       Source = "other"
)

var Sources = []Source{
	SourceLinkedIn, SourceWuzzuf, SourceForasna, SourceBayt, SourceIndeed, SourceGlassdoor,
	SourceGulfTalent, SourceNaukrigulf, SourceTanqeeb, SourceFacebook, SourceReferral,
	SourceRecruiter, SourceCompanySite, SourceJobFair, SourceJobBoard, SourceOther,
}

type WorkMode string

const (
	WorkModeOnsite WorkMode = "onsite"
	WorkModeHybrid WorkMode = "hybrid"
	WorkModeRemote WorkMode = "remote"
)

var WorkModes = []WorkMode{WorkModeOnsite, WorkModeHybrid, WorkModeRemote}

type EmploymentType string

const (
	EmploymentFullTime   EmploymentType = "full_time"
	EmploymentPartTime   EmploymentType = "part_time"
	EmploymentContract   EmploymentType = "contract"
	EmploymentInternship EmploymentType = "internship"
)

var EmploymentTypes = []EmploymentType{
	EmploymentFullTime, EmploymentPartTime, EmploymentContract, EmploymentInternship,
}

type SalaryPeriod string

const (
	SalaryPerMonth SalaryPeriod = "month"
	SalaryPerYear  SalaryPeriod = "year"
)

var SalaryPeriods = []SalaryPeriod{SalaryPerMonth, SalaryPerYear}

// Application is one tracked job: the job and the application are the same record.
type Application struct {
	ID              int64           `json:"id"`
	UserID          int64           `json:"user_id"`
	CompanyID       int64           `json:"company_id"`
	Title           string          `json:"title"`
	JobURL          *string         `json:"job_url"`
	Source          Source          `json:"source"`
	Location        *string         `json:"location"`
	WorkMode        *WorkMode       `json:"work_mode"`
	EmploymentType  *EmploymentType `json:"employment_type"`
	SalaryMin       *int64          `json:"salary_min"`
	SalaryMax       *int64          `json:"salary_max"`
	SalaryCurrency  *string         `json:"salary_currency"`
	SalaryPeriod    *SalaryPeriod   `json:"salary_period"`
	Status          Status          `json:"status"`
	StatusChangedAt time.Time       `json:"status_changed_at"`
	Position        int64           `json:"position" db:",default"`
	AppliedAt       *date.Date      `json:"applied_at"`
	ResumeVersion   *string         `json:"resume_version"`
	JobDescription  *string         `json:"job_description"`
	ArchivedAt      *time.Time      `json:"archived_at"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	User      *User              `json:"user,omitzero" model:"belongs_to"`
	Company   *Company           `json:"company,omitzero" model:"belongs_to"`
	Events    []ApplicationEvent `json:"events,omitzero" model:"has_many"`
	Contacts  []LinkedContact    `json:"contacts,omitzero" model:"belongs_to_many,table=application_contacts"`
	Reminders []Reminder         `json:"reminders,omitzero" model:"has_many"`
}

// ManageApplication lets only the owner see or change an application; anyone else gets a 404.
func ManageApplication(application *Application) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID != application.UserID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
