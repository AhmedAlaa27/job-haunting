import { type Status, statusLabels } from '@/types';

const colors: Record<Status, string> = {
    saved: 'bg-gray-100 text-gray-700',
    applied: 'bg-blue-50 text-blue-700',
    screening: 'bg-indigo-50 text-indigo-700',
    interview: 'bg-amber-50 text-amber-800',
    offer: 'bg-green-50 text-green-700',
    rejected: 'bg-red-50 text-red-700',
    ghosted: 'bg-gray-100 text-gray-500',
};

export default function StatusBadge({ status }: { status: Status }) {
    return (
        <span className={`rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap ${colors[status]}`}>
            {statusLabels[status]}
        </span>
    );
}
