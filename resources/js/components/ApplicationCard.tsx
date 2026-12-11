import { Link } from '@inertiajs/react';
import { useSortable } from '@dnd-kit/sortable';

import { usePage } from '@inertiajs/react';

import { daysAgo, formatDateTime } from '@/lib/dates';
import { type Application, type Reminder, statusColors } from '@/types';

interface Props {
    application: Application;
    // The application's next upcoming reminder, if any.
    next?: Reminder;
    now: string;
}

// CardBody is the card's content, shared by the card in its column and the copy
// that follows the pointer while dragging.
export function CardBody({ application: a, next, now }: Props) {
    const timeZone = usePage().props.user?.timezone ?? 'UTC';

    const company = a.company?.name ?? '';

    return (
        <div className="overflow-hidden rounded-lg border border-gray-200 bg-white text-sm wrap-anywhere shadow-sm">
            {next && (
                <p className="bg-stripes px-3 py-2 text-xs font-bold text-on-status">
                    {next.title} · {formatDateTime(next.starts_at, timeZone)}
                </p>
            )}
            <div className="flex flex-col items-start gap-1.5 p-3">
                <span className="flex items-center gap-2 text-xs font-medium text-gray-600">
                    <span
                        aria-hidden="true"
                        className={`flex size-6.5 shrink-0 items-center justify-center rounded-md font-black text-on-status uppercase ${statusColors[a.status]}`}
                    >
                        {/* Array.from splits by code point, so an emoji isn't cut in half. */}
                        {Array.from(company)[0]}
                    </span>
                    {company}
                </span>
                <Link href={`/applications/${a.id}`} className="text-[0.9375rem] font-semibold hover:underline">
                    {a.title}
                </Link>
                <span className="font-mono text-[0.6875rem] text-gray-500">Updated {daysAgo(a.updated_at, now)}</span>
            </div>
        </div>
    );
}

// ApplicationCard is a draggable card. Its listeners start a drag with the mouse,
// a long press on touch screens, or Space/Enter on the keyboard.
export default function ApplicationCard({ application, next, now }: Props) {
    const { attributes, listeners, setNodeRef, transform, transition, isDragging } = useSortable({
        id: application.id,
    });

    return (
        <li
            ref={setNodeRef}
            style={{
                transform: transform ? `translate3d(${transform.x}px, ${transform.y}px, 0)` : undefined,
                transition,
            }}
            className={`touch-manipulation ${isDragging ? 'opacity-40' : ''}`}
            {...attributes}
            {...listeners}
        >
            <CardBody application={application} next={next} now={now} />
        </li>
    );
}
