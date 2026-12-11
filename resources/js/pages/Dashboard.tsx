import { usePage } from '@inertiajs/react';

import Icon from '@/components/Icon';
import KanbanBoard from '@/components/KanbanBoard';
import AppLayout from '@/layouts/AppLayout';
import { formatDateTime } from '@/lib/dates';
import type { Application, Reminder } from '@/types';

interface Props {
    applications: Application[];
    // Each application's next upcoming reminder, keyed by application ID.
    nextReminders: Record<number, Reminder>;
    now: string;
}

export default function Dashboard({ applications, nextReminders, now }: Props) {
    const timeZone = usePage().props.user?.timezone ?? 'UTC';
    // The soonest reminder among the applications on the board.
    const next = applications
        .flatMap((a) => nextReminders[a.id] ?? [])
        .sort((a, b) => Date.parse(a.starts_at) - Date.parse(b.starts_at))[0];

    const banner = (
        <div className="relative flex flex-col gap-2 overflow-hidden rounded-lg border border-gray-200 bg-hero px-7 py-5">
            <Icon name="briefcase" className="absolute top-1 right-6 size-40 stroke-[1.5] opacity-10" />
            <h1 className="text-4xl font-black">Your job board</h1>
            <p className="font-medium text-gray-700">Drag a card to move it to the next stage.</p>
            <div className="flex flex-wrap items-center gap-3 text-xs font-bold">
                <span className="rounded-md bg-gray-900 px-3 py-1.5 text-white">
                    {applications.length} {applications.length === 1 ? 'application' : 'applications'}
                </span>
                {next && (
                    <span>
                        Next up: {next.title}, {formatDateTime(next.starts_at, timeZone)}
                    </span>
                )}
            </div>
        </div>
    );

    return (
        <AppLayout title="Board" banner={banner} wide>
            <KanbanBoard applications={applications} nextReminders={nextReminders} now={now} />
        </AppLayout>
    );
}
