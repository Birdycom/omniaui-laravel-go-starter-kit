import type { Method } from '@inertiajs/core';

export type RouteDefinition = { url: string; method: Method };
export type RouteForm = { action: string; method: Method };
export type Route = (() => RouteDefinition) & {
    url: () => string;
    form: () => RouteForm;
};

/** A route of the Rust app: call it for a Link href, `.url()` for the path, `.form()` for an Inertia <Form>. */
export function route(url: string, method: Method = 'get'): Route {
    return Object.assign(() => ({ url, method }), {
        url: () => url,
        form: () => ({ action: url, method }),
    });
}
