import { Form } from '@inertiajs/react';
import { useState } from 'react';

import NoteForm from '@/components/NoteForm';
import { formatDateTime } from '@/lib/dates';
import { type ApplicationEvent, statusLabels } from '@/types';

interface Props {
    applicationId: number;
    events: ApplicationEvent[];
    timeZone: string;
}

function describe(event: ApplicationEvent): string {
    switch (event.type) {
        case 'created':
            return `Added as ${event.to_status ? statusLabels[event.to_status] : 'new'}`;
        case 'status_change':
            return `${event.from_status ? statusLabels[event.from_status] : '?'} → ${event.to_status ? statusLabels[event.to_status] : '?'}`;
        case 'note':
            return 'Note';
        case 'interview':
            return `Interview scheduled: ${event.title}`;
        case 'reminder':
            return `Reminder set: ${event.title}`;
        default:
            return event.title ?? event.type;
    }
}

// The application's history, newest first. Only notes can be edited or deleted.
export default function Timeline({ applicationId, events, timeZone }: Props) {
    const [editing, setEditing] = useState<number | null>(null);

    if (events.length === 0) {
        return <p className="text-sm text-gray-700">Nothing has happened yet.</p>;
    }

    return (
        <ol className="flex flex-col gap-4 border-l border-gray-200 pl-4">
            {events.map((event) => (
                <li key={event.id} className="flex flex-col gap-1 text-sm">
                    <div className="flex flex-wrap items-baseline gap-x-3">
                        <span className="font-medium">{describe(event)}</span>
                        <time dateTime={event.occurred_at} className="text-gray-600">
                            {formatDateTime(event.occurred_at, timeZone)}
                        </time>
                        {event.type === 'note' && editing !== event.id && (
                            <span className="ml-auto flex gap-3">
                                <button
                                    type="button"
                                    onClick={() => setEditing(event.id)}
                                    className="text-gray-700 hover:underline"
                                >
                                    Edit
                                </button>
                                <Form
                                    action={`/applications/${applicationId}/notes/${event.id}`}
                                    method="delete"
                                    options={{ preserveScroll: true, preserveState: true }}
                                    onBefore={() => confirm('Delete this note?')}
                                >
                                    <button type="submit" className="text-red-700 hover:underline">
                                        Delete
                                    </button>
                                </Form>
                            </span>
                        )}
                    </div>
                    {editing === event.id ? (
                        <NoteForm
                            applicationId={applicationId}
                            timeZone={timeZone}
                            note={event}
                            onDone={() => setEditing(null)}
                        />
                    ) : (
                        event.body && <p className="whitespace-pre-wrap text-gray-800">{event.body}</p>
                    )}
                </li>
            ))}
        </ol>
    );
}
