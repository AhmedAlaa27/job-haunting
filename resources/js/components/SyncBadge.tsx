import type { SyncStatus } from '@/types';

const badges: Record<SyncStatus, { label: string; className: string }> = {
    synced: { label: 'In Google Calendar ✓', className: 'bg-green-50 text-green-700' },
    pending: { label: 'Syncing…', className: 'bg-blue-50 text-blue-700' },
    failed: { label: 'Sync failed', className: 'bg-red-50 text-red-700' },
    local_only: { label: 'App only', className: 'bg-gray-100 text-gray-600' },
    deleting: { label: 'Removing…', className: 'bg-gray-100 text-gray-600' },
};

// SyncBadge shows where a reminder stands with Google Calendar (DESIGN.md §9.5).
export default function SyncBadge({ status }: { status: SyncStatus }) {
    const { label, className } = badges[status];

    return (
        <span className={`rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap ${className}`}>{label}</span>
    );
}
