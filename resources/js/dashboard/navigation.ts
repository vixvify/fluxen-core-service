import type { IconName } from './ui';

interface NavItem {
    id: string;
    label: string;
    href: string;
    icon: IconName;
}

export const sections = [
    { id: 'overview', label: 'Overview', href: '/dashboard', icon: 'overview' },
    { id: 'jobs', label: 'Jobs', href: '/dashboard/jobs', icon: 'jobs' },
    { id: 'queues', label: 'Queues', href: '/dashboard/queues', icon: 'queues' },
    { id: 'workers', label: 'Workers', href: '/dashboard/workers', icon: 'workers' },
    { id: 'scheduled', label: 'Scheduled Jobs', href: '/dashboard/scheduled-jobs', icon: 'scheduled' },
    { id: 'projects', label: 'Projects', href: '/dashboard/projects', icon: 'projects' },
    { id: 'keys', label: 'API Keys', href: '/dashboard/api-keys', icon: 'keys' },
    { id: 'playground', label: 'Playground', href: '/dashboard/playground', icon: 'playground' },
] as const satisfies readonly NavItem[];

export type DashboardSection = (typeof sections)[number]['id'] | 'job';
