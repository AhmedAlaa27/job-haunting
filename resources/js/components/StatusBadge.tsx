import { type Status, statusColors, statusLabels } from '@/types';

export default function StatusBadge({ status }: { status: Status }) {
    return (
        <span
            className={`rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap text-on-status ${statusColors[status]}`}
        >
            {statusLabels[status]}
        </span>
    );
}
