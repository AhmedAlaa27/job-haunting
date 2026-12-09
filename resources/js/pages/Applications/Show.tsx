import { Form, Link } from '@inertiajs/react';

import StatusBadge from '@/components/StatusBadge';
import AppLayout from '@/layouts/AppLayout';
import { type Application, employmentTypeLabels, salaryPeriodLabels, sourceLabels, workModeLabels } from '@/types';

function salary(a: Application): string | null {
    if (a.salary_min === null && a.salary_max === null) {
        return null;
    }
    const range = [a.salary_min, a.salary_max].filter((n) => n !== null).join('–');
    const period = a.salary_period ? ` ${salaryPeriodLabels[a.salary_period]}` : '';

    return `${range} ${a.salary_currency ?? ''}${period}`.trim();
}

export default function ApplicationShow({ application: a }: { application: Application }) {
    const details: [string, string | null][] = [
        ['Source', sourceLabels[a.source]],
        ['Location', a.location],
        ['Work mode', a.work_mode && workModeLabels[a.work_mode]],
        ['Employment type', a.employment_type && employmentTypeLabels[a.employment_type]],
        ['Salary', salary(a)],
        ['Applied on', a.applied_at],
        ['Resume version', a.resume_version],
    ];

    return (
        <AppLayout
            title={a.title}
            actions={
                <>
                    <Link href={`/applications/${a.id}/edit`} className="text-sm text-gray-700 hover:underline">
                        Edit
                    </Link>
                    <Form
                        action={`/applications/${a.id}`}
                        method="delete"
                        onBefore={() => confirm('Delete this application and its timeline?')}
                    >
                        <button type="submit" className="text-sm text-red-700 hover:underline">
                            Delete
                        </button>
                    </Form>
                </>
            }
        >
            <div className="flex flex-wrap items-center gap-3 text-sm">
                <Link href={`/companies/${a.company_id}`} className="font-medium hover:underline">
                    {a.company?.name}
                </Link>
                <StatusBadge status={a.status} />
                {a.job_url && (
                    <a href={a.job_url} target="_blank" rel="noreferrer" className="text-gray-700 underline">
                        Job posting
                    </a>
                )}
            </div>
            <dl className="grid gap-x-6 gap-y-3 rounded-lg border border-gray-200 bg-white p-6 text-sm sm:grid-cols-2">
                {details.map(([term, value]) => (
                    <div key={term}>
                        <dt className="text-gray-600">{term}</dt>
                        <dd>{value ?? '—'}</dd>
                    </div>
                ))}
            </dl>
            {a.job_description && (
                <section className="flex flex-col gap-2">
                    <h2 className="font-medium">Job description</h2>
                    <p className="rounded-lg border border-gray-200 bg-white p-6 text-sm whitespace-pre-wrap">
                        {a.job_description}
                    </p>
                </section>
            )}
        </AppLayout>
    );
}
