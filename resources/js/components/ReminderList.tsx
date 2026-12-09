import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';

import ReminderForm from '@/components/ReminderForm';
import SyncBadge from '@/components/SyncBadge';
import { formatDateTime } from '@/lib/dates';
import { type Reminder, reminderKindLabels } from '@/types';

interface Props {
    applicationId: number;
    reminders: Reminder[];
    timeZone: string;
    calendarConnected: boolean;
}

// ReminderList is the application page's Reminders tab: add, edit, delete and retry.
export default function ReminderList({ applicationId, reminders, timeZone, calendarConnected }: Props) {
    const [editing, setEditing] = useState<number | null>(null);
    const options = { preserveScroll: true, preserveState: true };

    return (
        <section role="tabpanel" className="flex flex-col gap-6">
            {!calendarConnected && (
                <p className="text-sm text-gray-700">
                    Reminders stay in the app until you{' '}
                    <Link href="/settings" className="underline">
                        connect Google Calendar
                    </Link>
                    .
                </p>
            )}
            {reminders.length > 0 && (
                <ul className="divide-y divide-gray-100 rounded-lg border border-gray-200 bg-white text-sm">
                    {reminders.map((r) => (
                        <li key={r.id} className="flex flex-col gap-2 px-4 py-3">
                            {editing === r.id ? (
                                <ReminderForm
                                    applicationId={applicationId}
                                    timeZone={timeZone}
                                    reminder={r}
                                    onDone={() => setEditing(null)}
                                />
                            ) : (
                                <>
                                    <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
                                        <span className="font-medium">{r.title}</span>
                                        <span className="text-gray-600">
                                            {reminderKindLabels[r.kind]} · {formatDateTime(r.starts_at, timeZone)}
                                        </span>
                                        <SyncBadge status={r.sync_status} />
                                        <span className="ml-auto flex gap-3">
                                            {r.sync_status === 'failed' && (
                                                <Form
                                                    action={`/reminders/${r.id}/retry`}
                                                    method="post"
                                                    options={options}
                                                >
                                                    <button type="submit" className="text-gray-700 hover:underline">
                                                        Retry
                                                    </button>
                                                </Form>
                                            )}
                                            <button
                                                type="button"
                                                onClick={() => setEditing(r.id)}
                                                className="text-gray-700 hover:underline"
                                            >
                                                Edit
                                            </button>
                                            <Form
                                                action={`/applications/${applicationId}/reminders/${r.id}`}
                                                method="delete"
                                                options={options}
                                                onBefore={() =>
                                                    confirm('Delete this reminder? Its calendar event is removed too.')
                                                }
                                            >
                                                <button type="submit" className="text-red-700 hover:underline">
                                                    Delete
                                                </button>
                                            </Form>
                                        </span>
                                    </div>
                                    {r.sync_status === 'failed' && r.last_error && (
                                        <p className="text-xs text-red-700">{r.last_error}</p>
                                    )}
                                    {r.notes && <p className="whitespace-pre-wrap text-gray-700">{r.notes}</p>}
                                </>
                            )}
                        </li>
                    ))}
                </ul>
            )}
            <div className="rounded-lg border border-gray-200 bg-white p-6">
                <ReminderForm applicationId={applicationId} timeZone={timeZone} />
            </div>
        </section>
    );
}
