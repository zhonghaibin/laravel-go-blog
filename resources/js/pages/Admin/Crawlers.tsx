import { Form, Link } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import AdminCan from '@/components/AdminCan';
import AdminFormErrors from '@/components/AdminFormErrors';
import Pagination from '@/components/Pagination';
import { t } from '@/i18n';
import type { CrawlerSource, Paginated } from '@/types/site';

export default function Crawlers({
    sources,
    filters,
}: {
    sources: Paginated<CrawlerSource>;
    filters: { search: string };
}) {
    return (
        <AdminLayout
            title={t('crawlers.title')}
            description={t('crawlers.description')}
            actions={
                <AdminCan permission="crawlers.manage">
                    <Link className="button" href="/admin/crawlers/create">
                        {t('crawlers.create')}
                    </Link>
                </AdminCan>
            }
        >
            <section className="admin-card">
                <Form action="/admin/crawlers" method="get" className="admin-filters" key={filters?.search}>
                    {({ errors, processing }) => (
                        <>
                            <AdminFormErrors errors={errors} />
                            <input
                                name="search"
                                maxLength={100}
                                defaultValue={filters?.search ?? ''}
                                aria-label={t('crawlers.search')}
                                placeholder={t('crawlers.search')}
                            />
                            <button className="button button-small" disabled={processing}>
                                {t('common.filter')}
                            </button>
                            <Link href="/admin/crawlers">{t('common.reset')}</Link>
                        </>
                    )}
                </Form>
                <div className="admin-table-wrap">
                    <table className="admin-table">
                        <thead>
                            <tr>
                                <th>{t('crawlers.name')}</th>
                                <th>{t('crawlers.start_url')}</th>
                                <th>{t('common.status')}</th>
                                <th>{t('common.actions')}</th>
                            </tr>
                        </thead>
                        <tbody>
                            {sources?.data?.map((source) => (
                                <tr key={source.id}>
                                    <td>
                                        <Link href={'/admin/crawlers/' + source.id}>{source.name}</Link>
                                    </td>
                                    <td className="crawler-url">{source.rules?.start_url}</td>
                                    <td>{source.enabled ? t('crawlers.enabled') : t('crawlers.disabled')}</td>
                                    <td>
                                        <div className="button-row">
                                            <Link href={'/admin/crawlers/' + source.id}>{t('crawlers.open')}</Link>
                                            <Link href={'/admin/crawlers/' + source.id + '/articles'}>
                                                {t('crawlers.view_results')}
                                            </Link>
                                        </div>
                                        <AdminCan permission="crawlers.manage">
                                            <Form
                                                action={'/admin/crawlers/' + source.id}
                                                method="delete"
                                                onBefore={() =>
                                                    window.confirm(t('crawlers.delete_warning', { name: source.name }))
                                                }
                                            >
                                                {({ errors, processing }) => (
                                                    <>
                                                        <input name="version" type="hidden" value={source.version} />
                                                        <button className="admin-danger" disabled={processing}>
                                                            {t('common.delete')}
                                                        </button>
                                                        <AdminFormErrors errors={errors} />
                                                    </>
                                                )}
                                            </Form>
                                        </AdminCan>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
                {!sources?.data?.length && <p className="admin-empty">{t('crawlers.empty')}</p>}
                {sources && <Pagination page={sources} />}
            </section>
        </AdminLayout>
    );
}
