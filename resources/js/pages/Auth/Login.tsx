import { Form, Link } from '@inertiajs/react';

import SubmitButton from '@/components/SubmitButton';
import TextField from '@/components/TextField';
import AuthLayout from '@/layouts/AuthLayout';

export default function Login({ canRegister }: { canRegister: boolean }) {
    return (
        <AuthLayout title="Log in">
            <Form action="/login" method="post" resetOnError={['password']} className="flex flex-col gap-4">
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
                        <TextField
                            label="Password"
                            name="password"
                            type="password"
                            autoComplete="current-password"
                            required
                            error={errors.password}
                        />
                        <label className="flex items-center gap-2 text-sm text-gray-700">
                            <input type="checkbox" name="remember" value="1" />
                            Remember me
                        </label>
                        <SubmitButton processing={processing}>Log in</SubmitButton>
                    </>
                )}
            </Form>
            <a
                href="/auth/google/redirect"
                className="rounded-md border border-gray-300 px-4 py-2 text-center text-sm font-medium hover:bg-gray-50"
            >
                Continue with Google
            </a>
            <nav className="flex justify-between text-sm text-gray-700">
                <Link href="/forgot-password" className="hover:underline">
                    Forgot your password?
                </Link>
                {canRegister && (
                    <Link href="/register" className="hover:underline">
                        Create the account
                    </Link>
                )}
            </nav>
        </AuthLayout>
    );
}
