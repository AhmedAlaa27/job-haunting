import { Link, usePage } from '@inertiajs/react';

import FilterBar, { type Filters } from '@/components/FilterBar';
import StatusSelect from '@/components/StatusSelect';
import AppLayout from '@/layouts/AppLayout';
import { formatDate } from '@/lib/dates';
import type { Application } from '@/types';

interface Props {
    applications: Application[];
    filters: Filters;
}

export default function ApplicationsIndex({ applications, filters }: Props) {
    const timeZone = usePage().props.user?.timezone ?? 'UTC';

    return (
        <AppLayout
            title="Applications"
            actions={
                <Link
                    href="/applications/create"
                    className="rounded-md bg-gray-900 px-3 py-2 text-sm font-medium text-white hover:bg-gray-700"
                >
                    New application
                </Link>
            }
        >
            <FilterBar filters={filters} />
            {applications.length === 0 ? (
                <p className="text-sm text-gray-700">No applications match.</p>
            ) : (
                <div className="overflow-x-auto rounded-lg border border-gray-200 bg-white">
                    <table className="w-full text-left text-sm">
                        <thead className="border-b border-gray-200 text-gray-600">
                            <tr>
                                <th className="px-4 py-2 font-medium">Role</th>
                                <th className="px-4 py-2 font-medium">Company</th>
                                <th className="px-4 py-2 font-medium">Status</th>
                                <th className="px-4 py-2 font-medium">Applied</th>
                                <th className="px-4 py-2 font-medium">Last activity</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-gray-100">
                            {applications.map((a) => (
                                <tr key={a.id}>
                                    <td className="px-4 py-2">
                                        <Link href={`/applications/${a.id}`} className="font-medium hover:underline">
                                            {a.title}
                                        </Link>
                                    </td>
                                    <td className="px-4 py-2">
                                        <Link href={`/companies/${a.company_id}`} className="hover:underline">
                                            {a.company?.name}
                                        </Link>
                                    </td>
                                    <td className="px-4 py-2">
                                        <StatusSelect application={a} />
                                    </td>
                                    <td className="px-4 py-2 text-gray-600">{a.applied_at ?? '—'}</td>
                                    <td className="px-4 py-2 text-gray-600">{formatDate(a.updated_at, timeZone)}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </AppLayout>
    );
}
