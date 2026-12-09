import { Link } from '@inertiajs/react';
import { useSortable } from '@dnd-kit/sortable';

import { daysAgo } from '@/lib/dates';
import type { Application } from '@/types';

interface Props {
    application: Application;
    now: string;
}

// CardBody is the card's content, shared by the card in its column and the copy
// that follows the pointer while dragging.
export function CardBody({ application: a, now }: Props) {
    return (
        <div className="flex flex-col gap-1 rounded-md border border-gray-200 bg-white p-3 text-sm shadow-sm">
            <Link href={`/applications/${a.id}`} className="font-medium hover:underline">
                {a.title}
            </Link>
            <span className="text-gray-700">{a.company?.name}</span>
            <span className="text-xs text-gray-500">Updated {daysAgo(a.updated_at, now)}</span>
        </div>
    );
}

// ApplicationCard is a draggable card. Its listeners start a drag with the mouse,
// a long press on touch screens, or Space/Enter on the keyboard.
export default function ApplicationCard({ application, now }: Props) {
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
            <CardBody application={application} now={now} />
        </li>
    );
}
