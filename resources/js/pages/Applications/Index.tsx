import { Link } from '@inertiajs/react';

import StatusBadge from '@/components/StatusBadge';
import AppLayout from '@/layouts/AppLayout';
import type { Application } from '@/types';

export default function ApplicationsIndex({ applications }: { applications: Application[] }) {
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
            {applications.length === 0 ? (
                <p className="text-sm text-gray-700">No applications yet. Add the first job you're interested in.</p>
            ) : (
                <div className="overflow-x-auto rounded-lg border border-gray-200 bg-white">
                    <table className="w-full text-left text-sm">
                        <thead className="border-b border-gray-200 text-gray-600">
                            <tr>
                                <th className="px-4 py-2 font-medium">Role</th>
                                <th className="px-4 py-2 font-medium">Company</th>
                                <th className="px-4 py-2 font-medium">Status</th>
                                <th className="px-4 py-2 font-medium">Applied</th>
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
                                        <StatusBadge status={a.status} />
                                    </td>
                                    <td className="px-4 py-2 text-gray-600">{a.applied_at ?? '—'}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </AppLayout>
    );
}
