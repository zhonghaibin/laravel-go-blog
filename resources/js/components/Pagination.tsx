import { t } from '@/i18n';
import { Link } from '@inertiajs/react';
import type { Paginated } from '@/types/site';

export default function Pagination({ page }: { page: Omit<Paginated<unknown>, 'data'> }) {
    if (page.last_page <= 1) return null;
    return (
        <nav className="pagination" aria-label={t('posts.pagination')}>
            {page.prev_page_url ? (
                <Link href={page.prev_page_url} className="pagination-link" preserveScroll>
                    {t('common.previous_page')}
                </Link>
            ) : (
                <span />
            )}
            <span>{t('common.page_summary', { current: page.current_page, total: page.last_page })}</span>
            {page.next_page_url ? (
                <Link href={page.next_page_url} className="pagination-link" preserveScroll>
                    {t('common.next_page')}
                </Link>
            ) : (
                <span />
            )}
        </nav>
    );
}
