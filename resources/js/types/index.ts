// Mirrors models.User's JSON (password and remember token are json:"-" in Go).
export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    // IANA name, e.g. "Africa/Cairo". The UI shows every timestamp in this zone.
    timezone: string;
    created_at: string;
    updated_at: string;
}

// Types the props that bootstrap/app.go's share function adds to every page, and inertia.Flash values.
declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            name: string;
            status: string | null;
            user: User | null;
        };
        flashDataType: {
            status?: string;
        };
    }
}

// Mirrors the enums in models/application.go. The label maps also fix display order.
export type Status = 'saved' | 'applied' | 'screening' | 'interview' | 'offer' | 'rejected' | 'ghosted';
export type Source =
    | 'linkedin'
    | 'wuzzuf'
    | 'forasna'
    | 'bayt'
    | 'indeed'
    | 'glassdoor'
    | 'gulftalent'
    | 'naukrigulf'
    | 'tanqeeb'
    | 'facebook'
    | 'referral'
    | 'recruiter'
    | 'company_site'
    | 'job_fair'
    | 'job_board'
    | 'other';
export type WorkMode = 'onsite' | 'hybrid' | 'remote';
export type EmploymentType = 'full_time' | 'part_time' | 'contract' | 'internship';
export type SalaryPeriod = 'month' | 'year';

export const statusLabels: Record<Status, string> = {
    saved: 'Saved',
    applied: 'Applied',
    screening: 'Screening',
    interview: 'Interview',
    offer: 'Offer',
    rejected: 'Rejected',
    ghosted: 'Ghosted',
};

// Each status has its own background color, defined in app.css.
export const statusColors: Record<Status, string> = {
    saved: 'bg-saved',
    applied: 'bg-applied',
    screening: 'bg-screening',
    interview: 'bg-interview',
    offer: 'bg-offer',
    rejected: 'bg-rejected',
    ghosted: 'bg-ghosted',
};

export const sourceLabels: Record<Source, string> = {
    linkedin: 'LinkedIn',
    wuzzuf: 'Wuzzuf',
    forasna: 'Forasna',
    bayt: 'Bayt',
    indeed: 'Indeed',
    glassdoor: 'Glassdoor',
    gulftalent: 'GulfTalent',
    naukrigulf: 'Naukrigulf',
    tanqeeb: 'Tanqeeb',
    facebook: 'Facebook',
    referral: 'Referral',
    recruiter: 'Recruiter',
    company_site: 'Company site',
    job_fair: 'Job fair',
    job_board: 'Other job board',
    other: 'Other',
};

export const workModeLabels: Record<WorkMode, string> = { onsite: 'On-site', hybrid: 'Hybrid', remote: 'Remote' };

export const employmentTypeLabels: Record<EmploymentType, string> = {
    full_time: 'Full-time',
    part_time: 'Part-time',
    contract: 'Contract',
    internship: 'Internship',
};

export const salaryPeriodLabels: Record<SalaryPeriod, string> = { month: 'per month', year: 'per year' };

// Mirrors models.Company's JSON. Relationship and count fields are present only when the handler loads them.
export interface Company {
    id: number;
    name: string;
    website: string | null;
    location: string | null;
    notes: string | null;
    applications?: Application[];
    applications_count?: number;
    contacts?: Contact[];
}

// Mirrors models.Application's JSON.
export interface Application {
    id: number;
    company_id: number;
    title: string;
    job_url: string | null;
    source: Source;
    location: string | null;
    work_mode: WorkMode | null;
    employment_type: EmploymentType | null;
    salary_min: number | null;
    salary_max: number | null;
    salary_currency: string | null;
    salary_period: SalaryPeriod | null;
    status: Status;
    applied_at: string | null;
    resume_version: string | null;
    job_description: string | null;
    archived_at: string | null;
    updated_at: string;
    company?: Company;
    events?: ApplicationEvent[];
    contacts?: LinkedContact[];
    reminders?: Reminder[];
}

// Mirrors the enums in models/reminder.go.
export type ReminderKind = 'interview' | 'follow_up' | 'deadline' | 'other';
export type SyncStatus = 'local_only' | 'pending' | 'synced' | 'failed' | 'deleting';

export const reminderKindLabels: Record<ReminderKind, string> = {
    interview: 'Interview',
    follow_up: 'Follow-up',
    deadline: 'Deadline',
    other: 'Other',
};

// Mirrors models.Reminder's JSON.
export interface Reminder {
    id: number;
    application_id: number;
    kind: ReminderKind;
    title: string;
    notes: string | null;
    starts_at: string;
    ends_at: string;
    remind_minutes_before: number;
    sync_status: SyncStatus;
    last_error: string | null;
}

// Mirrors the enum in models/contact.go.
export type ContactRole = 'recruiter' | 'hiring_manager' | 'referrer' | 'interviewer' | 'other';

export const contactRoleLabels: Record<ContactRole, string> = {
    recruiter: 'Recruiter',
    hiring_manager: 'Hiring manager',
    referrer: 'Referrer',
    interviewer: 'Interviewer',
    other: 'Other',
};

// Mirrors models.Contact's JSON.
export interface Contact {
    id: number;
    company_id: number | null;
    name: string;
    job_title: string | null;
    email: string | null;
    phone: string | null;
    linkedin_url: string | null;
    notes: string | null;
    company?: Company | null;
    applications?: (Application & { join: { role: ContactRole } })[];
}

// A contact on an application, with its role there (models.LinkedContact).
export type LinkedContact = Contact & { join: { role: ContactRole } };

export type EventType = 'created' | 'status_change' | 'note' | 'interview' | 'reminder' | 'contact_linked';

// Mirrors models.ApplicationEvent's JSON: one entry on an application's timeline.
export interface ApplicationEvent {
    id: number;
    type: EventType;
    from_status: Status | null;
    to_status: Status | null;
    title: string | null;
    body: string | null;
    occurred_at: string;
}
