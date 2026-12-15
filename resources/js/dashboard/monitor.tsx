import { Link, usePage } from '@inertiajs/react';
import { useState } from 'react';

import {
    APIError,
    errorMessage,
    formatDate,
    jobStatuses,
    requestAPI,
    useAPIQuery,
    useDashboardAuth,
    type QueueJob,
    type QueueSummary,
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
    const recent = useAPIQuery<QueueJob[]>('/api/jobs', true);
    const pending = useAPIQuery<QueueJob[]>('/api/jobs?status=pending', true);
    const running = useAPIQuery<QueueJob[]>('/api/jobs?status=running', true);
    const pendingCount = pending.meta?.total;
    const runningCount = running.meta?.total;
    const distribution =
        pendingCount !== undefined && runningCount !== undefined ? pendingCount + runningCount : undefined;
    const fraction = distribution ? ((pendingCount ?? 0) * 100) / distribution : 0;
    const metrics = [
        { title: 'Total jobs', value: recent.meta?.total, icon: 'jobs', href: '/dashboard/jobs', tone: 'violet' },
        {
            title: 'Pending',
            value: pendingCount,
            icon: 'queues',
            href: '/dashboard/jobs?status=pending',
            tone: 'amber',
        },
        {
            title: 'Running',
            value: runningCount,
            icon: 'workers',
            href: '/dashboard/jobs?status=running',
            tone: 'violet',
        },
    ] as const;

    return (
        <>
            <Heading title="Overview" description="Track your jobs from submission to processing and final outcome." />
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
            {(pending.error || running.error) && <Notice message={pending.error ?? running.error ?? ''} />}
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
                    ) : recent.data?.length ? (
                        <JobTable jobs={recent.data.slice(0, 5)} />
                    ) : recent.loading ? (
                        <Busy label="Loading recent jobs…" />
                    ) : (
                        <Empty title="No jobs yet" />
                    )}
                </section>
                <section className="fx-card fx-breakdown">
                    <div className="fx-card-head">
                        <h2>Queue activity</h2>
                    </div>
                    <div className="fx-breakdown-body">
                        <div
                            className="fx-donut"
                            style={{
                                background: distribution
                                    ? `conic-gradient(var(--fx-accent) ${fraction}%, #e1e5ef 0)`
                                    : undefined,
                            }}
                            aria-hidden="true"
                        >
                            <div>
                                <strong>{distribution?.toLocaleString('en') ?? '—'}</strong>
                                <span>Pending and running</span>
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
                                    Running
                                </dt>
                                <dd>{runningCount?.toLocaleString('en') ?? '—'}</dd>
                            </div>
                        </dl>
                    </div>
                </section>
            </div>
        </>
    );
}

function jobListURL(path: string, status: string, queue: string, page = 1) {
    const params = new URLSearchParams();
    if (status) params.set('status', status);
    if (queue) params.set('queue', queue);
    if (page > 1) params.set('page', String(page));
    return params.size ? `${path}?${params}` : path;
}

