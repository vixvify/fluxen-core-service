import { Link } from '@inertiajs/react';
import { useState } from 'react';

import { APIError, errorMessage, requestAPI, useDashboardAuth, type QueueJob } from './api';
import { Heading } from './monitor';
import { Empty, Icon, Notice, SignInButton } from './ui';

const examples = {
    'email.send': '{\n  "recipient_id": 42,\n  "template": "welcome"\n}',
    'report.generate': '{\n  "report": "monthly-activity",\n  "format": "csv"\n}',
    'webhook.deliver': '{\n  "event": "job.created",\n  "subscription_id": 7\n}',
};

const queueNamePattern = /^[A-Za-z0-9][A-Za-z0-9_.:-]{0,99}$/;

export default function Playground() {
    const { session, expire } = useDashboardAuth();
    const [type, setType] = useState('email.send');
    const [queue, setQueue] = useState('default');
    const [priority, setPriority] = useState('0');
    const [payload, setPayload] = useState(examples['email.send']);
    const [busy, setBusy] = useState(false);
    const [error, setError] = useState('');
    const [result, setResult] = useState<{ job: QueueJob; text: string } | null>(null);

    function loadExample(value: keyof typeof examples) {
        setType(value);
        setPayload(examples[value]);
        setError('');
    }

    async function createJob() {
        if (!session) return;
        setError('');
        setResult(null);

        const jobType = type.trim();
        if (!queueNamePattern.test(jobType)) {
            setError(
                'Enter a job type with up to 100 letters, digits, or ._:- characters, starting with a letter or digit.',
            );
            return;
        }
        const queueName = queue.trim() || 'default';
        if (!queueNamePattern.test(queueName)) {
            setError(
                'Enter a queue name with up to 100 letters, digits, or ._:- characters, starting with a letter or digit.',
            );
            return;
        }
        const priorityValue = Number(priority);
        if (!Number.isInteger(priorityValue) || priorityValue < 0 || priorityValue > 100) {
            setError('Enter a priority from 0 to 100.');
            return;
        }
        try {
            const value: unknown = JSON.parse(payload);
            if (value === null || typeof value !== 'object' || Array.isArray(value)) {
                setError('The payload must be a JSON object.');
                return;
            }
        } catch {
            setError('The payload contains invalid JSON.');
            return;
        }

        // Submit the original JSON so numeric values retain their precision.
        const fields = JSON.stringify({ type: jobType, queue: queueName, priority: priorityValue });
        const body = `${fields.slice(0, -1)},"payload":${payload.trim()}}`;
        const token = session.token.access_token;
        setBusy(true);
        try {
            const response = await requestAPI<QueueJob>('/api/jobs', { method: 'POST', body, token });
            setResult({ job: response.data, text: response.text });
        } catch (error) {
            if (error instanceof APIError && error.status === 401) expire(token);
            else setError(errorMessage(error));
        } finally {
            setBusy(false);
        }
    }

    return (
        <>
            <Heading title="Playground" description="Submit a test job and inspect the response from the Queue API." />
            <div className="fx-play-grid">
                <section className="fx-card">
                    <div className="fx-card-head">
                        <h2>Request</h2>
                        <label className="fx-example">
                            <span className="sr-only">Load an example</span>
                            <select
                                value=""
                                onChange={(e) => loadExample(e.currentTarget.value as keyof typeof examples)}
                                disabled={busy}
                            >
                                <option value="" disabled>
                                    Load example
                                </option>
                                {Object.keys(examples).map((example) => (
                                    <option key={example}>{example}</option>
                                ))}
                            </select>
                        </label>
                    </div>
                    <div className="fx-editor fx-form">
                        <div className="fx-endpoint">
                            <strong>POST</strong>
                            <code>/api/jobs</code>
                        </div>
                        <label>
                            Job type
                            <input
                                value={type}
                                maxLength={100}
                                onChange={(e) => setType(e.currentTarget.value)}
                                disabled={busy || !session}
                            />
                        </label>
                        <label>
                            Queue
                            <input
                                value={queue}
                                maxLength={100}
                                placeholder="default"
                                onChange={(e) => setQueue(e.currentTarget.value)}
                                disabled={busy || !session}
                            />
                        </label>
                        <label>
                            Priority
                            <input
                                type="number"
                                min={0}
                                max={100}
                                value={priority}
                                onChange={(e) => setPriority(e.currentTarget.value)}
                                disabled={busy || !session}
                            />
                        </label>
                        <label>
                            Payload <small>JSON object</small>
                            <textarea
                                rows={9}
                                spellCheck={false}
                                value={payload}
                                onChange={(e) => setPayload(e.currentTarget.value)}
                                disabled={busy || !session}
                            />
                        </label>
                        {error && <Notice message={error} />}
                        {session ? (
                            <button
                                className="fx-button fx-primary"
                                type="button"
                                onClick={() => void createJob()}
                                disabled={busy}
                            >
                                <Icon name="playground" />
                                {busy ? 'Sending…' : 'Send job'}
                            </button>
                        ) : (
                            <SignInButton />
                        )}
                    </div>
                </section>
                <section className="fx-card">
                    <div className="fx-card-head">
                        <h2>Response</h2>
                        {result && <span className="fx-success">201 Created</span>}
                    </div>
                    {result ? (
                        <div className="fx-response" aria-live="polite">
                            <pre className="fx-code fx-raw-record">{result.text}</pre>
                            <Link className="fx-inline-link" href={`/dashboard/jobs/${result.job.id}`}>
                                View job #{result.job.id}
                                <Icon name="arrow" />
                            </Link>
                        </div>
                    ) : (
                        <Empty
                            icon="playground"
                            title={busy ? 'Waiting for the API…' : 'Send a job to see its response'}
                        />
                    )}
                </section>
            </div>
        </>
    );
}
