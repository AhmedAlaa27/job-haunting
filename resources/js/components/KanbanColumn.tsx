import { useDroppable } from '@dnd-kit/core';
import { SortableContext, verticalListSortingStrategy } from '@dnd-kit/sortable';
import { type ReactNode, useState } from 'react';

import ApplicationCard from '@/components/ApplicationCard';
import { type Application, type Reminder, type Status, statusLabels } from '@/types';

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
            className={`flex w-64 shrink-0 flex-col gap-3 rounded-lg p-3 ${isOver ? 'bg-gray-200' : 'bg-gray-100'}`}
        >
            <header className="flex items-center justify-between text-sm font-medium">
                <span>
                    {statusLabels[status]} <span className="text-gray-500">{applications.length}</span>
                </span>
                {collapsible && (
                    <button
                        type="button"
                        aria-expanded={open}
                        onClick={() => setExpanded(!expanded)}
                        className="text-xs text-gray-600 hover:underline"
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
