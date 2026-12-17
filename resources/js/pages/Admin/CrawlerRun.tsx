import { Form, Link, usePoll } from '@inertiajs/react';
import { useEffect } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import AdminCan from '@/components/AdminCan';
import AdminFormErrors from '@/components/AdminFormErrors';
import CrawlerStatus from '@/components/CrawlerStatus';
import { t } from '@/i18n';
import type { CrawlerSource, CrawlRun } from '@/types/site';
export default function CrawlerRun({
    source,
    run,
    recoverable,
}: {
    source: CrawlerSource;
    run: CrawlRun;
    recoverable: boolean;
}) {
    const active = run?.status === 'queued' || run?.status === 'running';
    const { start, stop } = usePoll(5000, { only: ['run', 'recoverable'] }, { autoStart: false });
    useEffect(() => {
        if (active) start();
        else stop();
        return stop;
    }, [active, start, stop]);
    const base = '/admin/crawlers/' + source?.id;
    const endpoint = base + '/runs/' + run?.id;
    return (
        <AdminLayout
            title={t('crawlers.run_id', { id: run?.id ?? 0 })}
            description={t('crawlers.run_description')}
            actions={
                <div className="button-row">
                    <Link href={base}>{t('crawlers.back_source')}</Link>
                    <Link href={base + '/articles'}>{t('crawlers.view_results')}</Link>
                    <Link href={endpoint} preserveScroll>
                        {t('crawlers.refresh')}
                    </Link>
                </div>
            }
        >
            <div className="admin-stack">
                <section className="admin-card">
                    <CrawlerStatus status={run.status} />
                    <p className="field-hint">{t('crawlers.run_help')}</p>
                    <div className="crawler-stats">
                        {(
                            [
                                'pages_count',
                                'discovered_count',
                                'processed_count',
                                'saved_count',
                                'skipped_count',
                                'failed_count',
                            ] as const
                        ).map((key, index) => (
                            <div key={key}>
                                <small>
                                    {
                                        [
                                            t('crawlers.pages'),
                                            t('crawlers.discovered'),
                                            t('crawlers.processed'),
                                            t('crawlers.saved'),
                                            t('crawlers.skipped'),
                                            t('crawlers.failed'),
                                        ][index]
                                    }
                                </small>
                                <strong>{run?.[key] ?? 0}</strong>
                            </div>
                        ))}
                    </div>
                    {run?.error_message && <p className="form-alert">{run.error_message}</p>}
                    <AdminCan permission="crawlers.manage">
                        <div className="button-row">
                            {active && (
                                <Form
                                    action={endpoint}
                                    method="delete"
                                    onBefore={() => window.confirm(t('crawlers.cancel_warning'))}
                                >
                                    {({ errors, processing }) => (
                                        <>
                                            <input type="hidden" name="version" value={run.version} />
                                            <button className="admin-danger" disabled={processing}>
                                                {t('crawlers.cancel')}
                                            </button>
                                            <AdminFormErrors errors={errors} />
                                        </>
                                    )}
                                </Form>
                            )}
                            {recoverable && run?.status !== 'completed' && run?.status !== 'partial' && (
                                <Form action={endpoint} method="put">
                                    {({ errors, processing }) => (
                                        <>
                                            <input type="hidden" name="version" value={run.version} />
                                            <button
                                                className="button button-small"
                                                disabled={processing || !source?.enabled}
                                            >
                                                {t('crawlers.resume')}
                                            </button>
                                            <AdminFormErrors errors={errors} />
                                        </>
                                    )}
                                </Form>
                            )}
                        </div>
                    </AdminCan>
                </section>
                <section className="admin-card">
                    <h2>{t('crawlers.logs')}</h2>
                    {run?.logs?.length ? (
                        <ul className="crawler-logs">
                            {run.logs.map((log, index) => (
                                <li key={index}>
                                    <span className="crawler-url">{log.url}</span>
                                    <p>{log.message}</p>
                                </li>
                            ))}
                        </ul>
                    ) : (
                        <p className="admin-empty">{t('crawlers.no_logs')}</p>
                    )}
                </section>
                <section className="admin-card">
                    <h2>{t('crawlers.snapshot')}</h2>
                    <p className="field-hint">{t('crawlers.configuration_changed')}</p>
                    <dl className="crawler-rules">
                        <dt>{t('crawlers.start_url')}</dt>
                        <dd>{run?.rules?.start_url}</dd>
                        {(
                            [
                                'link_selector',
                                'next_selector',
                                'title_selector',
                                'body_selector',
                                'summary_selector',
                                'remove_selector',
                            ] as const
                        ).map((key) => (
                            <div key={key}>
                                <dt>{t(`crawlers.${key}`)}</dt>
                                <dd>
                                    <code>{run?.rules?.[key] || '—'}</code>
                                </dd>
                            </div>
                        ))}
                    </dl>
                </section>
            </div>
        </AdminLayout>
    );
}
