import { Form, Link } from '@inertiajs/react';

import StatusBadge from '@/components/StatusBadge';
import AppLayout from '@/layouts/AppLayout';
import type { Company } from '@/types';

export default function CompanyShow({ company: c }: { company: Company }) {
    const applications = c.applications ?? [];
    const contacts = c.contacts ?? [];

    return (
        <AppLayout
            title={c.name}
            actions={
                <>
                    <Link href={`/companies/${c.id}/edit`} className="text-sm text-gray-700 hover:underline">
                        Edit
                    </Link>
                    <Form
                        action={`/companies/${c.id}`}
                        method="delete"
                        onBefore={() => confirm('Delete this company?')}
                    >
                        <button type="submit" className="text-sm text-red-700 hover:underline">
                            Delete
                        </button>
                    </Form>
                </>
            }
        >
            <dl className="grid gap-x-6 gap-y-3 rounded-lg border border-gray-200 bg-white p-6 text-sm sm:grid-cols-2">
                <div>
                    <dt className="text-gray-600">Website</dt>
                    <dd>
                        {c.website ? (
                            <a href={c.website} target="_blank" rel="noreferrer" className="underline">
                                {c.website}
                            </a>
                        ) : (
                            '—'
                        )}
                    </dd>
                </div>
                <div>
                    <dt className="text-gray-600">Location</dt>
                    <dd>{c.location ?? '—'}</dd>
                </div>
                {c.notes && (
                    <div className="sm:col-span-2">
                        <dt className="text-gray-600">Notes</dt>
                        <dd className="whitespace-pre-wrap">{c.notes}</dd>
                    </div>
                )}
            </dl>
            <section className="flex flex-col gap-2">
                <h2 className="font-medium">Applications</h2>
                {applications.length === 0 ? (
                    <p className="text-sm text-gray-700">None yet.</p>
                ) : (
                    <ul className="divide-y divide-gray-100 rounded-lg border border-gray-200 bg-white text-sm">
                        {applications.map((a) => (
                            <li key={a.id} className="flex items-center justify-between gap-4 px-4 py-2">
                                <Link href={`/applications/${a.id}`} className="font-medium hover:underline">
                                    {a.title}
                                </Link>
                                <StatusBadge status={a.status} />
                            </li>
                        ))}
                    </ul>
                )}
            </section>
            <section className="flex flex-col gap-2">
                <h2 className="font-medium">Contacts</h2>
                {contacts.length === 0 ? (
                    <p className="text-sm text-gray-700">None yet.</p>
                ) : (
                    <ul className="divide-y divide-gray-100 rounded-lg border border-gray-200 bg-white text-sm">
                        {contacts.map((contact) => (
                            <li key={contact.id} className="flex items-center justify-between gap-4 px-4 py-2">
                                <Link href={`/contacts/${contact.id}`} className="font-medium hover:underline">
                                    {contact.name}
                                </Link>
                                <span className="text-gray-600">{contact.job_title}</span>
                            </li>
                        ))}
                    </ul>
                )}
            </section>
        </AppLayout>
    );
}
