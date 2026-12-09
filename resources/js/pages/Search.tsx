import { Link, router } from '@inertiajs/react';
import { Fragment, useEffect, useState } from 'react';

import AppLayout from '@/layouts/AppLayout';

// Mirrors tracking.Result in Go.
interface Result {
    kind: 'application' | 'company' | 'contact' | 'note';
    ref_id: number;
    parent_id: number | null;
    title: string;
    snippet: string;
}

interface Props {
    q: string;
    results: Result[];
}

const groups: { kind: Result['kind']; label: string }[] = [
    { kind: 'application', label: 'Applications' },
    { kind: 'company', label: 'Companies' },
    { kind: 'contact', label: 'Contacts' },
    { kind: 'note', label: 'Notes' },
];

function href(r: Result): string {
    switch (r.kind) {
        case 'application':
            return `/applications/${r.ref_id}`;
        case 'company':
            return `/companies/${r.ref_id}`;
        case 'contact':
            return `/contacts/${r.ref_id}`;
        case 'note':
            return `/applications/${r.parent_id}`;
    }
}

// Highlighted shows a snippet with its matched words marked. The server wraps
// each match in \u0002…\u0003; the text is rendered as text, never as HTML.
function Highlighted({ text }: { text: string }) {
    return (
        <>
            {text.split('\u0002').map((part, i) => {
                if (i === 0) {
                    return <Fragment key={i}>{part}</Fragment>;
                }
                const [hit, rest] = part.split('\u0003');
                return (
                    <Fragment key={i}>
                        <mark className="rounded bg-yellow-100 px-0.5">{hit}</mark>
                        {rest}
                    </Fragment>
                );
            })}
        </>
    );
}

export default function Search({ q, results }: Props) {
    const [query, setQuery] = useState(q);

    // Search as you type: ask the server 250 ms after the last keystroke.
    useEffect(() => {
        if (query === q) {
            return;
        }
        const timer = setTimeout(() => {
            router.get('/search', { q: query }, { preserveState: true, preserveScroll: true, replace: true });
        }, 250);

        return () => clearTimeout(timer);
    }, [query, q]);

    return (
        <AppLayout title="Search">
            <input
                type="search"
                aria-label="Search everything"
                placeholder="Search applications, companies, contacts and notes"
                value={query}
                onChange={(e) => setQuery(e.currentTarget.value)}
                autoFocus
                className="rounded-md border border-gray-300 bg-white px-3 py-2 text-sm focus:border-gray-900 focus:outline-none"
            />
            {q.trim() !== '' && results.length === 0 && <p className="text-sm text-gray-700">Nothing matches “{q}”.</p>}
            {groups.map(({ kind, label }) => {
                const items = results.filter((r) => r.kind === kind);
                if (items.length === 0) {
                    return null;
                }
                return (
                    <section key={kind} className="flex flex-col gap-2">
                        <h2 className="font-medium">{label}</h2>
                        <ul className="divide-y divide-gray-100 rounded-lg border border-gray-200 bg-white text-sm">
                            {items.map((r) => (
                                <li key={`${r.kind}-${r.ref_id}`} className="flex flex-col gap-1 px-4 py-2">
                                    <Link href={href(r)} className="font-medium hover:underline">
                                        {kind === 'note' ? `Note on ${r.title}` : r.title}
                                    </Link>
                                    {r.snippet && (
                                        <p className="text-gray-700">
                                            <Highlighted text={r.snippet} />
                                        </p>
                                    )}
                                </li>
                            ))}
                        </ul>
                    </section>
                );
            })}
        </AppLayout>
    );
}
