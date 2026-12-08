import { Form } from '@inertiajs/react';

import SubmitButton from '@/components/SubmitButton';
import AuthLayout from '@/layouts/AuthLayout';

export default function VerifyEmail({ email }: { email: string }) {
    return (
        <AuthLayout title="Verify your email">
            <p className="text-sm text-gray-700">
                We sent a verification link to <strong>{email}</strong>. Open it to finish setting up your account.
            </p>
            <div className="flex items-center justify-between gap-4">
                <Form action="/email/verification-notification" method="post">
                    {({ processing }) => <SubmitButton processing={processing}>Resend link</SubmitButton>}
                </Form>
                <Form action="/logout" method="post">
                    <button type="submit" className="text-sm text-gray-700 hover:underline">
                        Log out
                    </button>
                </Form>
            </div>
        </AuthLayout>
    );
}
