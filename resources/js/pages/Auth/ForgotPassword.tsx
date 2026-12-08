import { Form, Link } from '@inertiajs/react';

import SubmitButton from '@/components/SubmitButton';
import TextField from '@/components/TextField';
import AuthLayout from '@/layouts/AuthLayout';

export default function ForgotPassword() {
    return (
        <AuthLayout title="Reset your password">
            <p className="text-sm text-gray-700">
                Enter your email and we'll send you a link to choose a new password.
            </p>
            <Form action="/forgot-password" method="post" className="flex flex-col gap-4">
                {({ errors, processing }) => (
                    <>
                        <TextField
                            label="Email"
                            name="email"
                            type="email"
                            autoComplete="username"
                            required
                            autoFocus
                            error={errors.email}
                        />
                        <SubmitButton processing={processing}>Email reset link</SubmitButton>
                    </>
                )}
            </Form>
            <Link href="/login" className="text-sm text-gray-700 hover:underline">
                Back to log in
            </Link>
        </AuthLayout>
    );
}
