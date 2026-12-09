import KanbanBoard from '@/components/KanbanBoard';
import AppLayout from '@/layouts/AppLayout';
import type { Application } from '@/types';

interface Props {
    applications: Application[];
    now: string;
}

export default function Dashboard({ applications, now }: Props) {
    return (
        <AppLayout title="Board" wide>
            <KanbanBoard applications={applications} now={now} />
        </AppLayout>
    );
}
