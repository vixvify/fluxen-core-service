import { Link, usePage } from '@inertiajs/react';
import { useState } from 'react';

import {
    APIError,
    errorMessage,
    formatDate,
    requestAPI,
    useAPIQuery,
    useDashboardAuth,
    type JobPage,
    type QueueJob,
} from './api';
import { Busy, Empty, Icon, JobTable, NewJobLink, Notice, SignInButton, Status, type IconName } from './ui';

export function Heading({ title, description }: { title: string; description: string }) {
    return (
        <div className="fx-page-heading">
            <h1>{title}</h1>
            <p>{description}</p>
        </div>
    );
}

export function Overview() {
    const { session } = useDashboardAuth();
    const recent = useAPIQuery<JobPage>('/api/jobs', true);
    const pending = useAPIQuery<JobPage>('/api/jobs?status=pending', true);
    const canceled = useAPIQuery<JobPage>('/api/jobs?status=canceled', true);
    const pendingCount = pending.data?.total;
    const canceledCount = canceled.data?.total;
    const distribution = (pendingCount ?? 0) + (canceledCount ?? 0);
    const fraction = distribution > 0 ? ((pendingCount ?? 0) * 100) / distribution : 0;
    const metrics = [
        { title: 'Total jobs', value: recent.data?.total, icon: 'jobs', href: '/dashboard/jobs', tone: 'violet' },
        {
            title: 'Pending',
            value: pendingCount,
            icon: 'queues',
            href: '/dashboard/jobs?status=pending',
            tone: 'amber',
        },
        {
            title: 'Canceled',
            value: canceledCount,
            icon: 'close',
            href: '/dashboard/jobs?status=canceled',
            tone: 'slate',
        },
    ] as const;

    return (
        <>
            <Heading title="Overview" description="Track your jobs from submission to cancellation." />
            <section className="fx-hero" aria-labelledby="overview-hero">
                <div className="fx-hero-content">
                    <h2 id="overview-hero">{session ? 'Submit your next job' : 'Connect your workspace'}</h2>
                    <p>
                        {session
                            ? 'Send a JSON payload and inspect the API response in the Playground.'
                            : 'Sign in to view your queue activity and send a job from the Playground.'}
                    </p>
                    {session ? (
                        <Link className="fx-button fx-hero-button" href="/dashboard/playground">
                            Open Playground
                            <Icon name="arrow" />
                        </Link>
                    ) : (
                        <SignInButton className="fx-button fx-hero-button" />
                    )}
                </div>
                <div className="fx-hero-art" aria-hidden="true">
                    <div className="fx-orbit fx-orbit-one" />
                    <div className="fx-orbit fx-orbit-two" />
                    <div className="fx-orbit fx-orbit-three" />
                    <div className="fx-tile fx-tile-back" />
                    <div className="fx-tile fx-tile-middle" />
                    <div className="fx-tile fx-tile-front">
                        <Icon name="queues" />
                    </div>
                    <i className="fx-spark fx-spark-one" />
                    <i className="fx-spark fx-spark-two" />
                    <i className="fx-spark fx-spark-three" />
                </div>
            </section>
            <div className="fx-metrics">
                {metrics.map((metric) => (
                    <Link key={metric.title} href={metric.href} className="fx-card fx-metric">
                        <span className={`fx-metric-icon fx-${metric.tone}`}>
                            <Icon name={metric.icon} />
                        </span>
                        <span>
                            {metric.title}
                            <strong>{metric.value?.toLocaleString('en') ?? '—'}</strong>
                        </span>
                        <Icon name="arrow" />
                    </Link>
                ))}
            </div>
            {(pending.error || canceled.error) && <Notice message={pending.error ?? canceled.error ?? ''} />}
            <div className="fx-overview-grid">
                <section className="fx-card">
                    <div className="fx-card-head">
                        <h2>Recent jobs</h2>
                        <Link href="/dashboard/jobs" className="fx-inline-link">
                            View all
                            <Icon name="arrow" />
                        </Link>
                    </div>
                    {!session ? (
                        <Empty title="Sign in to view recent jobs" />
                    ) : recent.error ? (
                        <Notice message={recent.error} />
                    ) : recent.data?.data.length ? (
                        <JobTable jobs={recent.data.data.slice(0, 5)} />
                    ) : recent.loading ? (
                        <Busy label="Loading recent jobs…" />
                    ) : (
                        <Empty title="No jobs yet" />
                    )}
                </section>
                <section className="fx-card fx-breakdown">
                    <div className="fx-card-head">
                        <h2>Status breakdown</h2>
                    </div>
                    <div className="fx-breakdown-body">
                        <div
                            className="fx-donut"
                            style={{
                                background:
                                    distribution > 0
                                        ? `conic-gradient(var(--fx-accent) ${fraction}%, #e1e5ef 0)`
                                        : undefined,
                            }}
                            aria-hidden="true"
                        >
                            <div>
                                <strong>{recent.data?.total.toLocaleString('en') ?? '—'}</strong>
                                <span>Total jobs</span>
                            </div>
                        </div>
                        <dl className="fx-legend">
                            <div>
                                <dt>
                                    <i />
                                    Pending
                                </dt>
                                <dd>{pendingCount?.toLocaleString('en') ?? '—'}</dd>
                            </div>
                            <div>
                                <dt>
                                    <i />
                                    Canceled
                                </dt>
                                <dd>{canceledCount?.toLocaleString('en') ?? '—'}</dd>
                            </div>
                        </dl>
                    </div>
                </section>
            </div>
        </>
    );
}

