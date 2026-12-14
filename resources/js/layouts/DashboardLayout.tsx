import { Link, useHttp, usePage } from '@inertiajs/react';
import { useCallback, useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react';

import {
    APIError,
    DashboardAuth,
    requestAPI,
    type AccessToken,
    type Account,
    type APIEnvelope,
    type Session,
} from '../dashboard/api';
import { sections, type DashboardSection } from '../dashboard/navigation';
import { Icon, NewJobLink, Notice } from '../dashboard/ui';

const navigationGroups = [
    { label: 'Monitor', items: sections.slice(0, 5) },
    { label: 'Develop', items: sections.slice(5) },
];

export default function DashboardLayout({ children }: { children: ReactNode }) {
    const { section } = usePage<{ section: DashboardSection }>().props;
    const active = sections.find((item) => item.id === (section === 'job' ? 'jobs' : section));
    const [session, setSession] = useState<Session | null>(null);
    const [authOpen, setAuthOpen] = useState(false);
    const [menuOpen, setMenuOpen] = useState(false);
    const [signingOut, setSigningOut] = useState(false);
    const [logoutError, setLogoutError] = useState('');
    const expire = useCallback((token: string) => {
        setSession((current) => (current?.token.access_token === token ? null : current));
    }, []);

    useEffect(() => {
        if (!session) return;
        const remaining = Date.parse(session.token.expires_at) - Date.now();
        const timer = window.setTimeout(() => expire(session.token.access_token), Math.max(0, remaining));
        return () => window.clearTimeout(timer);
    }, [expire, session]);

    async function signOut() {
        if (!session) return;
        setSigningOut(true);
        setLogoutError('');
        try {
            await requestAPI('/api/auth/logout', { method: 'POST', token: session.token.access_token });
            expire(session.token.access_token);
        } catch (error) {
            if (error instanceof APIError && error.status === 401) expire(session.token.access_token);
            else setLogoutError('Could not sign out. Try again.');
        } finally {
            setSigningOut(false);
        }
    }

    function finishSignIn(next: Session) {
        setSession(next);
        setLogoutError('');
        setAuthOpen(false);
    }

    return (
        <DashboardAuth.Provider value={{ session, requestSignIn: () => setAuthOpen(true), expire }}>
            <div className="fx-app">
                {menuOpen && (
                    <button
                        className="fx-overlay"
                        type="button"
                        aria-label="Close navigation"
                        onClick={() => setMenuOpen(false)}
                    />
                )}
                <aside className={`fx-sidebar${menuOpen ? ' fx-sidebar-open' : ''}`} id="dashboard-navigation">
                    <Link className="fx-brand" href="/dashboard" onClick={() => setMenuOpen(false)}>
                        <span className="fx-brand-mark" aria-hidden="true">
                            <i />
                            <i />
                            <i />
                        </span>
                        <span>
                            Fluxen<small>Queue console</small>
                        </span>
                    </Link>
                    <nav aria-label="Dashboard">
                        {navigationGroups.map((group) => (
                            <div className="fx-nav-group" key={group.label}>
                                <p>{group.label}</p>
                                {group.items.map((item) => (
                                    <Link
                                        key={item.id}
                                        className="fx-nav-link"
                                        href={item.href}
                                        aria-current={active?.id === item.id ? 'page' : undefined}
                                        onClick={() => setMenuOpen(false)}
                                    >
                                        <Icon name={item.icon} />
                                        <span>{item.label}</span>
                                    </Link>
                                ))}
                            </div>
                        ))}
                    </nav>
                    <div className="fx-sidebar-foot">
                        <span className="fx-sidebar-state" aria-hidden="true" />
                        <span>{session ? 'Signed in' : 'Guest view'}</span>
                    </div>
                </aside>
                <div className="fx-shell">
                    <header className="fx-topbar">
                        <div className="fx-breadcrumb">
                            <button
                                className="fx-icon-button fx-menu"
                                type="button"
                                aria-label="Toggle navigation"
                                aria-controls="dashboard-navigation"
                                aria-expanded={menuOpen}
                                onClick={() => setMenuOpen((open) => !open)}
                            >
                                <Icon name="menu" />
                            </button>
                            <span className="fx-breadcrumb-root">Workspace</span>
                            <span className="fx-breadcrumb-divider" aria-hidden="true">
                                /
                            </span>
                            {section === 'job' ? (
                                <>
                                    <Link href="/dashboard/jobs">Jobs</Link>
                                    <span aria-hidden="true">/</span>
                                    <strong>Job Details</strong>
                                </>
                            ) : (
                                <strong>{active?.label}</strong>
                            )}
                        </div>
                        <div className="fx-top-actions">
                            {session ? (
                                <details className="fx-account">
                                    <summary
                                        className="fx-avatar"
                                        title={session.account.name}
                                        aria-label="Account menu"
                                    >
                                        {session.account.name.trim().slice(0, 1).toUpperCase() || '?'}
                                    </summary>
                                    <div className="fx-account-menu">
                                        <strong>{session.account.name}</strong>
                                        <small>{session.account.email}</small>
                                        {logoutError && <Notice message={logoutError} />}
                                        <button
                                            className="fx-button fx-secondary"
                                            type="button"
                                            disabled={signingOut}
                                            onClick={() => void signOut()}
                                        >
                                            {signingOut ? 'Signing out…' : 'Sign out'}
                                        </button>
                                    </div>
                                </details>
                            ) : (
                                <button
                                    className="fx-button fx-secondary fx-header-signin"
                                    type="button"
                                    onClick={() => setAuthOpen(true)}
                                >
                                    Sign in
                                </button>
                            )}
                            <NewJobLink />
                        </div>
                    </header>
                    <main className="fx-main" id="dashboard-content">
                        {children}
                    </main>
                </div>
                {authOpen && <AuthDialog onClose={() => setAuthOpen(false)} onSignIn={finishSignIn} />}
            </div>
        </DashboardAuth.Provider>
    );
}

function AuthDialog({ onClose, onSignIn }: { onClose: () => void; onSignIn: (session: Session) => void }) {
    const dialog = useRef<HTMLDialogElement>(null);
    const [registering, setRegistering] = useState(false);
    const [working, setWorking] = useState(false);
    const [error, setError] = useState('');
    const form = useHttp<{ name: string; email: string; password: string }, APIEnvelope<AccessToken>>({
        name: '',
        email: '',
        password: '',
    });

    useEffect(() => {
        dialog.current?.showModal();
    }, []);

    async function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setWorking(true);
        setError('');
        try {
            if (registering) await form.post('/api/auth/register');
            const { data: token } = await form.post('/api/auth/login');
            const { data: account } = await requestAPI<Account>('/api/auth/me', { token: token.access_token });
            onSignIn({ token, account });
        } catch (error) {
            setError(
                error instanceof APIError
                    ? error.message
                    : registering
                      ? 'Could not finish registration. Check the form or try signing in.'
                      : 'Could not sign in. Check your email and password and try again.',
            );
        } finally {
            setWorking(false);
        }
    }

    function switchMode() {
        setRegistering((value) => !value);
        form.clearErrors();
        form.reset('password');
        setError('');
    }

    return (
        <dialog
            className="fx-dialog"
            ref={dialog}
            onClose={onClose}
            onCancel={(event) => {
                if (working) event.preventDefault();
            }}
            aria-labelledby="auth-title"
        >
            <div className="fx-dialog-top">
                <h2 id="auth-title">{registering ? 'Create an account' : 'Sign in to Fluxen'}</h2>
                <button
                    className="fx-icon-button"
                    type="button"
                    onClick={onClose}
                    disabled={working}
                    aria-label="Close sign in"
                >
                    <Icon name="close" />
                </button>
            </div>
            <form className="fx-form" onSubmit={(event) => void submit(event)}>
                {registering && (
                    <label>
                        Name
                        <input
                            autoComplete="name"
                            value={form.data.name}
                            onChange={(event) => form.setData('name', event.currentTarget.value)}
                            maxLength={100}
                            required
                        />
                        {form.errors.name && <small className="fx-field-error">{form.errors.name}</small>}
                    </label>
                )}
                <label>
                    Email
                    <input
                        type="email"
                        autoComplete="email"
                        value={form.data.email}
                        onChange={(event) => form.setData('email', event.currentTarget.value)}
                        maxLength={254}
                        required
                    />
                    {form.errors.email && <small className="fx-field-error">{form.errors.email}</small>}
                </label>
                <label>
                    Password
                    <input
                        type="password"
                        autoComplete={registering ? 'new-password' : 'current-password'}
                        value={form.data.password}
                        onChange={(event) => form.setData('password', event.currentTarget.value)}
                        minLength={registering ? 12 : undefined}
                        required
                    />
                    {form.errors.password && <small className="fx-field-error">{form.errors.password}</small>}
                </label>
                {error && !form.hasErrors && <Notice message={error} />}
                <button className="fx-button fx-primary" type="submit" disabled={working}>
                    {working ? 'Please wait…' : registering ? 'Create account' : 'Sign in'}
                </button>
                <button className="fx-text-button" type="button" disabled={working} onClick={switchMode}>
                    {registering ? 'Use an existing account' : 'Create an account'}
                </button>
            </form>
        </dialog>
    );
}
