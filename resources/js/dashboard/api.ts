import { createContext, useContext, useEffect, useState } from 'react';

export const jobStatuses = ['pending', 'running', 'completed', 'failed', 'canceled'] as const;
export type JobStatus = (typeof jobStatuses)[number];

export interface QueueJob {
    id: number;
    queue: string;
    type: string;
    status: JobStatus;
    priority: number;
    attempts: number;
    worker_id: string | null;
    lease_expires_at: string | null;
    last_error: string | null;
    created_at: string;
    updated_at: string;
}

export type QueueSummary = { queue: string } & Record<JobStatus, number>;

interface Pagination {
    total: number;
    current_page: number;
    last_page: number;
    per_page: number;
}

export interface APIEnvelope<T> {
    success: true;
    data: T;
    meta?: Pagination;
}

export interface Account {
    name: string;
    email: string;
}

export interface AccessToken {
    access_token: string;
    expires_at: string;
}

export interface Session {
    token: AccessToken;
    account: Account;
}

export class APIError extends Error {
    constructor(
        public readonly status: number,
        message: string,
    ) {
        super(message);
    }
}

interface APIOptions extends RequestInit {
    token?: string;
}

interface APIResult<T> extends Pick<APIEnvelope<T>, 'data' | 'meta'> {
    text: string;
}

export async function requestAPI<T>(path: string, { token, ...options }: APIOptions = {}): Promise<APIResult<T>> {
    const headers = new Headers(options.headers);
    headers.set('Accept', 'application/json');
    if (options.body) headers.set('Content-Type', 'application/json');
    if (token) headers.set('Authorization', `Bearer ${token}`);

    const response = await fetch(path, { ...options, headers, cache: 'no-store' });
    const text = await response.text();
    if (!response.ok) {
        const fallback =
            response.status >= 500 ? 'The API is temporarily unavailable.' : `Request failed (${response.status}).`;
        if (response.status >= 500 || !response.headers.get('Content-Type')?.includes('application/json')) {
            throw new APIError(response.status, fallback);
        }
        const error = JSON.parse(text) as { message?: string; errors?: Record<string, string[]> };
        const details = Object.values(error.errors ?? {})
            .flat()
            .join(' ');
        throw new APIError(response.status, details || error.message || fallback);
    }

    if (response.status === 204) return { data: undefined as T, text };
    const body = JSON.parse(text) as APIEnvelope<T>;
    return { data: body.data, meta: body.meta, text };
}

export function errorMessage(error: unknown): string {
    return error instanceof APIError ? error.message : 'Could not reach the API. Try again.';
}

interface AuthContext {
    session: Session | null;
    requestSignIn: () => void;
    expire: (token: string) => void;
}

export const DashboardAuth = createContext<AuthContext | null>(null);

export function useDashboardAuth() {
    const auth = useContext(DashboardAuth);
    if (!auth) throw new Error('Dashboard authentication requires the dashboard layout.');
    return auth;
}

interface QueryResult<T> {
    scope: Session;
    path: string;
    revision: number;
    result?: APIResult<T>;
    error?: string;
}

export function useAPIQuery<T>(path: string, poll = false) {
    const { session, expire } = useDashboardAuth();
    const [revision, setRevision] = useState(0);
    const [result, setResult] = useState<QueryResult<T>>();

    useEffect(() => {
        if (!session) return;

        const controller = new AbortController();
        const token = session.token.access_token;
        let inFlight = false;
        async function load(scope: Session) {
            if (inFlight) return;
            inFlight = true;
            try {
                const response = await requestAPI<T>(path, { token, signal: controller.signal });
                if (!controller.signal.aborted) setResult({ scope, path, revision, result: response });
            } catch (error) {
                if (controller.signal.aborted) return;
                if (error instanceof APIError && error.status === 401) expire(token);
                else setResult({ scope, path, revision, error: errorMessage(error) });
            } finally {
                inFlight = false;
            }
        }

        void load(session);
        const refresh = poll
            ? window.setInterval(() => {
                  if (document.visibilityState === 'visible') void load(session);
              }, 15000)
            : undefined;
        return () => {
            controller.abort();
            window.clearInterval(refresh);
        };
    }, [expire, path, poll, revision, session]);

    const current = result?.scope === session && result.path === path ? result : undefined;

    return {
        data: current?.result?.data,
        meta: current?.result?.meta,
        text: current?.result?.text,
        error: current?.error,
        loading: session !== null && current?.revision !== revision,
        reload: () => setRevision((value) => value + 1),
    };
}

export function formatDate(value: string) {
    return new Intl.DateTimeFormat('en', { month: 'short', day: 'numeric', hour: 'numeric', minute: '2-digit' }).format(
        new Date(value),
    );
}
