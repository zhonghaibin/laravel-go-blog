import { Form, Link } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import AdminCan from '@/components/AdminCan';
import AdminFormErrors from '@/components/AdminFormErrors';
import Pagination from '@/components/Pagination';
import { t } from '@/i18n';
import type { CrawlerSource, CrawledArticle, Paginated } from '@/types/site';
export default function CrawledArticles({
    source,
    articles,
    filters,
}: {
    source: CrawlerSource;
    articles: Paginated<CrawledArticle>;
    filters: { search: string; status: string };
}) {
    const base = '/admin/crawlers/' + source?.id;
    return (
        <AdminLayout
            title={t('crawlers.results')}
            description={source?.name}
            actions={<Link href={base}>{t('crawlers.back_source')}</Link>}
        >
            <section className="admin-card">
                <Form action={base + '/articles'} method="get" className="admin-filters" key={JSON.stringify(filters)}>
                    {({ errors, processing }) => (
                        <>
                            <AdminFormErrors errors={errors} />
                            <input
                                name="search"
                                maxLength={100}
                                aria-label={t('crawlers.search_articles')}
                                placeholder={t('crawlers.search_articles')}
                                defaultValue={filters?.search ?? ''}
                            />
                            <select name="status" aria-label={t('common.status')} defaultValue={filters?.status ?? ''}>
                                <option value="">{t('crawlers.all_states')}</option>
                                <option value="pending">{t('crawlers.pending')}</option>
                                <option value="imported">{t('crawlers.imported_state')}</option>
                            </select>
                            <button className="button button-small" disabled={processing}>
                                {t('common.filter')}
                            </button>
                            <Link href={base + '/articles'}>{t('common.reset')}</Link>
                        </>
                    )}
                </Form>
                <div className="admin-table-wrap">
                    <table className="admin-table">
                        <thead>
                            <tr>
                                <th>{t('editor.title_label')}</th>
                                <th>{t('common.status')}</th>
                                <th>{t('crawlers.collected_at')}</th>
                                <th>{t('common.actions')}</th>
                            </tr>
                        </thead>
                        <tbody>
                            {articles?.data?.map((article) => (
                                <tr key={article.id}>
                                    <td>
                                        <Link href={base + '/articles/' + article.id}>{article.title}</Link>
                                        <small>{article.summary}</small>
                                        <a href={article.source_url} target="_blank" rel="noopener noreferrer nofollow">
                                            {t('crawlers.source_url')} ↗
                                        </a>
                                    </td>
                                    <td>
                                        {article.imported_at ? t('crawlers.imported_state') : t('crawlers.pending')}
                                    </td>
                                    <td>{article.created_at?.slice(0, 10)}</td>
                                    <td>
                                        <Link href={base + '/articles/' + article.id}>{t('crawlers.review')}</Link>
                                        {!article.imported_at && (
                                            <AdminCan permission="crawlers.manage">
                                                <Form
                                                    action={base + '/articles/' + article.id}
                                                    method="delete"
                                                    onBefore={() =>
                                                        window.confirm(t('crawlers.delete_article_warning'))
                                                    }
                                                >
                                                    {({ errors, processing }) => (
                                                        <>
                                                            <input
                                                                name="version"
                                                                type="hidden"
                                                                value={article.version}
                                                            />
                                                            <button className="admin-danger" disabled={processing}>
                                                                {t('common.delete')}
                                                            </button>
                                                            <AdminFormErrors errors={errors} />
                                                        </>
                                                    )}
                                                </Form>
                                            </AdminCan>
                                        )}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
                {!articles?.data?.length && <p className="admin-empty">{t('crawlers.no_articles')}</p>}
                {articles && <Pagination page={articles} />}
            </section>
        </AdminLayout>
    );
}
