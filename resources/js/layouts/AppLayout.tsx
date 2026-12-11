import { Form, Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import Icon from '@/components/Icon';

interface Props {
    title: string;
    // Buttons shown beside the page title, such as "Edit".
    actions?: ReactNode;
    // Replaces the plain page title and its buttons, for the board.
    banner?: ReactNode;
    // Use the full window width, for the board.
    wide?: boolean;
    children: ReactNode;
}

const nav = [
    { href: '/', label: 'Board', icon: 'board', color: 'bg-applied' },
    { href: '/applications', label: 'Applications', icon: 'applications', color: 'bg-rejected' },
    { href: '/companies', label: 'Companies', icon: 'companies', color: 'bg-offer' },
    { href: '/contacts', label: 'Contacts', icon: 'contacts', color: 'bg-screening' },
    { href: '/settings', label: 'Settings', icon: 'settings', color: 'bg-saved' },
] as const;

// The saved choice is read back by the script in app.html.
function toggleTheme() {
    const dark = document.documentElement.classList.toggle('dark');
    localStorage.theme = dark ? 'dark' : 'light';
}

export default function AppLayout({ title, actions, banner, wide = false, children }: Props) {
    const { flash, props, url } = usePage();

    return (
        <div className="flex min-h-screen flex-col bg-gray-50 text-gray-900 md:flex-row">
            <Head title={title} />
            <aside className="flex flex-col gap-3 border-b border-gray-200 bg-sidebar p-3 md:sticky md:top-0 md:h-screen md:w-56 md:shrink-0 md:overflow-y-auto md:border-r md:border-b-0">
                <Link href="/" className="flex items-center gap-2.5 px-1.5 py-1 text-lg font-black uppercase">
                    <span className="flex size-8 shrink-0 items-center justify-center rounded-md border-2 border-on-status bg-interview text-on-status">
                        <Icon name="briefcase" />
                    </span>
                    {props.name}
                </Link>
                <nav className="flex flex-wrap gap-1 text-sm font-bold md:flex-col">
                    {nav.map(({ href, label, icon, color }) => {
                        const active = href === '/' ? url === '/' : url.startsWith(href);
                        return (
                            <Link
                                key={href}
                                href={href}
                                aria-current={active ? 'page' : undefined}
                                className="group flex items-center gap-3 rounded-md border-2 border-transparent px-2.5 py-2 hover:bg-gray-100 aria-[current=page]:border-black/15 aria-[current=page]:bg-applied aria-[current=page]:text-on-status"
                            >
                                <span
                                    className={`flex size-6 items-center justify-center rounded-sm text-on-status group-aria-[current=page]:bg-[#fff]/45 ${color}`}
                                >
                                    <Icon name={icon} className="size-3.5" />
                                </span>
                                {label}
                            </Link>
                        );
                    })}
                </nav>
                <div className="flex items-center gap-2 md:mt-auto md:flex-col md:items-stretch">
                    <button
                        type="button"
                        onClick={toggleTheme}
                        className="flex items-center gap-2.5 rounded-md border border-black/15 bg-interview px-3.5 py-2.5 text-sm font-semibold text-on-status shadow-[0_3px_0_rgb(0_0_0/0.18)]"
                    >
                        <Icon name="moon" className="size-4 dark:hidden" />
                        <Icon name="sun" className="hidden size-4 dark:block" />
                        <span className="dark:hidden">Dark mode</span>
                        <span className="hidden dark:inline">Light mode</span>
                    </button>
                    <Form action="/logout" method="post">
                        <button type="submit" className="px-2 py-2.5 text-sm font-bold text-gray-500 hover:underline">
                            Log out
                        </button>
                    </Form>
                </div>
            </aside>
            <div className="flex min-w-0 flex-1 flex-col">
                <header className="flex justify-end border-b border-gray-200 bg-white px-6 py-2.5">
                    <Form action="/search" method="get" className="w-full sm:w-72">
                        <input
                            type="search"
                            name="q"
                            aria-label="Search"
                            placeholder="Search everything"
                            className="w-full rounded-md border border-gray-300 bg-gray-50 px-3 py-2 text-sm font-medium focus:border-gray-900 focus:outline-none"
                        />
                    </Form>
                </header>
                <main className={`flex w-full flex-col gap-6 p-6 ${wide ? '' : 'mx-auto max-w-5xl'}`}>
                    {banner ?? (
                        <div className="flex flex-wrap items-center justify-between gap-4">
                            <h1 className="text-3xl font-black">{title}</h1>
                            {actions && <div className="flex items-center gap-3">{actions}</div>}
                        </div>
                    )}
                    {flash.status && (
                        <p role="status" className="rounded-md bg-green-50 px-3 py-2 text-sm text-green-800">
                            {flash.status}
                        </p>
                    )}
                    {children}
                </main>
            </div>
        </div>
    );
}
