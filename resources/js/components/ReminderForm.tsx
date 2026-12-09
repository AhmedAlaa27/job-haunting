import { Form } from '@inertiajs/react';

import SelectField from '@/components/SelectField';
import SubmitButton from '@/components/SubmitButton';
import TextAreaField from '@/components/TextAreaField';
import TextField from '@/components/TextField';
import { toLocalInput } from '@/lib/dates';
import { type Reminder, reminderKindLabels } from '@/types';

interface Props {
    applicationId: number;
    timeZone: string;
    // The reminder to edit; without one, the form adds a new reminder.
    reminder?: Reminder;
    onDone?: () => void;
}

export default function ReminderForm({ applicationId, timeZone, reminder: r, onDone }: Props) {
    const base = `/applications/${applicationId}/reminders`;

    return (
        <Form
            action={r ? `${base}/${r.id}` : base}
            method={r ? 'put' : 'post'}
            options={{ preserveScroll: true, preserveState: true }}
            resetOnSuccess
            onSuccess={onDone}
            className="flex flex-col gap-3"
        >
            {({ errors, processing }) => (
                <>
                    <div className="grid gap-3 sm:grid-cols-2">
                        <SelectField
                            label="Kind"
                            name="kind"
                            options={reminderKindLabels}
                            defaultValue={r?.kind ?? 'interview'}
                            error={errors.kind}
                        />
                        <TextField
                            label="Title"
                            name="title"
                            placeholder="Interview: Backend Engineer @ Acme"
                            defaultValue={r?.title}
                            required
                            error={errors.title}
                        />
                        <TextField
                            label="Starts"
                            name="starts_at"
                            type="datetime-local"
                            defaultValue={r ? toLocalInput(r.starts_at, timeZone) : ''}
                            required
                            error={errors.starts_at}
                        />
                        <TextField
                            label="Ends (default: one hour later)"
                            name="ends_at"
                            type="datetime-local"
                            defaultValue={r ? toLocalInput(r.ends_at, timeZone) : ''}
                            error={errors.ends_at}
                        />
                        <TextField
                            label="Phone reminder (minutes before)"
                            name="remind_minutes_before"
                            type="number"
                            min={0}
                            max={40320}
                            defaultValue={r?.remind_minutes_before ?? 30}
                            error={errors.remind_minutes_before}
                        />
                    </div>
                    <TextAreaField
                        label="Notes"
                        name="notes"
                        rows={2}
                        defaultValue={r?.notes ?? ''}
                        error={errors.notes}
                    />
                    <div className="flex items-center gap-4">
                        <SubmitButton processing={processing}>{r ? 'Save reminder' : 'Add reminder'}</SubmitButton>
                        {onDone && (
                            <button type="button" onClick={onDone} className="text-sm text-gray-700 hover:underline">
                                Cancel
                            </button>
                        )}
                    </div>
                </>
            )}
        </Form>
    );
}
