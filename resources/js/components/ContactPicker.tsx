import { Form, Link } from '@inertiajs/react';

import SelectField from '@/components/SelectField';
import SubmitButton from '@/components/SubmitButton';
import { type Contact, contactRoleLabels } from '@/types';

interface Props {
    applicationId: number;
    // The user's contacts that aren't on this application yet.
    contacts: Contact[];
}

// ContactPicker links one of the user's contacts to an application, in a role.
export default function ContactPicker({ applicationId, contacts }: Props) {
    if (contacts.length === 0) {
        return (
            <p className="text-sm text-gray-700">
                No contacts to link.{' '}
                <Link href="/contacts/create" className="underline">
                    Add a contact
                </Link>{' '}
                first.
            </p>
        );
    }

    return (
        <Form
            action={`/applications/${applicationId}/contacts`}
            method="post"
            options={{ preserveScroll: true, preserveState: true }}
            resetOnSuccess
            className="flex flex-wrap items-end gap-4"
        >
            {({ errors, processing }) => (
                <>
                    <SelectField
                        label="Contact"
                        name="contact_id"
                        options={Object.fromEntries(contacts.map((c) => [c.id, c.name]))}
                        placeholder="Choose…"
                        defaultValue=""
                        required
                        error={errors.contact_id}
                    />
                    <SelectField
                        label="Role"
                        name="role"
                        options={contactRoleLabels}
                        defaultValue="recruiter"
                        error={errors.role}
                    />
                    <SubmitButton processing={processing}>Link contact</SubmitButton>
                </>
            )}
        </Form>
    );
}
