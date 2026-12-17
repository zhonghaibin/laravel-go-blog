import { Form, Link, useForm } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import AdminCan, { useAdminPermission } from '@/components/AdminCan';
import AdminFormErrors from '@/components/AdminFormErrors';
import CrawlerStatus from '@/components/CrawlerStatus';
import Pagination from '@/components/Pagination';
import { communityRequest } from '@/components/communityRequest';
import { t } from '@/i18n';
import type { CrawlerSource, CrawlRun, CrawledArticle, Paginated } from '@/types/site';

function ConfigForm({ source }: { source: CrawlerSource | null }) {
    const canManage = useAdminPermission('crawlers.manage');
    const form = useForm({
        name: source?.name ?? '',
        start_url: source?.rules?.start_url ?? '',
        mode: source?.rules?.mode ?? 'list',
        link_selector: source?.rules?.link_selector ?? '',
        next_selector: source?.rules?.next_selector ?? '',
        title_selector: source?.rules?.title_selector ?? 'h1',
        body_selector: source?.rules?.body_selector ?? 'article',
        summary_selector: source?.rules?.summary_selector ?? '',
        remove_selector: source?.rules?.remove_selector ?? '',
        max_pages: source?.rules?.max_pages ?? 1,
        max_articles: source?.rules?.max_articles ?? 20,
        delay_ms: source?.rules?.delay_ms ?? 1000,
        enabled: source?.enabled ?? true,
        version: source?.version ?? 1,
    });
    const selectors = [
        'link_selector',
        'next_selector',
        'title_selector',
        'body_selector',
        'summary_selector',
        'remove_selector',
    ] as const;
    return (
        <form
            className="admin-form"
            onSubmit={(event) => {
                event.preventDefault();
                if (!canManage || form.processing) return;
                const options = { preserveScroll: true };
                if (source) form.put('/admin/crawlers/' + source.id, options);
                else form.post('/admin/crawlers', options);
            }}
        >
            <fieldset className="admin-form-fields" disabled={!canManage || form.processing}>
                <AdminFormErrors errors={form.errors} />
                {!canManage && <p className="community-note">{t('crawlers.read_only')}</p>}
                <section className="admin-card admin-settings-section">
                    <h2>{t('crawlers.settings')}</h2>
                    <div className="field">
                        <label htmlFor="crawler-name">{t('crawlers.name')}</label>
                        <input
                            id="crawler-name"
                            required
                            maxLength={120}
                            value={form.data.name}
                            onChange={(e) => form.setData('name', e.target.value)}
                        />
                    </div>
                    <div className="field">
                        <label htmlFor="crawler-start-url">{t('crawlers.start_url')}</label>
                        <input
                            id="crawler-start-url"
                            type="url"
                            required
                            maxLength={2000}
                            placeholder="https://example.com/articles"
                            value={form.data.start_url}
                            onChange={(e) => form.setData('start_url', e.target.value)}
                        />
                    </div>
                    <div className="admin-form-grid">
                        <div className="field">
                            <label htmlFor="crawler-mode">{t('crawlers.mode')}</label>
                            <select
                                id="crawler-mode"
                                value={form.data.mode}
                                onChange={(e) => form.setData('mode', e.target.value as 'list' | 'article')}
                            >
                                <option value="list">{t('crawlers.list_mode')}</option>
                                <option value="article">{t('crawlers.article_mode')}</option>
                            </select>
                        </div>
                        <label className="admin-check">
                            <input
                                type="checkbox"
                                checked={form.data.enabled}
                                onChange={(e) => form.setData('enabled', e.target.checked)}
                            />
                            {t('crawlers.enabled')}
                        </label>
                    </div>
                    <p className="field-hint">{t('crawlers.scope_hint')}</p>
                </section>
                <section className="admin-card admin-settings-section">
                    <h2>{t('crawlers.selectors')}</h2>
                    <p className="field-hint">{t('crawlers.rules_hint')}</p>
                    <div className="admin-form-grid">
                        {selectors.map((key) => (
                            <div className="field" key={key}>
                                <label htmlFor={'crawler-' + key}>{t(`crawlers.${key}`)}</label>
                                <input
                                    id={'crawler-' + key}
                                    maxLength={500}
                                    required={
                                        key === 'title_selector' ||
                                        key === 'body_selector' ||
                                        (key === 'link_selector' && form.data.mode === 'list')
                                    }
                                    disabled={
                                        form.processing ||
                                        !canManage ||
                                        ((key === 'link_selector' || key === 'next_selector') &&
                                            form.data.mode === 'article')
                                    }
                                    value={form.data[key]}
                                    onChange={(e) => form.setData(key, e.target.value)}
                                />
                            </div>
                        ))}
                    </div>
                </section>
                <section className="admin-card admin-settings-section">
                    <h2>{t('crawlers.limits')}</h2>
                    <div className="admin-form-grid">
                        {(['max_pages', 'max_articles', 'delay_ms'] as const).map((key) => (
                            <div className="field" key={key}>
                                <label htmlFor={'crawler-' + key}>{t(`crawlers.${key}`)}</label>
                                <input
                                    id={'crawler-' + key}
                                    type="number"
                                    required
                                    min={key === 'delay_ms' ? 500 : 1}
                                    max={key === 'delay_ms' ? 10000 : key === 'max_pages' ? 10 : 50}
                                    value={form.data[key]}
                                    onChange={(e) => form.setData(key, Number(e.target.value))}
                                />
                            </div>
                        ))}
                    </div>
                    <p className="field-hint">{t('crawlers.interval_hint')}</p>
                </section>
            </fieldset>
            {canManage && (
                <div className="admin-savebar">
                    <Link href="/admin/crawlers">{t('crawlers.back')}</Link>
                    <button className="button" disabled={form.processing}>
                        {form.processing ? t('common.saving') : t('common.save_changes')}
                    </button>
                </div>
            )}
        </form>
    );
}
function Preview({ source }: { source: CrawlerSource }) {
    const [url, setURL] = useState(source.rules?.mode === 'article' ? (source.rules?.start_url ?? '') : '');
    const [preview, setPreview] = useState<Pick<CrawledArticle, 'title' | 'body' | 'summary'> | null>(null);
    const [error, setError] = useState('');
    const [processing, setProcessing] = useState(false);
    const controller = useRef<AbortController | null>(null);
    useEffect(() => () => controller.current?.abort(), []);
    return (
        <section className="admin-card">
            <h2>{t('crawlers.preview')}</h2>
            <p className="field-hint">{t('crawlers.preview_hint')}</p>
            <form
                className="admin-form"
                onSubmit={async (event) => {
                    event.preventDefault();
                    if (processing) return;
                    controller.current?.abort();
                    const request = new AbortController();
                    controller.current = request;
                    setProcessing(true);
                    setError('');
                    setPreview(null);
                    try {
                        const result = await communityRequest<Pick<CrawledArticle, 'title' | 'body' | 'summary'>>(
                            '/admin/crawlers/' + source.id + '/previews',
                            'POST',
                            { url },
                            request.signal,
                        );
                        if (!request.signal.aborted) setPreview(result);
                    } catch (error) {
                        if (!request.signal.aborted)
                            setError(error instanceof Error ? error.message : t('crawlers.preview_error'));
                    } finally {
                        if (!request.signal.aborted) setProcessing(false);
                    }
                }}
            >
                <label htmlFor="crawler-preview-url">{t('crawlers.preview_url')}</label>
                <input
                    id="crawler-preview-url"
                    type="url"
                    required
                    maxLength={2000}
                    value={url}
                    onChange={(e) => {
                        setURL(e.target.value);
                        setPreview(null);
                    }}
                    disabled={processing}
                />
                <button className="button button-small" disabled={processing}>
                    {processing ? t('crawlers.previewing') : t('crawlers.preview')}
                </button>
            </form>
            {error && (
                <p role="alert" className="form-alert">
                    {error}
                </p>
            )}
            {preview && (
                <div className="crawler-preview">
                    <h3>
                        {t('crawlers.preview_result')}: {preview.title}
                    </h3>
                    <p>{preview.summary}</p>
                    <div className="rich-content" dangerouslySetInnerHTML={{ __html: preview.body }} />
                </div>
            )}
        </section>
    );
}
export default function CrawlerEditor({
    source,
    runs,
}: {
    source: CrawlerSource | null;
    runs: Paginated<CrawlRun> | null;
}) {
    return (
        <AdminLayout
            title={source?.name ?? t('crawlers.create')}
            description={t('crawlers.description')}
            actions={
                <div className="button-row">
                    <Link href="/admin/crawlers">{t('crawlers.back')}</Link>
                    {source && (
                        <Link href={'/admin/crawlers/' + source.id + '/articles'}>{t('crawlers.view_results')}</Link>
                    )}
                </div>
            }
        >
            <div className="admin-stack">
                <ConfigForm key={(source?.id ?? 'new') + ':' + (source?.version ?? 1)} source={source} />
                {source ? (
                    <>
                        <AdminCan permission="crawlers.manage">
                            <Preview key={source.id + ':' + source.version} source={source} />
                        </AdminCan>
                        <section className="admin-card">
                            <h2>{t('crawlers.runs')}</h2>
                            <p className="field-hint">{t('crawlers.save_before_run')}</p>
                            <p className="field-hint">{t('crawlers.run_help')}</p>
                            <AdminCan permission="crawlers.manage">
                                <Form action={'/admin/crawlers/' + source.id + '/runs'} method="post">
                                    {({ errors, processing }) => (
                                        <>
                                            <AdminFormErrors errors={errors} />
                                            <input name="version" type="hidden" value={source.version} />
                                            <button
                                                className="button button-small"
                                                disabled={processing || !source.enabled}
                                            >
                                                {t('crawlers.start')}
                                            </button>
                                        </>
                                    )}
                                </Form>
                            </AdminCan>
                            <div className="admin-table-wrap">
                                <table className="admin-table">
                                    <thead>
                                        <tr>
                                            <th>{t('crawlers.runs')}</th>
                                            <th>{t('common.status')}</th>
                                            <th>{t('crawlers.saved')}</th>
                                            <th>{t('crawlers.failed')}</th>
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {runs?.data?.map((run) => (
                                            <tr key={run.id}>
                                                <td>
                                                    <Link href={'/admin/crawlers/' + source.id + '/runs/' + run.id}>
                                                        {t('crawlers.run_id', { id: run.id })}
                                                    </Link>
                                                    <small>{run.created_at?.slice(0, 19).replace('T', ' ')}</small>
                                                </td>
                                                <td>
                                                    <CrawlerStatus status={run.status} />
                                                </td>
                                                <td>{run.saved_count}</td>
                                                <td>{run.failed_count}</td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                            {!runs?.data?.length && <p className="admin-empty">{t('crawlers.no_runs')}</p>}
                            {runs && <Pagination page={runs} />}
                        </section>
                    </>
                ) : (
                    <p className="field-hint">{t('crawlers.save_first')}</p>
                )}
            </div>
        </AdminLayout>
    );
}
