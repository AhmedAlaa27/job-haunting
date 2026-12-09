import { Form, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';

import ContactPicker from '@/components/ContactPicker';
import NoteForm from '@/components/NoteForm';
import ReminderList from '@/components/ReminderList';
import StatusSelect from '@/components/StatusSelect';
import Timeline from '@/components/Timeline';
import AppLayout from '@/layouts/AppLayout';
import {
    type Application,
    type Contact,
    contactRoleLabels,
    employmentTypeLabels,
    salaryPeriodLabels,
    sourceLabels,
    workModeLabels,
} from '@/types';

function salary(a: Application): string | null {
    if (a.salary_min === null && a.salary_max === null) {
        return null;
    }
    const range = [a.salary_min, a.salary_max].filter((n) => n !== null).join('–');
    const period = a.salary_period ? ` ${salaryPeriodLabels[a.salary_period]}` : '';

    return `${range} ${a.salary_currency ?? ''}${period}`.trim();
}

const tabs = { overview: 'Overview', timeline: 'Timeline', contacts: 'Contacts', reminders: 'Reminders' } as const;

interface Props {
    application: Application;
    // All of the user's contacts, for the picker.
    contacts: Contact[];
    calendarConnected: boolean;
}

export default function ApplicationShow({ application: a, contacts, calendarConnected }: Props) {
    const timeZone = usePage().props.user?.timezone ?? 'UTC';
    const linked = a.contacts ?? [];
    const unlinked = contacts.filter((c) => !linked.some((l) => l.id === c.id));
    const [tab, setTab] = useState<keyof typeof tabs>('overview');
    const details: [string, string | null][] = [
        ['Source', sourceLabels[a.source]],
        ['Location', a.location],
        ['Work mode', a.work_mode && workModeLabels[a.work_mode]],
        ['Employment type', a.employment_type && employmentTypeLabels[a.employment_type]],
        ['Salary', salary(a)],
        ['Applied on', a.applied_at],
        ['Resume version', a.resume_version],
    ];

    return (
        <AppLayout
            title={a.title}
            actions={
                <>
                    <Link href={`/applications/${a.id}/edit`} className="text-sm text-gray-700 hover:underline">
                        Edit
                    </Link>
                    {/* Archiving is a sub-resource: POST creates the archive, DELETE removes it. */}
                    <Form action={`/applications/${a.id}/archive`} method={a.archived_at ? 'delete' : 'post'}>
                        <button type="submit" className="text-sm text-gray-700 hover:underline">
                            {a.archived_at ? 'Unarchive' : 'Archive'}
                        </button>
                    </Form>
                    <Form
                        action={`/applications/${a.id}`}
                        method="delete"
                        onBefore={() => confirm('Delete this application and its timeline?')}
                    >
                        <button type="submit" className="text-sm text-red-700 hover:underline">
                            Delete
                        </button>
                    </Form>
                </>
            }
        >
            <div className="flex flex-wrap items-center gap-3 text-sm">
                <Link href={`/companies/${a.company_id}`} className="font-medium hover:underline">
                    {a.company?.name}
                </Link>
                <StatusSelect application={a} />
                {a.archived_at && (
                    <span className="rounded-full bg-gray-200 px-2 py-0.5 text-xs font-medium text-gray-700">
                        Archived
                    </span>
                )}
                {a.job_url && (
                    <a href={a.job_url} target="_blank" rel="noreferrer" className="text-gray-700 underline">
                        Job posting
                    </a>
                )}
            </div>
            <div role="tablist" className="flex gap-4 border-b border-gray-200 text-sm">
                {Object.entries(tabs).map(([key, label]) => (
                    <button
                        key={key}
                        type="button"
                        role="tab"
                        aria-selected={tab === key}
                        onClick={() => setTab(key as keyof typeof tabs)}
                        className="-mb-px border-b-2 border-transparent px-1 py-2 text-gray-600 aria-selected:border-gray-900 aria-selected:font-medium aria-selected:text-gray-900"
                    >
                        {label}
                    </button>
                ))}
            </div>
            {tab === 'reminders' && (
                <ReminderList
                    applicationId={a.id}
                    reminders={a.reminders ?? []}
                    timeZone={timeZone}
                    calendarConnected={calendarConnected}
                />
            )}
            {tab === 'contacts' && (
                <section role="tabpanel" className="flex flex-col gap-6">
                    {linked.length > 0 && (
                        <ul className="divide-y divide-gray-100 rounded-lg border border-gray-200 bg-white text-sm">
                            {linked.map((c) => (
                                <li key={c.id} className="flex flex-wrap items-center justify-between gap-4 px-4 py-2">
                                    <span>
                                        <Link href={`/contacts/${c.id}`} className="font-medium hover:underline">
                                            {c.name}
                                        </Link>
                                        <span className="text-gray-600"> · {contactRoleLabels[c.join.role]}</span>
                                    </span>
                                    <Form
                                        action={`/applications/${a.id}/contacts/${c.id}`}
                                        method="delete"
                                        options={{ preserveScroll: true, preserveState: true }}
                                    >
                                        <button type="submit" className="text-gray-700 hover:underline">
                                            Remove
                                        </button>
                                    </Form>
                                </li>
                            ))}
                        </ul>
                    )}
                    <div className="rounded-lg border border-gray-200 bg-white p-6">
                        <ContactPicker applicationId={a.id} contacts={unlinked} />
                    </div>
                </section>
            )}
            {tab === 'timeline' && (
                <section role="tabpanel" className="flex flex-col gap-6">
                    <div className="rounded-lg border border-gray-200 bg-white p-6">
                        <NoteForm applicationId={a.id} timeZone={timeZone} />
                    </div>
                    <Timeline applicationId={a.id} events={a.events ?? []} timeZone={timeZone} />
                </section>
            )}
            {tab === 'overview' && (
                <section role="tabpanel" className="flex flex-col gap-6">
                    <dl className="grid gap-x-6 gap-y-3 rounded-lg border border-gray-200 bg-white p-6 text-sm sm:grid-cols-2">
                        {details.map(([term, value]) => (
                            <div key={term}>
                                <dt className="text-gray-600">{term}</dt>
                                <dd>{value ?? '—'}</dd>
                            </div>
                        ))}
                    </dl>
                    {a.job_description && (
                        <section className="flex flex-col gap-2">
                            <h2 className="font-medium">Job description</h2>
                            <p className="rounded-lg border border-gray-200 bg-white p-6 text-sm whitespace-pre-wrap">
                                {a.job_description}
                            </p>
                        </section>
                    )}
                </section>
            )}
        </AppLayout>
    );
}
