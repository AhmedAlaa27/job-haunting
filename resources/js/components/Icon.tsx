// Stroke icons drawn on a 24×24 grid. Status names double as icon names.
const paths = {
    board: 'M4 3h5v18H4zM15 3h5v11h-5z',
    applications: 'M6 3h9l4 4v14H6zM9 12h7M9 16h7',
    companies: 'M5 21V4h10v17M15 9h4v12M3 21h18M8 8h4M8 12h4',
    contacts: 'M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM4 21c1-4 4-6 8-6s7 2 8 6',
    settings:
        'M4 7h9M19 7h1M4 17h1M11 17h9M16 9.5a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5zM8 19.5a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5z',
    briefcase: 'M3 7h18v13H3zM9 7V4h6v3M3 13h18',
    moon: 'M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z',
    sun: 'M12 16a4 4 0 1 0 0-8 4 4 0 0 0 0 8zM12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4',
    saved: 'M6 3h12v18l-6-4-6 4z',
    applied: 'M3 11l18-8-8 18-2-8z',
    screening: 'M5 4h4l2 5-3 2a12 12 0 0 0 5 5l2-3 5 2v4a2 2 0 0 1-2 2C10 21 3 14 3 6a2 2 0 0 1 2-2z',
    interview: 'M4 5h16v11H10l-5 4v-4H4z',
    offer: 'M12 3l2.8 5.7 6.2.9-4.5 4.4 1.1 6.2-5.6-3-5.6 3 1.1-6.2L3 9.6l6.2-.9z',
    rejected: 'M6 6l12 12M18 6L6 18',
    ghosted: 'M5 21V11a7 7 0 0 1 14 0v10l-2.5-2-2 2-2.5-2-2.5 2-2-2zM9 11h.01M15 11h.01',
};

export default function Icon({ name, className = 'size-4' }: { name: keyof typeof paths; className?: string }) {
    return (
        <svg
            aria-hidden="true"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2.5"
            strokeLinecap="round"
            strokeLinejoin="round"
            className={className}
        >
            <path d={paths[name]} />
        </svg>
    );
}
