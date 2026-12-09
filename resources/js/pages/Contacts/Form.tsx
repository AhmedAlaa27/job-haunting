import { Form, Link } from '@inertiajs/react';

import SubmitButton from '@/components/SubmitButton';
import TextAreaField from '@/components/TextAreaField';
import TextField from '@/components/TextField';
import AppLayout from '@/layouts/AppLayout';
import type { Contact } from '@/types';

interface Props {
    // null on the create page.
    contact: Contact | null;
    companyNames: string[];
}

export default function ContactForm({ contact: c, companyNames }: Props) {
    return (
        <AppLayout title={c ? `Edit ${c.name}` : 'New contact'}>
            <Form
                action={c ? `/contacts/${c.id}` : '/contacts'}
                method={c ? 'put' : 'post'}
                className="flex flex-col gap-4 rounded-lg border border-gray-200 bg-white p-6"
            >
                {({ errors, processing }) => (
                    <>
                        <div className="grid gap-4 sm:grid-cols-2">
                            <TextField
                                label="Name"
                                name="name"
                                defaultValue={c?.name}
                                required
                                autoFocus={!c}
                                error={errors.name}
                            />
                            <TextField
                                label="Company"
                                name="company"
                                list="company-names"
                                defaultValue={c?.company?.name ?? ''}
                                error={errors.company}
                            />
                            <datalist id="company-names">
                                {companyNames.map((name) => (
                                    <option key={name} value={name} />
                                ))}
                            </datalist>
                            <TextField
                                label="Job title"
                                name="job_title"
                                defaultValue={c?.job_title ?? ''}
                                error={errors.job_title}
                            />
                            <TextField
                                label="Email"
                                name="email"
                                type="email"
                                defaultValue={c?.email ?? ''}
                                error={errors.email}
                            />
                            <TextField
                                label="Phone"
                                name="phone"
                                type="tel"
                                defaultValue={c?.phone ?? ''}
                                error={errors.phone}
                            />
                            <TextField
                                label="LinkedIn URL"
                                name="linkedin_url"
                                type="url"
                                defaultValue={c?.linkedin_url ?? ''}
                                error={errors.linkedin_url}
                            />
                        </div>
                        <TextAreaField
                            label="Notes"
                            name="notes"
                            rows={4}
                            defaultValue={c?.notes ?? ''}
                            error={errors.notes}
                        />
                        <div className="flex items-center gap-4">
                            <SubmitButton processing={processing}>{c ? 'Save' : 'Add contact'}</SubmitButton>
                            <Link
                                href={c ? `/contacts/${c.id}` : '/contacts'}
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
