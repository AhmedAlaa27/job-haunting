package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_08_134706_add_social_login_to_users_table", Run: addSocialLoginToUsersTable},
	{Name: "2026_12_09_083039_create_companies_table", Run: createCompaniesTable},
	{Name: "2026_12_09_083043_create_applications_table", Run: createApplicationsTable},
	{Name: "2026_12_09_083046_create_application_events_table", Run: createApplicationEventsTable},
	{Name: "2026_12_09_083050_create_contacts_table", Run: createContactsTable},
	{Name: "2026_12_09_084537_add_timezone_to_users_table", Run: addTimezoneToUsersTable},
	{Name: "2026_12_09_091744_create_application_contacts_table", Run: createApplicationContactsTable},
	{Name: "2026_12_09_092608_create_search_documents_table", Run: createSearchDocumentsTable},
	{Name: "2026_12_09_151759_create_google_connections_table", Run: createGoogleConnectionsTable},
	{Name: "2026_12_09_151802_create_reminders_table", Run: createRemindersTable},
	{Name: "2026_12_11_123914_add_sources_to_applications_table", Run: addSourcesToApplicationsTable},
}
