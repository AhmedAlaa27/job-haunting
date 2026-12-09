import { Link } from '@inertiajs/react';

import AppLayout from '@/layouts/AppLayout';
import type { Company } from '@/types';

export default function CompaniesIndex({ companies }: { companies: Company[] }) {
    return (
        <AppLayout
            title="Companies"
            actions={
                <Link
                    href="/companies/create"
                    className="rounded-md bg-gray-900 px-3 py-2 text-sm font-medium text-white hover:bg-gray-700"
                >
                    New company
                </Link>
            }
        >
            {companies.length === 0 ? (
                <p className="text-sm text-gray-700">
                    No companies yet. They're also added when you create an application.
                </p>
            ) : (
                <div className="overflow-x-auto rounded-lg border border-gray-200 bg-white">
                    <table className="w-full text-left text-sm">
                        <thead className="border-b border-gray-200 text-gray-600">
                            <tr>
                                <th className="px-4 py-2 font-medium">Name</th>
                                <th className="px-4 py-2 font-medium">Location</th>
                                <th className="px-4 py-2 text-right font-medium">Applications</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-gray-100">
                            {companies.map((c) => (
                                <tr key={c.id}>
                                    <td className="px-4 py-2">
                                        <Link href={`/companies/${c.id}`} className="font-medium hover:underline">
                                            {c.name}
                                        </Link>
                                    </td>
                                    <td className="px-4 py-2 text-gray-600">{c.location ?? '—'}</td>
                                    <td className="px-4 py-2 text-right">{c.applications_count}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </AppLayout>
    );
}