function jobListURL(path: string, status: string, page = 1) {
    const params = new URLSearchParams();
    if (status) params.set('status', status);
    if (page > 1) params.set('page', String(page));
    return params.size ? `${path}?${params}` : path;
}

export function Jobs() {
    const { session } = useDashboardAuth();
    const { url } = usePage();
    const params = new URL(url, 'http://localhost').searchParams;
    const selection = params.get('status');
    const status = selection === 'pending' || selection === 'canceled' ? selection : '';
    const page = Number(params.get('page')) || 1;
    const { data, error, loading, reload } = useAPIQuery<JobPage>(jobListURL('/api/jobs', status, page), true);
    const filters = [
        { label: 'All jobs', value: '' },
        { label: 'Pending', value: 'pending' },
        { label: 'Canceled', value: 'canceled' },
    ];

    return (
        <>
            <Heading title="Jobs" description="Browse the jobs submitted by your account." />
            <section className="fx-card">
                <div className="fx-card-head fx-toolbar">
                    <div className="fx-filters" aria-label="Filter by job status">
                        {filters.map((filter) => (
                            <Link
                                key={filter.value}
                                href={jobListURL('/dashboard/jobs', filter.value)}
                                aria-current={status === filter.value ? 'page' : undefined}
                            >
                                {filter.label}
                            </Link>
                        ))}
                    </div>
                    {session && (
                        <button
                            className="fx-icon-button"
                            type="button"
                            onClick={reload}
                            disabled={loading}
                            aria-label="Refresh jobs"
                        >
                            <Icon name="refresh" />
                        </button>
                    )}
                </div>
                {!session ? (
                    <Empty title="Sign in to view your jobs">
                        <SignInButton />
                    </Empty>
                ) : error ? (
                    <Notice message={error} />
                ) : data?.data.length ? (
                    <JobTable jobs={data.data} />
                ) : loading ? (
                    <Busy label="Loading jobs…" />
                ) : (
                    <Empty title={status ? `No ${status} jobs` : 'No jobs yet'}>{!status && <NewJobLink />}</Empty>
                )}
                {data && (data.total > 0 || data.current_page > 1) && (
                    <div className="fx-pagination">
                        <span>
                            {data.total.toLocaleString('en')} {data.total === 1 ? 'job' : 'jobs'}
                        </span>
                        <div>
                            {data.current_page > 1 && (
                                <Link
                                    className="fx-button fx-secondary"
                                    href={jobListURL('/dashboard/jobs', status, data.current_page - 1)}
                                >
                                    Previous
                                </Link>
                            )}
                            <span>
                                Page {data.current_page} of {data.last_page}
                            </span>
                            {data.current_page < data.last_page && (
                                <Link
                                    className="fx-button fx-secondary"
                                    href={jobListURL('/dashboard/jobs', status, data.current_page + 1)}
                                >
                                    Next
                                </Link>
                            )}
                        </div>
                    </div>
                )}
            </section>
        </>
    );
}