export function Jobs() {
    const { session } = useDashboardAuth();
    const { url } = usePage();
    const params = new URL(url, 'http://localhost').searchParams;
    const selection = params.get('status');
    const status = jobStatuses.find((value) => value === selection) ?? '';
    const queue = params.get('queue') ?? '';
    const page = Number(params.get('page')) || 1;
    const { data, meta, error, loading, reload } = useAPIQuery<QueueJob[]>(
        jobListURL('/api/jobs', status, queue, page),
        true,
    );
    const filters = [
        { label: 'All jobs', value: '' },
        ...jobStatuses.map((value) => ({ value, label: value[0].toUpperCase() + value.slice(1) })),
    ];

    return (
        <>
            <Heading
                title="Jobs"
                description={queue ? `Jobs in the ${queue} queue.` : 'Browse the jobs submitted by your account.'}
            />
            <section className="fx-card">
                <div className="fx-card-head fx-toolbar">
                    <div className="fx-filters" aria-label="Filter by job status">
                        {filters.map((filter) => (
                            <Link
                                key={filter.value}
                                href={jobListURL('/dashboard/jobs', filter.value, queue)}
                                aria-current={status === filter.value ? 'page' : undefined}
                            >
                                {filter.label}
                            </Link>
                        ))}
                        {queue && <Link href={jobListURL('/dashboard/jobs', status, '')}>Clear queue filter</Link>}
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
                ) : data?.length ? (
                    <JobTable jobs={data} />
                ) : loading ? (
                    <Busy label="Loading jobs…" />
                ) : (
                    <Empty title={status ? `No ${status} jobs` : 'No jobs yet'}>{!status && <NewJobLink />}</Empty>
                )}
                {meta && (meta.total > 0 || meta.current_page > 1) && (
                    <div className="fx-pagination">
                        <span>
                            {meta.total.toLocaleString('en')} {meta.total === 1 ? 'job' : 'jobs'}
                        </span>
                        <div>
                            {meta.current_page > 1 && (
                                <Link
                                    className="fx-button fx-secondary"
                                    href={jobListURL('/dashboard/jobs', status, queue, meta.current_page - 1)}
                                >
                                    Previous
                                </Link>
                            )}
                            <span>
                                Page {meta.current_page} of {meta.last_page}
                            </span>
                            {meta.current_page < meta.last_page && (
                                <Link
                                    className="fx-button fx-secondary"
                                    href={jobListURL('/dashboard/jobs', status, queue, meta.current_page + 1)}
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
    const job = useAPIQuery<QueueJob>(endpoint, true);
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
                                <dt>Queue</dt>
                                <dd>{job.data.queue}</dd>
                            </div>
                            <div>
                                <dt>Priority</dt>
                                <dd>{job.data.priority}</dd>
                            </div>
                            <div>
                                <dt>Attempts</dt>
                                <dd>{job.data.attempts}</dd>
                            </div>
                            {job.data.worker_id && (
                                <div>
                                    <dt>Worker</dt>
                                    <dd>{job.data.worker_id}</dd>
                                </div>
                            )}
                            {job.data.last_error && (
                                <div>
                                    <dt>Last error</dt>
                                    <dd>{job.data.last_error}</dd>
                                </div>
                            )}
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
    const { url } = usePage();
    const page = Number(new URL(url, 'http://localhost').searchParams.get('page')) || 1;
    const queues = useAPIQuery<QueueSummary[]>(`/api/queues?page=${page}`, true);
    const meta = queues.meta;

    return (
        <>
            <Heading title="Queues" description="Browse named queues and their job counts." />
            <section className="fx-card">
                <div className="fx-card-head">
                    <h2>Job counts</h2>
                    <Link className="fx-inline-link" href="/dashboard/jobs">
                        View jobs
                        <Icon name="arrow" />
                    </Link>
                </div>
                {!session ? (
                    <Empty icon="queues" title="Sign in to view queue counts">
                        <SignInButton />
                    </Empty>
                ) : queues.error ? (
                    <Notice message={queues.error} />
                ) : queues.data?.length ? (
                    <div className="fx-table-wrap">
                        <table className="fx-table">
                            <thead>
                                <tr>
                                    <th>Queue</th>
                                    <th>Pending</th>
                                    <th>Running</th>
                                    <th>Completed</th>
                                    <th>Failed</th>
                                    <th>Canceled</th>
                                </tr>
                            </thead>
                            <tbody>
                                {queues.data.map((queue) => (
                                    <tr key={queue.queue}>
                                        <td>
                                            <Link
                                                className="fx-inline-link"
                                                href={jobListURL('/dashboard/jobs', '', queue.queue)}
                                            >
                                                {queue.queue}
                                            </Link>
                                        </td>
                                        {jobStatuses.map((status) => (
                                            <td key={status}>{queue[status].toLocaleString('en')}</td>
                                        ))}
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                ) : queues.loading ? (
                    <Busy label="Loading queues…" />
                ) : (
                    <Empty icon="queues" title="No queues yet">
                        <NewJobLink />
                    </Empty>
                )}
                {meta && (meta.last_page > 1 || meta.current_page > 1) && (
                    <div className="fx-pagination">
                        <span>{meta.total.toLocaleString('en')} queues</span>
                        <div>
                            {meta.current_page > 1 && (
                                <Link
                                    className="fx-button fx-secondary"
                                    href={`/dashboard/queues?page=${meta.current_page - 1}`}
                                >
                                    Previous
                                </Link>
                            )}
                            <span>
                                Page {meta.current_page} of {meta.last_page}
                            </span>
                            {meta.current_page < meta.last_page && (
                                <Link
                                    className="fx-button fx-secondary"
                                    href={`/dashboard/queues?page=${meta.current_page + 1}`}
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

export function Workers() {
    const { session } = useDashboardAuth();
    const jobs = useAPIQuery<QueueJob[]>('/api/jobs?status=running', true);

    return (
        <>
            <Heading title="Workers" description="View recent job assignments and when their leases expire." />
            <section className="fx-card">
                <div className="fx-card-head">
                    <h2>Recent assignments</h2>
                    <Link className="fx-inline-link" href="/dashboard/jobs?status=running">
                        View running jobs
                        <Icon name="arrow" />
                    </Link>
                </div>
                {!session ? (
                    <Empty icon="workers" title="Sign in to view assignments">
                        <SignInButton />
                    </Empty>
                ) : jobs.error ? (
                    <Notice message={jobs.error} />
                ) : jobs.data?.length ? (
                    <div className="fx-table-wrap">
                        <table className="fx-table">
                            <thead>
                                <tr>
                                    <th>Worker</th>
                                    <th>Job</th>
                                    <th>Queue</th>
                                    <th>Lease expires</th>
                                </tr>
                            </thead>
                            <tbody>
                                {jobs.data.map((job) => (
                                    <tr key={job.id}>
                                        <td>
                                            <strong>{job.worker_id}</strong>
                                        </td>
                                        <td>
                                            <Link className="fx-inline-link" href={`/dashboard/jobs/${job.id}`}>
                                                #{job.id}
                                            </Link>
                                        </td>
                                        <td>{job.queue}</td>
                                        <td>
                                            {job.lease_expires_at && (
                                                <time dateTime={job.lease_expires_at}>
                                                    {formatDate(job.lease_expires_at)}
                                                </time>
                                            )}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                ) : jobs.loading ? (
                    <Busy label="Loading assignments…" />
                ) : (
                    <Empty icon="workers" title="No jobs assigned" />
                )}
            </section>
        </>
    );
}

const unavailablePages = {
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
