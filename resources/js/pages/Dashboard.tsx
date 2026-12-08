import { Form, Head, usePage } from '@inertiajs/react';

export default function Dashboard() {
    const { flash, props } = usePage();

    return (
        <div className="min-h-screen bg-gray-50 text-gray-900">
            <Head title="Dashboard" />
            <header className="flex items-center justify-between border-b border-gray-200 bg-white px-6 py-3">
                <span className="font-semibold">{props.name}</span>
                <Form action="/logout" method="post">
                    <button type="submit" className="text-sm text-gray-700 hover:underline">
                        Log out
                    </button>
                </Form>
            </header>
            <main className="flex flex-col gap-4 p-6">
                {flash.status && (
                    <p role="status" className="rounded-md bg-green-50 px-3 py-2 text-sm text-green-800">
                        {flash.status}
                    </p>
                )}
                <h1 className="text-xl font-semibold">Hello, {props.user?.name}</h1>
                <p className="text-sm text-gray-700">Your job hunt board is coming soon.</p>
            </main>
        </div>
    );
}
