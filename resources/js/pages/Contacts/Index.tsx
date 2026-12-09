import { Link } from '@inertiajs/react';

import AppLayout from '@/layouts/AppLayout';
import type { Contact } from '@/types';

export default function ContactsIndex({ contacts }: { contacts: Contact[] }) {
    return (
        <AppLayout
            title="Contacts"
            actions={
                <Link
                    href="/contacts/create"
                    className="rounded-md bg-gray-900 px-3 py-2 text-sm font-medium text-white hover:bg-gray-700"
                >
                    New contact
                </Link>
            }
        >
            {contacts.length === 0 ? (
                <p className="text-sm text-gray-700">
                    No contacts yet. Add recruiters, hiring managers and referrers here.
                </p>
            ) : (
                <div className="overflow-x-auto rounded-lg border border-gray-200 bg-white">
                    <table className="w-full text-left text-sm">
                        <thead className="border-b border-gray-200 text-gray-600">
                            <tr>
                                <th className="px-4 py-2 font-medium">Name</th>
                                <th className="px-4 py-2 font-medium">Company</th>
                                <th className="px-4 py-2 font-medium">Job title</th>
                                <th className="px-4 py-2 font-medium">Email</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-gray-100">
                            {contacts.map((c) => (
                                <tr key={c.id}>
                                    <td className="px-4 py-2">
                                        <Link href={`/contacts/${c.id}`} className="font-medium hover:underline">
                                            {c.name}
                                        </Link>
                                    </td>
                                    <td className="px-4 py-2">
                                        {c.company ? (
                                            <Link href={`/companies/${c.company.id}`} className="hover:underline">
                                                {c.company.name}
                                            </Link>
                                        ) : (
                                            '—'
                                        )}
                                    </td>
                                    <td className="px-4 py-2 text-gray-600">{c.job_title ?? '—'}</td>
                                    <td className="px-4 py-2 text-gray-600">{c.email ?? '—'}</td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </AppLayout>
    );
}
