import { Form, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import SelectField from '@/components/SelectField';
import SubmitButton from '@/components/SubmitButton';
import AppLayout from '@/layouts/AppLayout';
import { formatDateTime } from '@/lib/dates';

interface Props {
    // null when Google Calendar isn't connected.
    calendar: { google_email: string; calendar_name: string; connected_at: string; ready: boolean } | null;
    googleSignInLinked: boolean;
}

export default function Settings({ calendar, googleSignInLinked }: Props) {
    const timeZone = usePage().props.user?.timezone ?? 'UTC';
    // The browser's own timezone list, filled in after the first render so the
    // server-side render and the browser's agree.
    const [zones, setZones] = useState([timeZone]);
    useEffect(() => setZones(Intl.supportedValuesOf('timeZone')), []);

    return (
        <AppLayout title="Settings">
            <section className="flex flex-col gap-4 rounded-lg border border-gray-200 bg-white p-6">
                <h2 className="font-medium">Timezone</h2>
                <Form action="/settings" method="put" className="flex flex-wrap items-end gap-4">
                    {({ errors, processing }) => (
                        <>
                            <SelectField
                                label="Times are shown in"
                                name="timezone"
                                options={Object.fromEntries(zones.map((z) => [z, z.replaceAll('_', ' ')]))}
                                defaultValue={timeZone}
                                key={zones.length}
                                error={errors.timezone}
                            />
                            <SubmitButton processing={processing}>Save</SubmitButton>
                        </>
                    )}
                </Form>
            </section>

            <section className="flex flex-col gap-3 rounded-lg border border-gray-200 bg-white p-6 text-sm">
                <h2 className="font-medium">Google Calendar</h2>
                {calendar ? (
                    <>
                        <p className="text-gray-700">
                            Connected as <strong>{calendar.google_email}</strong> since{' '}
                            {formatDateTime(calendar.connected_at, timeZone)}. Reminders go to the “
                            {calendar.calendar_name}” calendar
                            {calendar.ready ? '' : ', which is created with the first reminder'}.
                        </p>
                        <Form
                            action="/settings/calendar"
                            method="delete"
                            onBefore={() => confirm('Disconnect Google Calendar? Reminders will stay in the app only.')}
                        >
                            <button type="submit" className="text-red-700 hover:underline">
                                Disconnect
                            </button>
                        </Form>
                    </>
                ) : (
                    <>
                        <p className="text-gray-700">
                            Connect to add your interviews and follow-ups to a “Job Hunt” calendar in Google Calendar,
                            with a phone reminder before each. The app can only see the calendar it creates.
                        </p>
                        {/* A plain link: the browser must leave the app for Google's consent screen. */}
                        <a
                            href="/settings/calendar/connect"
                            className="self-start rounded-md bg-gray-900 px-3 py-2 font-medium text-white hover:bg-gray-700"
                        >
                            Connect Google Calendar
                        </a>
                    </>
                )}
            </section>

            <section className="flex flex-col gap-3 rounded-lg border border-gray-200 bg-white p-6 text-sm">
                <h2 className="font-medium">Backup</h2>
                <p className="text-gray-700">
                    Download a copy of all your data (one SQLite file). The server has no automatic backups, so keep a
                    recent copy on your computer.
                </p>
                {/* A plain link: the browser downloads the file instead of Inertia visiting a page. */}
                <a href="/settings/backup" className="self-start text-gray-900 underline">
                    Download backup
                </a>
            </section>

            <section className="flex flex-col gap-2 rounded-lg border border-gray-200 bg-white p-6 text-sm">
                <h2 className="font-medium">Sign-in</h2>
                <p className="text-gray-700">
                    {googleSignInLinked
                        ? 'You can log in with Google or with your email and password.'
                        : 'You log in with your email and password. Use “Continue with Google” on the login page to link Google sign-in.'}
                </p>
            </section>
        </AppLayout>
    );
}
