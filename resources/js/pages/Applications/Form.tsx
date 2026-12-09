import { Form, Link } from '@inertiajs/react';

import SelectField from '@/components/SelectField';
import SubmitButton from '@/components/SubmitButton';
import TextAreaField from '@/components/TextAreaField';
import TextField from '@/components/TextField';
import AppLayout from '@/layouts/AppLayout';
import {
    type Application,
    employmentTypeLabels,
    salaryPeriodLabels,
    sourceLabels,
    statusLabels,
    workModeLabels,
} from '@/types';

interface Props {
    // null on the create page.
    application: Application | null;
    companyNames: string[];
}

export default function ApplicationForm({ application, companyNames }: Props) {
    const a = application;

    return (
        <AppLayout title={a ? `Edit ${a.title}` : 'New application'}>
            <Form
                action={a ? `/applications/${a.id}` : '/applications'}
                method={a ? 'put' : 'post'}
                className="flex flex-col gap-4 rounded-lg border border-gray-200 bg-white p-6"
            >
                {({ errors, processing }) => (
                    <>
                        <div className="grid gap-4 sm:grid-cols-2">
                            <TextField
                                label="Company"
                                name="company"
                                list="company-names"
                                defaultValue={a?.company?.name}
                                required
                                autoFocus={!a}
                                error={errors.company}
                            />
                            <datalist id="company-names">
                                {companyNames.map((name) => (
                                    <option key={name} value={name} />
                                ))}
                            </datalist>
                            <TextField
                                label="Role title"
                                name="title"
                                defaultValue={a?.title}
                                required
                                error={errors.title}
                            />
                            {!a && (
                                <SelectField
                                    label="Status"
                                    name="status"
                                    options={statusLabels}
                                    defaultValue="saved"
                                    error={errors.status}
                                />
                            )}
                            <SelectField
                                label="Source"
                                name="source"
                                options={sourceLabels}
                                placeholder="Choose…"
                                defaultValue={a?.source ?? ''}
                                required
                                error={errors.source}
                            />
                            <TextField
                                label="Job posting URL"
                                name="job_url"
                                type="url"
                                defaultValue={a?.job_url ?? ''}
                                error={errors.job_url}
                            />
                            <TextField
                                label="Location"
                                name="location"
                                defaultValue={a?.location ?? ''}
                                error={errors.location}
                            />
                            <SelectField
                                label="Work mode"
                                name="work_mode"
                                options={workModeLabels}
                                placeholder="—"
                                defaultValue={a?.work_mode ?? ''}
                                error={errors.work_mode}
                            />
                            <SelectField
                                label="Employment type"
                                name="employment_type"
                                options={employmentTypeLabels}
                                placeholder="—"
                                defaultValue={a?.employment_type ?? ''}
                                error={errors.employment_type}
                            />
                            <TextField
                                label="Applied on"
                                name="applied_at"
                                type="date"
                                defaultValue={a?.applied_at ?? ''}
                                error={errors.applied_at}
                            />
                            <TextField
                                label="Resume version"
                                name="resume_version"
                                defaultValue={a?.resume_version ?? ''}
                                error={errors.resume_version}
                            />
                        </div>
                        <fieldset className="grid gap-4 sm:grid-cols-4">
                            <legend className="mb-2 text-sm font-medium text-gray-700">Salary (whole units)</legend>
                            <TextField
                                label="Minimum"
                                name="salary_min"
                                type="number"
                                min={0}
                                defaultValue={a?.salary_min ?? ''}
                                error={errors.salary_min}
                            />
                            <TextField
                                label="Maximum"
                                name="salary_max"
                                type="number"
                                min={0}
                                defaultValue={a?.salary_max ?? ''}
                                error={errors.salary_max}
                            />
                            <TextField
                                label="Currency"
                                name="salary_currency"
                                placeholder="EGP"
                                maxLength={3}
                                defaultValue={a?.salary_currency ?? ''}
                                error={errors.salary_currency}
                            />
                            <SelectField
                                label="Period"
                                name="salary_period"
                                options={salaryPeriodLabels}
                                placeholder="—"
                                defaultValue={a?.salary_period ?? ''}
                                error={errors.salary_period}
                            />
                        </fieldset>
                        <TextAreaField
                            label="Job description"
                            name="job_description"
                            rows={8}
                            defaultValue={a?.job_description ?? ''}
                            error={errors.job_description}
                        />
                        <div className="flex items-center gap-4">
                            <SubmitButton processing={processing}>{a ? 'Save' : 'Add application'}</SubmitButton>
                            <Link
                                href={a ? `/applications/${a.id}` : '/applications'}
                                className="text-sm text-gray-700 hover:underline"
                            >
                                Cancel
                            </Link>
                        </div>
                    </>
                )}
            </Form>
        </AppLayout>
    );
}
