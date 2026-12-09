import type { TextareaHTMLAttributes } from 'react';

interface Props extends TextareaHTMLAttributes<HTMLTextAreaElement> {
    label: string;
    name: string;
    error?: string;
}

export default function TextAreaField({ label, name, error, ...textarea }: Props) {
    return (
        <label className="flex flex-col gap-1 text-sm">
            <span className="font-medium text-gray-700">{label}</span>
            <textarea
                name={name}
                aria-invalid={error ? true : undefined}
                className="rounded-md border border-gray-300 px-3 py-2 focus:border-gray-900 focus:outline-none aria-invalid:border-red-500"
                {...textarea}
            />
            {error && <span className="text-red-600">{error}</span>}
        </label>
    );
}
