import { Link, usePage } from '@inertiajs/react';

import AppLayout from '@/layouts/AppLayout';

export default function Dashboard() {
    const { props } = usePage();

    return (
        <AppLayout title="Board">
            <p className="text-sm text-gray-700">
                Hello, {props.user?.name}. The Kanban board arrives in a later milestone; for now, manage your{' '}
                <Link href="/applications" className="underline">
                    applications
                </Link>
                .
            </p>
        </AppLayout>
    );
}
