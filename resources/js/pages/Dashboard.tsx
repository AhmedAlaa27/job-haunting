import KanbanBoard from '@/components/KanbanBoard';
import AppLayout from '@/layouts/AppLayout';
import type { Application, Reminder } from '@/types';

interface Props {
    applications: Application[];
    // Each application's next upcoming reminder, keyed by application ID.
    nextReminders: Record<number, Reminder>;
    now: string;
}

export default function Dashboard({ applications, nextReminders, now }: Props) {
    return (
        <AppLayout title="Board" wide>
            <KanbanBoard applications={applications} nextReminders={nextReminders} now={now} />
        </AppLayout>
    );
}
