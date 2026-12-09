import { Form, Link } from '@inertiajs/react';

import SubmitButton from '@/components/SubmitButton';
import TextAreaField from '@/components/TextAreaField';
import TextField from '@/components/TextField';
import AppLayout from '@/layouts/AppLayout';
import type { Company } from '@/types';

// company is null on the create page.
export default function CompanyForm({ company: c }: { company: Company | null }) {
    return (
        <AppLayout title={c ? `Edit ${c.name}` : 'New company'}>
            <Form
                action={c ? `/companies/${c.id}` : '/companies'}
                method={c ? 'put' : 'post'}
                className="flex flex-col gap-4 rounded-lg border border-gray-200 bg-white p-6"
            >
                {({ errors, processing }) => (
                    <>
                        <TextField
                            label="Name"
                            name="name"
                            defaultValue={c?.name}
                            required
                            autoFocus={!c}
                            error={errors.name}
                        />
                        <TextField
                            label="Website"
                            name="website"
                            type="url"
                            defaultValue={c?.website ?? ''}
                            error={errors.website}
                        />
                        <TextField
                            label="Location"
                            name="location"
                            defaultValue={c?.location ?? ''}
                            error={errors.location}
                        />
                        <TextAreaField
                            label="Notes"
                            name="notes"
                            rows={5}
                            defaultValue={c?.notes ?? ''}
                            error={errors.notes}
                        />
                        <div className="flex items-center gap-4">
                            <SubmitButton processing={processing}>{c ? 'Save' : 'Add company'}</SubmitButton>
                            <Link
                                href={c ? `/companies/${c.id}` : '/companies'}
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
