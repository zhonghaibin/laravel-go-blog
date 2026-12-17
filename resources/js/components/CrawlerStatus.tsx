import { t } from '@/i18n';
import type { CrawlRun } from '@/types/site';
export default function CrawlerStatus({ status }: { status: CrawlRun['status'] }) {
    const labels = {
        queued: t('crawlers.status_queued'),
        running: t('crawlers.status_running'),
        completed: t('crawlers.status_completed'),
        partial: t('crawlers.status_partial'),
        failed: t('crawlers.status_failed'),
        canceled: t('crawlers.status_canceled'),
    };
    return <span className={'status-badge crawler-status-' + status}>{labels[status] ?? status}</span>;
}
