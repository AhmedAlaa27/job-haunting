import { Form } from '@inertiajs/react';

import SelectField from '@/components/SelectField';
import { sourceLabels, statusLabels, workModeLabels } from '@/types';

// Mirrors applications.Filters in Go.
export interface Filters {
    status: string;
    source: string;
    work_mode: string;
    archived: boolean;
    sort: string;
}

// The applications list's filters. Changing any of them reloads the list right away.
export default function FilterBar({ filters }: { filters: Filters }) {
    return (
        <Form
            action="/applications"
            method="get"
            options={{ preserveScroll: true }}
            onChange={(e) => e.currentTarget.requestSubmit()}
            className="flex flex-wrap items-end gap-4 rounded-lg border border-gray-200 bg-white p-4"
        >
            <SelectField
                label="Status"
                name="status"
                options={statusLabels}
                placeholder="Any"
                defaultValue={filters.status}
            />
            <SelectField
                label="Source"
                name="source"
                options={sourceLabels}
                placeholder="Any"
                defaultValue={filters.source}
            />
            <SelectField
                label="Work mode"
                name="work_mode"
                options={workModeLabels}
                placeholder="Any"
                defaultValue={filters.work_mode}
            />
            <SelectField
                label="Sort by"
                name="sort"
                options={{ updated: 'Last update', applied: 'Applied date' }}
                defaultValue={filters.sort || 'updated'}
            />
            <label className="flex items-center gap-2 py-2 text-sm text-gray-700">
                <input type="checkbox" name="archived" value="1" defaultChecked={filters.archived} />
                Archived only
            </label>
        </Form>
    );
}
