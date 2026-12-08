import type { InputHTMLAttributes } from 'react';

interface Props extends InputHTMLAttributes<HTMLInputElement> {
    label: string;
    name: string;
    error?: string;
}

export default function TextField({ label, name, error, ...input }: Props) {
    return (
        <label className="flex flex-col gap-1 text-sm">
            <span className="font-medium text-gray-700">{label}</span>
            <input
                name={name}
                aria-invalid={error ? true : undefined}
                className="rounded-md border border-gray-300 px-3 py-2 focus:border-gray-900 focus:outline-none read-only:bg-gray-50 aria-invalid:border-red-500"
                {...input}
            />
            {error && <span className="text-red-600">{error}</span>}
        </label>
    );
}
