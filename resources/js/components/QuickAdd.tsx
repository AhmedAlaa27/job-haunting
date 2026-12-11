import { Form } from '@inertiajs/react';

import { sourceLabels } from '@/types';

// QuickAdd creates a saved application from the board, then stays on the board.
export default function QuickAdd() {
    const input = 'w-full rounded-md border border-gray-300 bg-white px-2 py-1 text-sm aria-invalid:border-red-500';

    return (
        <Form
            action="/applications"
            method="post"
            options={{ preserveScroll: true }}
            resetOnSuccess
            className="flex flex-col gap-2 rounded-lg border-2 border-dashed border-gray-500 bg-drop p-3"
        >
            {({ errors, processing }) => (
                <>
                    <h3 className="flex items-center gap-2.5 font-black">
                        <span
                            aria-hidden="true"
                            className="flex size-8 -rotate-6 items-center justify-center rounded-md bg-gray-900 text-xl text-white"
                        >
                            +
                        </span>
                        Add a job
                    </h3>
                    <input type="hidden" name="status" value="saved" />
                    <input type="hidden" name="back" value="1" />
                    <input
                        name="title"
                        placeholder="Role title"
                        aria-label="Role title"
                        required
                        className={input}
                        aria-invalid={errors.title ? true : undefined}
                    />
                    <input
                        name="company"
                        placeholder="Company"
                        aria-label="Company"
                        required
                        className={input}
                        aria-invalid={errors.company ? true : undefined}
                    />
                    <select name="source" aria-label="Source" required defaultValue="" className={input}>
                        <option value="" disabled>
                            Source…
                        </option>
                        {Object.entries(sourceLabels).map(([value, label]) => (
                            <option key={value} value={value}>
                                {label}
                            </option>
                        ))}
                    </select>
                    {(errors.title || errors.company || errors.source) && (
                        <p className="text-xs text-red-600">{errors.title ?? errors.company ?? errors.source}</p>
                    )}
                    <button
                        type="submit"
                        disabled={processing}
                        className="rounded-md bg-gray-900 px-2 py-2 text-sm font-semibold text-white shadow-[0_3px_0_rgb(0_0_0/0.25)] hover:bg-gray-700 disabled:opacity-50"
                    >
                        Add
                    </button>
                </>
            )}
        </Form>
    );
}
