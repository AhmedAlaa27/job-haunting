import { router } from '@inertiajs/react';

import { type Application, type Status, statusLabels } from '@/types';

// A status dropdown that moves the application as soon as a new status is picked,
// after a confirmation (DESIGN.md §8.2: every move is recorded on the timeline).
export default function StatusSelect({ application }: { application: Application }) {
    function move(status: Status) {
        if (!confirm(`Move "${application.title}" to ${statusLabels[status]}?`)) {
            return;
        }
        router.patch(
            `/applications/${application.id}/status`,
            { status },
            { preserveScroll: true, preserveState: true },
        );
    }

    return (
        <select
            aria-label={`Status of ${application.title}`}
            value={application.status}
            onChange={(e) => move(e.currentTarget.value as Status)}
            className="rounded-md border border-gray-300 bg-white px-2 py-1 text-sm focus:border-gray-900 focus:outline-none"
        >
            {Object.entries(statusLabels).map(([value, label]) => (
                <option key={value} value={value}>
                    {label}
                </option>
            ))}
        </select>
    );
}
