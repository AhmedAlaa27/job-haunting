import type { SelectHTMLAttributes } from 'react';

interface Props extends SelectHTMLAttributes<HTMLSelectElement> {
    label: string;
    name: string;
    options: Record<string, string>;
    // Adds an empty first option, for fields that may be left blank.
    placeholder?: string;
    error?: string;
}

export default function SelectField({ label, name, options, placeholder, error, ...select }: Props) {
    return (
        <label className="flex flex-col gap-1 text-sm">
            <span className="font-medium text-gray-700">{label}</span>
            <select
                name={name}
                aria-invalid={error ? true : undefined}
                className="rounded-md border border-gray-300 bg-white px-3 py-2 focus:border-gray-900 focus:outline-none aria-invalid:border-red-500"
                {...select}
            >
                {placeholder !== undefined && <option value="">{placeholder}</option>}
                {Object.entries(options).map(([value, text]) => (
                    <option key={value} value={value}>
                        {text}
                    </option>
                ))}
            </select>
            {error && <span className="text-red-600">{error}</span>}
        </label>
    );
}
