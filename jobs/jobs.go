package jobs

import "app/calendarsync"

// All lists every job type so a worker can find a job's type when it runs. Jobs
// may live beside the code that dispatches them, as the calendar sync jobs do.
var All = []any{
	calendarsync.SyncReminder{},
	calendarsync.DeleteReminderEvent{},
}
