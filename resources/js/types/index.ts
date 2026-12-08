// Mirrors models.User's JSON (password and remember token are json:"-" in Go).
export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    created_at: string;
    updated_at: string;
}

// Types the props that bootstrap/app.go's share function adds to every page, and inertia.Flash values.
declare module '@inertiajs/core' {
    export interface InertiaConfig {
        sharedPageProps: {
            name: string;
            status: string | null;
            user: User | null;
        };
        flashDataType: {
            status?: string;
        };
    }
}
