// Timestamps arrive from Go in UTC (ISO 8601) and are shown in the user's timezone.
// The locale and zone are fixed, never the browser's, so the server-side render and
// the browser render produce the same text.

export function formatDateTime(iso: string, timeZone: string): string {
    return new Intl.DateTimeFormat('en-GB', { timeZone, dateStyle: 'medium', timeStyle: 'short' }).format(
        new Date(iso),
    );
}

export function formatDate(iso: string, timeZone: string): string {
    return new Intl.DateTimeFormat('en-GB', { timeZone, dateStyle: 'medium' }).format(new Date(iso));
}

// toLocalInput gives the value an <input type="datetime-local"> wants ("2026-12-09T14:30")
// for a moment, in timeZone. The sv-SE locale happens to format as "2026-12-09 14:30".
export function toLocalInput(iso: string, timeZone: string): string {
    return new Intl.DateTimeFormat('sv-SE', {
        timeZone,
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        hour: '2-digit',
        minute: '2-digit',
    })
        .format(new Date(iso))
        .replace(' ', 'T');
}

// daysAgo describes how long ago iso was, counted from now (both ISO timestamps).
export function daysAgo(iso: string, now: string): string {
    const days = Math.floor((Date.parse(now) - Date.parse(iso)) / 86_400_000);
    if (days <= 0) {
        return 'today';
    }

    return days === 1 ? '1 day ago' : `${days} days ago`;
}
