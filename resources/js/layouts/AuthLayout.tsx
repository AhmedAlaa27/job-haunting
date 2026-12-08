import { Head, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

interface Props {
    title: string;
    children: ReactNode;
}

export default function AuthLayout({ title, children }: Props) {
    const { flash, props } = usePage();
    const status = flash.status ?? props.status;

    return (
        <div className="flex min-h-screen items-center justify-center bg-gray-50 px-6 text-gray-900">
            <Head title={title} />
            <main className="flex w-full max-w-sm flex-col gap-6 rounded-lg border border-gray-200 bg-white p-8 shadow-sm">
                <h1 className="text-xl font-semibold">{title}</h1>
                {status && (
                    <p role="status" className="rounded-md bg-green-50 px-3 py-2 text-sm text-green-800">
                        {status}
                    </p>
                )}
                {children}
            </main>
        </div>
    );
}
