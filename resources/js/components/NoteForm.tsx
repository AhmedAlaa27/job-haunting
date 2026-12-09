import { Form } from '@inertiajs/react';

import SubmitButton from '@/components/SubmitButton';
import TextAreaField from '@/components/TextAreaField';
import TextField from '@/components/TextField';
import { toLocalInput } from '@/lib/dates';
import type { ApplicationEvent } from '@/types';

interface Props {
    applicationId: number;
    timeZone: string;
    // The note to edit; without one, the form adds a new note.
    note?: ApplicationEvent;
    onDone?: () => void;
}

export default function NoteForm({ applicationId, timeZone, note, onDone }: Props) {
    const base = `/applications/${applicationId}/notes`;

    return (
        <Form
            action={note ? `${base}/${note.id}` : base}
            method={note ? 'patch' : 'post'}
            // Stay on the Timeline tab after saving, instead of remounting the page.
            options={{ preserveScroll: true, preserveState: true }}
            resetOnSuccess
            onSuccess={onDone}
            className="flex flex-col gap-3"
        >
            {({ errors, processing }) => (
                <>
                    <TextAreaField
                        label={note ? 'Note' : 'Add a note'}
                        name="body"
                        rows={3}
                        defaultValue={note?.body ?? ''}
                        required
                        error={errors.body}
                    />
                    <div className="flex flex-wrap items-end gap-4">
                        <TextField
                            label="When (leave empty for now)"
                            name="occurred_at"
                            type="datetime-local"
                            defaultValue={note ? toLocalInput(note.occurred_at, timeZone) : ''}
                            error={errors.occurred_at}
                        />
                        <SubmitButton processing={processing}>{note ? 'Save note' : 'Add note'}</SubmitButton>
                        {onDone && (
                            <button
                                type="button"
                                onClick={onDone}
                                className="py-2 text-sm text-gray-700 hover:underline"
                            >
                                Cancel
                            </button>
                        )}
                    </div>
                </>
            )}
        </Form>
    );
}
