import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import { t } from '@/i18n';
import AdminCan from '@/components/AdminCan';
import AdminLayout from '@/layouts/AdminLayout';
import AdminFormErrors from '@/components/AdminFormErrors';
import Pagination from '@/components/Pagination';
import type { ContentPage, Paginated } from '@/types/site';
export default function Pages({
    pages,
    filters,
}: {
    pages: Paginated<ContentPage>;
    filters: { search: string; status: string };
}) {
    const [deleting, setDeleting] = useState<number | null>(null);
    return (
        <AdminLayout
            title={t('pages.title')}
            description={t('pages.description')}
            actions={
                <AdminCan permission="pages.manage">
                    <Link className="button" href="/admin/pages/create">
                        {t('pages.create')}
                    </Link>
                </AdminCan>
            }
        >
            <section className="admin-card">
                <Form action="/admin/pages" method="get" className="admin-filters">
                    {({ errors, processing }) => (
                        <>
                            <AdminFormErrors errors={errors} />
                            <input
                                name="search"
                                aria-label={t('pages.search')}
                                placeholder={t('pages.search')}
                                maxLength={100}
                                defaultValue={filters.search}
                                key={filters.search}
                            />
                            <select
                                name="status"
                                aria-label={t('common.status')}
                                defaultValue={filters.status}
                                key={filters.status}
                            >
                                <option value="">{t('common.all_statuses')}</option>
                                <option value="draft">{t('common.draft')}</option>
                                <option value="published">{t('common.published')}</option>
                            </select>
                            <button className="button button-small" disabled={processing}>
                                {t('common.filter')}
                            </button>
                            <Link href="/admin/pages">{t('common.reset')}</Link>
                        </>
                    )}
                </Form>
                <div className="admin-table-wrap">
                    <table className="admin-table">
                        <thead>
                            <tr>
                                <th>{t('pages.name')}</th>
                                <th>{t('pages.slug')}</th>
                                <th>{t('common.status')}</th>
                                <th>{t('common.updated_date')}</th>
                                <th>{t('common.actions')}</th>
                            </tr>
                        </thead>
                        <tbody>
                            {pages.data?.map((page) => (
                                <tr key={page.id}>
                                    <td>
                                        <Link href={`/admin/pages/${page.id}`}>{page.title}</Link>
                                        <small>{page.summary}</small>
                                    </td>
                                    <td>{page.slug}</td>
                                    <td>
                                        <span className={`status-badge ${page.status}`}>
                                            {page.status === 'published' ? t('common.published') : t('common.draft')}
                                        </span>
                                    </td>
                                    <td>{page.updated_at?.slice(0, 10)}</td>
                                    <td>
                                        <div className="button-row">
                                            <Link href={`/admin/pages/${page.id}`}>{t('pages.open')}</Link>
                                            {page.status === 'published' && (
                                                <Link href={page.url}>{t('pages.view')}</Link>
                                            )}
                                            <AdminCan permission="pages.manage">
                                                <button
                                                    type="button"
                                                    className="text-button danger-text"
                                                    onClick={() => setDeleting(page.id)}
                                                >
                                                    {t('common.delete')}
                                                </button>
                                            </AdminCan>
                                        </div>
                                        {deleting === page.id && (
                                            <Form
                                                action={`/admin/pages/${page.id}`}
                                                method="delete"
                                                onSuccess={() => setDeleting(null)}
                                                options={{ preserveScroll: true }}
                                            >
                                                {({ errors, processing }) => (
                                                    <div className="comment-confirm">
                                                        <AdminFormErrors errors={errors} />
                                                        <input type="hidden" name="version" value={page.version} />
                                                        <p>{t('pages.delete_warning', { title: page.title })}</p>
                                                        <div className="button-row">
                                                            <button
                                                                className="button button-small button-danger"
                                                                disabled={processing}
                                                            >
                                                                {t('common.confirm_delete')}
                                                            </button>
                                                            <button
                                                                type="button"
                                                                className="text-button"
                                                                disabled={processing}
                                                                onClick={() => setDeleting(null)}
                                                            >
                                                                {t('common.cancel')}
                                                            </button>
                                                        </div>
                                                    </div>
                                                )}
                                            </Form>
                                        )}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
                {pages.data?.length === 0 && <p className="community-note">{t('pages.empty')}</p>}
                <Pagination page={pages} />
            </section>
        </AdminLayout>
    );
}
