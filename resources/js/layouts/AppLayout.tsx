import { Form, Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

interface Props {
    title: string;
    // Buttons shown beside the page title, such as "Edit".
    actions?: ReactNode;
    // Use the full window width, for the board.
    wide?: boolean;
    children: ReactNode;
}

const nav = [
    { href: '/', label: 'Board' },
    { href: '/applications', label: 'Applications' },
    { href: '/companies', label: 'Companies' },
    { href: '/contacts', label: 'Contacts' },
    { href: '/settings', label: 'Settings' },
];

export default function AppLayout({ title, actions, wide = false, children }: Props) {
    const { flash, props, url } = usePage();

    return (
        <div className="min-h-screen bg-gray-50 text-gray-900">
            <Head title={title} />
            <header className="flex items-center gap-6 border-b border-gray-200 bg-white px-6 py-3">
                <Link href="/" className="font-semibold">
                    {props.name}
                </Link>
                <nav className="flex gap-4 text-sm">
                    {nav.map(({ href, label }) => {
                        const active = href === '/' ? url === '/' : url.startsWith(href);
                        return (
                            <Link
                                key={href}
                                href={href}
                                aria-current={active ? 'page' : undefined}
                                className="text-gray-600 hover:text-gray-900 aria-[current=page]:font-medium aria-[current=page]:text-gray-900"
                            >
                                {label}
                            </Link>
                        );
                    })}
                </nav>
                <Form action="/search" method="get" className="ml-auto">
                    <input
                        type="search"
                        name="q"
                        aria-label="Search"
                        placeholder="Search…"
                        className="w-48 rounded-md border border-gray-300 px-2 py-1 text-sm focus:border-gray-900 focus:outline-none"
                    />
                </Form>
                <Form action="/logout" method="post">
                    <button type="submit" className="text-sm text-gray-700 hover:underline">
                        Log out
                    </button>
                </Form>
            </header>
            <main className={`mx-auto flex flex-col gap-6 p-6 ${wide ? '' : 'max-w-5xl'}`}>
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <h1 className="text-xl font-semibold">{title}</h1>
                    {actions && <div className="flex items-center gap-3">{actions}</div>}
                </div>
                {flash.status && (
                    <p role="status" className="rounded-md bg-green-50 px-3 py-2 text-sm text-green-800">
                        {flash.status}
                    </p>
                )}
                {children}
            </main>
        </div>
    );
}
