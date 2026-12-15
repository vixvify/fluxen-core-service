import { Head } from '@inertiajs/react';

import Playground from '../dashboard/Playground';
import { useDashboardAuth } from '../dashboard/api';
import { JobDetails, Jobs, ManagementPage, Overview, Queues, Workers } from '../dashboard/monitor';
import { sections, type DashboardSection } from '../dashboard/navigation';
import DashboardLayout from '../layouts/DashboardLayout';

type Props = { section: Exclude<DashboardSection, 'job'> } | { section: 'job'; jobId: string };

function Dashboard(props: Props) {
    const { session } = useDashboardAuth();
    const title = props.section === 'job' ? 'Job Details' : sections.find((item) => item.id === props.section)?.label;

    return (
        <>
            <Head title={`${title ?? 'Dashboard'} · Fluxen`} />
            {props.section === 'overview' && <Overview />}
            {props.section === 'jobs' && <Jobs />}
            {props.section === 'job' && (
                <JobDetails key={`${session?.token.access_token ?? 'guest'}:${props.jobId}`} jobId={props.jobId} />
            )}
            {props.section === 'queues' && <Queues />}
            {props.section === 'workers' && <Workers />}
            {props.section === 'playground' && <Playground key={session?.token.access_token ?? 'guest'} />}
            {(props.section === 'scheduled' || props.section === 'projects' || props.section === 'keys') && (
                <ManagementPage section={props.section} />
            )}
        </>
    );
}

Dashboard.layout = DashboardLayout;

export default Dashboard;