export function JobDetails({ jobId }: { jobId: string }) {
    const { session, expire } = useDashboardAuth();
    const endpoint = `/api/jobs/${jobId}`;
    const job = useAPIQuery<QueueJob>(endpoint);
    const [confirming, setConfirming] = useState(false);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');

    async function cancel() {
        if (!session) return;
        const token = session.token.access_token;
        setBusy(true);
        setError('');
        try {
            await requestAPI(endpoint, { method: 'DELETE', token });
            setConfirming(false);
            job.reload();
        } catch (error) {
            if (error instanceof APIError && error.status === 401) expire(token);
            else setError(errorMessage(error));
        } finally {
            setBusy(false);
        }
    }

    return (
        <>
            <div className="fx-detail-heading">
                <Heading title="Job Details" description={`Job #${jobId}`} />
                <Link className="fx-button fx-secondary" href="/dashboard/jobs">
                    Back to jobs
                </Link>
            </div>
            {!session ? (
                <section className="fx-card">
                    <Empty title="Sign in to view this job">
                        <SignInButton />
                    </Empty>
                </section>
            ) : job.error ? (
                <Notice message={job.error} />
            ) : job.data ? (
                <div className="fx-detail-grid">
                    <section className="fx-card">
                        <div className="fx-card-head">
                            <h2>Job information</h2>
                            <Status status={job.data.status} />
                        </div>
                        <dl className="fx-detail-fields">
                            <div>
                                <dt>Type</dt>
                                <dd>{job.data.type}</dd>
                            </div>
                            <div>
                                <dt>Created</dt>
                                <dd>
                                    <time dateTime={job.data.created_at}>{formatDate(job.data.created_at)}</time>
                                </dd>
                            </div>
                            <div>
                                <dt>Updated</dt>
                                <dd>
                                    <time dateTime={job.data.updated_at}>{formatDate(job.data.updated_at)}</time>
                                </dd>
                            </div>
                        </dl>
                        {job.data.status === 'pending' && (
                            <div className="fx-detail-action">
                                {error && <Notice message={error} />}
                                {confirming ? (
                                    <>
                                        <p>Cancel this pending job?</p>
                                        <button
                                            className="fx-button fx-danger"
                                            type="button"
                                            disabled={busy || job.loading}
                                            onClick={() => void cancel()}
                                        >
                                            {busy ? 'Canceling…' : 'Confirm cancellation'}
                                        </button>
                                        <button
                                            className="fx-button fx-secondary"
                                            type="button"
                                            disabled={busy}
                                            onClick={() => setConfirming(false)}
                                        >
                                            Keep job
                                        </button>
                                    </>
                                ) : (
                                    <button
                                        className="fx-button fx-secondary"
                                        type="button"
                                        disabled={job.loading}
                                        onClick={() => setConfirming(true)}
                                    >
                                        Cancel job
                                    </button>
                                )}
                            </div>
                        )}
                    </section>
                    <section className="fx-card">
                        <div className="fx-card-head">
                            <h2>Job record</h2>
                            <code>JSON</code>
                        </div>
                        <pre className="fx-code fx-raw-record">{job.text}</pre>
                    </section>
                </div>
            ) : (
                <section className="fx-card">
                    <Busy label="Loading job…" />
                </section>
            )}
        </>
    );
}

export function Queues() {
    const { session } = useDashboardAuth();
    const pending = useAPIQuery<JobPage>('/api/jobs?status=pending', true);
    const canceled = useAPIQuery<JobPage>('/api/jobs?status=canceled', true);

    return (
        <>
            <Heading title="Queues" description="Inspect jobs stored in the shared queue for your account." />
            <section className="fx-card">
                <div className="fx-card-head">
                    <h2>Queue storage</h2>
                    <Link className="fx-inline-link" href="/dashboard/jobs">
                        View jobs
                        <Icon name="arrow" />
                    </Link>
                </div>
                {!session ? (
                    <Empty icon="queues" title="Sign in to view queue counts">
                        <SignInButton />
                    </Empty>
                ) : (
                    <>
                        {(pending.error || canceled.error) && (
                            <Notice message={pending.error ?? canceled.error ?? ''} />
                        )}
                        <div className="fx-table-wrap">
                            <table className="fx-table">
                                <thead>
                                    <tr>
                                        <th>Queue</th>
                                        <th>Storage</th>
                                        <th>Pending</th>
                                        <th>Canceled</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    <tr>
                                        <td>
                                            <strong>Shared queue</strong>
                                        </td>
                                        <td>PostgreSQL</td>
                                        <td>{pending.data?.total.toLocaleString('en') ?? '—'}</td>
                                        <td>{canceled.data?.total.toLocaleString('en') ?? '—'}</td>
                                    </tr>
                                </tbody>
                            </table>
                        </div>
                    </>
                )}
            </section>
        </>
    );
}

const unavailablePages = {
    workers: {
        title: 'Workers',
        description: 'Monitor the processes that execute queued jobs.',
        icon: 'workers',
        state: 'Worker processing is unavailable',
        detail: 'Submitted jobs remain pending until a worker integration is enabled.',
    },
    scheduled: {
        title: 'Scheduled Jobs',
        description: 'Track jobs that should start at a future time.',
        icon: 'scheduled',
        state: 'Scheduling is unavailable',
        detail: 'Use the Playground to submit a job for immediate storage.',
    },
    projects: {
        title: 'Projects',
        description: 'Organize jobs and credentials by project.',
        icon: 'projects',
        state: 'Project management is unavailable',
        detail: 'Jobs are currently scoped to the account that submits them.',
    },
    keys: {
        title: 'API Keys',
        description: 'Manage credentials for systems that call the Queue API.',
        icon: 'keys',
        state: 'API key management is unavailable',
        detail: 'The current API accepts bearer tokens issued at sign-in.',
    },
} satisfies Record<string, { title: string; description: string; icon: IconName; state: string; detail: string }>;

export function ManagementPage({ section }: { section: keyof typeof unavailablePages }) {
    const page = unavailablePages[section];
    return (
        <>
            <Heading title={page.title} description={page.description} />
            <section className="fx-card fx-management">
                <Empty icon={page.icon} title={page.state}>
                    <p>{page.detail}</p>
                    {(section === 'scheduled' || section === 'keys') && (
                        <Link className="fx-button fx-secondary" href="/dashboard/playground">
                            Open Playground
                            <Icon name="arrow" />
                        </Link>
                    )}
                </Empty>
            </section>
        </>
    );
}
