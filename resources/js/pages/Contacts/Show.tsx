import { Form, Link } from '@inertiajs/react';

import StatusBadge from '@/components/StatusBadge';
import AppLayout from '@/layouts/AppLayout';
import { type Contact, contactRoleLabels } from '@/types';

export default function ContactShow({ contact: c }: { contact: Contact }) {
    const applications = c.applications ?? [];

    return (
        <AppLayout
            title={c.name}
            actions={
                <>
                    <Link href={`/contacts/${c.id}/edit`} className="text-sm text-gray-700 hover:underline">
                        Edit
                    </Link>
                    <Form
                        action={`/contacts/${c.id}`}
                        method="delete"
                        onBefore={() => confirm('Delete this contact? It will be removed from its applications.')}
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
                    <dt className="text-gray-600">Company</dt>
                    <dd>
                        {c.company ? (
                            <Link href={`/companies/${c.company.id}`} className="underline">
                                {c.company.name}
                            </Link>
                        ) : (
                            '—'
                        )}
                    </dd>
                </div>
                <div>
                    <dt className="text-gray-600">Job title</dt>
                    <dd>{c.job_title ?? '—'}</dd>
                </div>
                <div>
                    <dt className="text-gray-600">Email</dt>
                    <dd>
                        {c.email ? (
                            <a href={`mailto:${c.email}`} className="underline">
                                {c.email}
                            </a>
                        ) : (
                            '—'
                        )}
                    </dd>
                </div>
                <div>
                    <dt className="text-gray-600">Phone</dt>
                    <dd>
                        {c.phone ? (
                            <a href={`tel:${c.phone}`} className="underline">
                                {c.phone}
                            </a>
                        ) : (
                            '—'
                        )}
                    </dd>
                </div>
                <div>
                    <dt className="text-gray-600">LinkedIn</dt>
                    <dd>
                        {c.linkedin_url ? (
                            <a href={c.linkedin_url} target="_blank" rel="noreferrer" className="underline">
                                Profile
                            </a>
                        ) : (
                            '—'
                        )}
                    </dd>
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
                    <p className="text-sm text-gray-700">Not linked to any application yet.</p>
                ) : (
                    <ul className="divide-y divide-gray-100 rounded-lg border border-gray-200 bg-white text-sm">
                        {applications.map((a) => (
                            <li key={a.id} className="flex flex-wrap items-center justify-between gap-4 px-4 py-2">
                                <span>
                                    <Link href={`/applications/${a.id}`} className="font-medium hover:underline">
                                        {a.title}
                                    </Link>
                                    <span className="text-gray-600">
                                        {' '}
                                        at {a.company?.name} · {contactRoleLabels[a.join.role]}
                                    </span>
                                </span>
                                <StatusBadge status={a.status} />
                            </li>
                        ))}
                    </ul>
                )}
            </section>
        </AppLayout>
    );
}
