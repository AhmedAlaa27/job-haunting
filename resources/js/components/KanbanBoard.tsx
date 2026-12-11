import {
    closestCorners,
    type CollisionDetection,
    DndContext,
    type DragEndEvent,
    type DragOverEvent,
    DragOverlay,
    type DragStartEvent,
    KeyboardSensor,
    MouseSensor,
    pointerWithin,
    TouchSensor,
    type UniqueIdentifier,
    useSensor,
    useSensors,
} from '@dnd-kit/core';
import { arrayMove, sortableKeyboardCoordinates } from '@dnd-kit/sortable';
import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

import { CardBody } from '@/components/ApplicationCard';
import KanbanColumn from '@/components/KanbanColumn';
import QuickAdd from '@/components/QuickAdd';
import { type Application, type Reminder, type Status, statusLabels } from '@/types';

type Columns = Record<Status, Application[]>;

const statuses = Object.keys(statusLabels) as Status[];
const closed: Status[] = ['rejected', 'ghosted'];

// group splits the applications, already in board order, into one list per status.
function group(applications: Application[]): Columns {
    const columns = Object.fromEntries(statuses.map((s) => [s, [] as Application[]])) as Columns;
    for (const a of applications) {
        columns[a.status].push(a);
    }

    return columns;
}

// collisionDetection drops onto whatever is under the pointer, so a card lands in the
// column the pointer is over even when most of the card hangs over the next column.
// Keyboard drags have no pointer, so they fall back to the nearest corners.
const collisionDetection: CollisionDetection = (args) => {
    const underPointer = pointerWithin(args);

    return underPointer.length > 0 ? underPointer : closestCorners(args);
};

interface Props {
    applications: Application[];
    nextReminders: Record<number, Reminder>;
    now: string;
}

// KanbanBoard moves cards on screen as they are dragged, then sends the final
// column and position to the server (PATCH /applications/{id}/status).
export default function KanbanBoard({ applications, nextReminders, now }: Props) {
    const [columns, setColumns] = useState(() => group(applications));
    const [active, setActive] = useState<Application | null>(null);
    // Where the dragged card started, to skip the request when it ends up back there.
    const origin = useRef<{ status: Status; index: number } | null>(null);

    // After every server response the props are the truth: rebuild the columns from them.
    useEffect(() => setColumns(group(applications)), [applications]);

    const sensors = useSensors(
        // A short movement threshold lets a plain click still open the card's link.
        useSensor(MouseSensor, { activationConstraint: { distance: 8 } }),
        // A long press, so a quick swipe still scrolls the page on touch screens.
        useSensor(TouchSensor, { activationConstraint: { delay: 200, tolerance: 5 } }),
        useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
    );

    // columnOf finds the column a drop target belongs to: a column's own id is its
    // status, and a card's id is its application id.
    function columnOf(id: UniqueIdentifier, cols: Columns = columns): Status | undefined {
        if (typeof id === 'string' && statuses.includes(id as Status)) {
            return id as Status;
        }

        return statuses.find((s) => cols[s].some((a) => a.id === id));
    }

    function onDragStart({ active }: DragStartEvent) {
        const status = columnOf(active.id);
        if (!status) {
            return;
        }
        const index = columns[status].findIndex((a) => a.id === active.id);
        origin.current = { status, index };
        setActive(columns[status][index]);
    }

    // While dragging over another column, move the card into it so the columns make room.
    function onDragOver({ active, over }: DragOverEvent) {
        if (!over) {
            return;
        }
        setColumns((cols) => {
            const from = columnOf(active.id, cols);
            const to = columnOf(over.id, cols);
            if (!from || !to || from === to) {
                return cols;
            }
            const card = cols[from].find((a) => a.id === active.id)!;
            const overIndex = cols[to].findIndex((a) => a.id === over.id);
            const index = overIndex === -1 ? cols[to].length : overIndex;

            return {
                ...cols,
                [from]: cols[from].filter((a) => a.id !== active.id),
                [to]: [...cols[to].slice(0, index), { ...card, status: to }, ...cols[to].slice(index)],
            };
        });
    }

    function onDragEnd({ active, over }: DragEndEvent) {
        setActive(null);
        const status = columnOf(active.id);
        if (!over || !status) {
            onDragCancel();
            return;
        }

        const list = columns[status];
        const oldIndex = list.findIndex((a) => a.id === active.id);
        const overIndex = list.findIndex((a) => a.id === over.id);
        const position = overIndex === -1 ? oldIndex : overIndex;
        setColumns({ ...columns, [status]: arrayMove(list, oldIndex, position) });

        const start = origin.current;
        origin.current = null;
        if (start && start.status === status && start.index === position) {
            return;
        }
        router.patch(
            `/applications/${active.id}/status`,
            { status, position },
            { preserveScroll: true, preserveState: true },
        );
    }

    function onDragCancel() {
        setActive(null);
        origin.current = null;
        setColumns(group(applications));
    }

    return (
        <DndContext
            sensors={sensors}
            collisionDetection={collisionDetection}
            onDragStart={onDragStart}
            onDragOver={onDragOver}
            onDragEnd={onDragEnd}
            onDragCancel={onDragCancel}
        >
            <div className="flex items-start gap-2 overflow-x-auto pb-4">
                {statuses.map((status) => (
                    <KanbanColumn
                        key={status}
                        status={status}
                        applications={columns[status]}
                        now={now}
                        nextReminders={nextReminders}
                        collapsible={closed.includes(status)}
                        dragging={active !== null}
                    >
                        {status === 'saved' && <QuickAdd />}
                    </KanbanColumn>
                ))}
            </div>
            <DragOverlay>
                {active && <CardBody application={active} next={nextReminders[active.id]} now={now} />}
            </DragOverlay>
        </DndContext>
    );
}
