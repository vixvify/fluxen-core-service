import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { formatDate, useDashboardAuth, type JobStatus, type QueueJob } from './api';

export type IconName =
    | 'overview'
    | 'jobs'
    | 'queues'
    | 'workers'
    | 'scheduled'
    | 'projects'
    | 'keys'
    | 'playground'
    | 'plus'
    | 'arrow'
    | 'menu'
    | 'close'
    | 'refresh';

export function Icon({ name }: { name: IconName }) {
    return <span className={`fx-icon fx-icon-${name}`} aria-hidden="true" />;
}

export function Status({ status }: { status: JobStatus }) {
    return <span className={`fx-status fx-status-${status}`}>{status}</span>;
}

export function Empty({ icon = 'jobs', title, children }: { icon?: IconName; title: string; children?: ReactNode }) {
    return (
        <div className="fx-empty">
            <span className="fx-empty-icon">
                <Icon name={icon} />
            </span>
            <strong>{title}</strong>
            {children}
        </div>
    );
}

export function SignInButton({ className = 'fx-button fx-primary' }: { className?: string }) {
    const { requestSignIn } = useDashboardAuth();
    return (
        <button className={className} type="button" onClick={requestSignIn}>
            Sign in
        </button>
    );
}

export function Notice({ message }: { message: string }) {
    return (
        <p className="fx-notice" role="alert">
            {message}
        </p>
    );
}

export function Busy({ label }: { label: string }) {
    return (
        <p className="fx-busy" role="status">
            <span aria-hidden="true" />
            {label}
        </p>
    );
}

export function JobTable({ jobs }: { jobs: QueueJob[] }) {
    return (
        <div className="fx-table-wrap">
            <table className="fx-table">
                <thead>
                    <tr>
                        <th>Job type</th>
                        <th>Status</th>
                        <th>Created</th>
                        <th>
                            <span className="sr-only">Details</span>
                        </th>
                    </tr>
                </thead>
                <tbody>
                    {jobs.map((job) => (
                        <tr key={job.id}>
                            <td>
                                <Link className="fx-job-link" href={`/dashboard/jobs/${job.id}`}>
                                    <span className="fx-job-icon">
                                        <Icon name="jobs" />
                                    </span>
                                    <span>
                                        <strong>{job.type}</strong>
                                        <small>Job #{job.id}</small>
                                    </span>
                                </Link>
                            </td>
                            <td>
                                <Status status={job.status} />
                            </td>
                            <td>
                                <time dateTime={job.created_at}>{formatDate(job.created_at)}</time>
                            </td>
                            <td>
                                <Link
                                    className="fx-icon-button fx-row-link"
                                    href={`/dashboard/jobs/${job.id}`}
                                    aria-label={`View job ${job.id}`}
                                >
                                    <Icon name="arrow" />
                                </Link>
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}

export function NewJobLink({ children = 'New job' }: { children?: ReactNode }) {
    return (
        <Link className="fx-button fx-primary" href="/dashboard/playground">
            <Icon name="plus" />
            {children}
        </Link>
    );
}
