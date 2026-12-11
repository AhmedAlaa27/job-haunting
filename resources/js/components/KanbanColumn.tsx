import { useDroppable } from '@dnd-kit/core';
import { SortableContext, verticalListSortingStrategy } from '@dnd-kit/sortable';
import { type ReactNode, useState } from 'react';

import ApplicationCard from '@/components/ApplicationCard';
import Icon from '@/components/Icon';
import { type Application, type Reminder, type Status, statusColors, statusLabels } from '@/types';

interface Props {
    status: Status;
    applications: Application[];
    nextReminders: Record<number, Reminder>;
    now: string;
    // Closed columns start collapsed; they open while a card is being dragged.
    collapsible?: boolean;
    dragging: boolean;
    children?: ReactNode;
}

export default function KanbanColumn({
    status,
    applications,
    nextReminders,
    now,
    collapsible = false,
    dragging,
    children,
}: Props) {
    // The column itself is a drop target, so a card can land in an empty column.
    const { setNodeRef, isOver } = useDroppable({ id: status });
    const [expanded, setExpanded] = useState(!collapsible);
    const open = expanded || dragging;

    return (
        <section
            ref={setNodeRef}
            aria-label={statusLabels[status]}
            className={`flex flex-col gap-3 rounded-lg p-1.5 ${open ? 'min-w-42 flex-1 basis-0' : 'w-32 shrink-0'} ${isOver ? 'bg-gray-200' : ''}`}
        >
            <header className="flex flex-wrap items-center gap-2">
                <span
                    className={`flex size-7 items-center justify-center rounded-md text-on-status ${statusColors[status]}`}
                >
                    <Icon name={status} className="size-3.5" />
                </span>
                <h2 className="text-sm font-semibold">{statusLabels[status]}</h2>
                <span className="ml-auto font-mono text-xs text-gray-500">{applications.length}</span>
                {collapsible && (
                    <button
                        type="button"
                        aria-expanded={open}
                        onClick={() => setExpanded(!expanded)}
                        className="text-xs font-medium text-gray-600 hover:underline"
                    >
                        {open ? 'Hide' : 'Show'}
                    </button>
                )}
            </header>
            {open && (
                <SortableContext items={applications.map((a) => a.id)} strategy={verticalListSortingStrategy}>
                    <ol className="flex min-h-12 flex-col gap-2">
                        {applications.map((a) => (
                            <ApplicationCard key={a.id} application={a} next={nextReminders[a.id]} now={now} />
                        ))}
                    </ol>
                </SortableContext>
            )}
            {children}
        </section>
    );
}
