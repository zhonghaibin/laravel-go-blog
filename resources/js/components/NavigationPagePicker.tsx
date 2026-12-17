import { useEffect, useState } from 'react';
import { t } from '@/i18n';
import { communityRequest } from '@/components/communityRequest';
import type { Paginated } from '@/types/site';
type Target = { id: number; label: string; status: string };
export default function NavigationPagePicker({
    value,
    onChange,
}: {
    value: string;
    onChange: (value: string) => void;
}) {
    const [search, setSearch] = useState('');
    const [page, setPage] = useState(1);
    const [revision, setRevision] = useState(0);
    const [result, setResult] = useState<Paginated<Target> | null>(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');
    useEffect(() => {
        const controller = new AbortController();
        setLoading(true);
        setError('');
        const timer = window.setTimeout(() => {
            void communityRequest<Paginated<Target>>(
                `/admin/navigation-targets?${new URLSearchParams({ kind: 'page', search, page: String(page) })}`,
                'GET',
                undefined,
                controller.signal,
            )
                .then((data) => {
                    if (!controller.signal.aborted) setResult(data);
                })
                .catch((reason: unknown) => {
                    if (!controller.signal.aborted)
                        setError(reason instanceof Error ? reason.message : t('community.request_failed'));
                })
                .finally(() => {
                    if (!controller.signal.aborted) setLoading(false);
                });
        }, 250);
        return () => {
            controller.abort();
            window.clearTimeout(timer);
        };
    }, [search, page, revision]);
    return (
        <div className="field">
            <label htmlFor="nav-page-search">{t('navigation.page_search')}</label>
            <input
                id="nav-page-search"
                type="search"
                maxLength={100}
                value={search}
                onChange={(e) => {
                    setSearch(e.target.value);
                    setPage(1);
                }}
            />
            <label htmlFor="nav-page">{t('navigation.page')}</label>
            <select id="nav-page" required value={value} onChange={(e) => onChange(e.target.value)} aria-busy={loading}>
                <option value="">{t('navigation.select_page')}</option>
                {value && !result?.data?.some((item) => String(item.id) === value) && (
                    <option value={value}>{t('navigation.selected_page', { id: value })}</option>
                )}
                {result?.data?.map((item) => (
                    <option key={item.id} value={item.id}>
                        {item.label}
                        {item.status === 'draft' ? t('navigation.page_draft') : ''}
                    </option>
                ))}
            </select>
            <small>{t('navigation.page_hint')}</small>
            {loading && <small role="status">{t('navigation.loading_pages')}</small>}
            {error && (
                <p className="form-alert" role="alert">
                    {error}{' '}
                    <button type="button" className="text-button" onClick={() => setRevision((value) => value + 1)}>
                        {t('common.reload')}
                    </button>
                </p>
            )}
            {result && result.last_page > 1 && (
                <div className="button-row">
                    <button
                        type="button"
                        className="text-button"
                        disabled={loading || page <= 1}
                        onClick={() => setPage((value) => value - 1)}
                    >
                        {t('common.previous_page')}
                    </button>
                    <span>{t('common.page_summary', { current: result.current_page, total: result.last_page })}</span>
                    <button
                        type="button"
                        className="text-button"
                        disabled={loading || page >= result.last_page}
                        onClick={() => setPage((value) => value + 1)}
                    >
                        {t('common.next_page')}
                    </button>
                </div>
            )}
        </div>
    );
}
