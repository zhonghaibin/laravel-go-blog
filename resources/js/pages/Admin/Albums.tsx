import { Form, Link } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import AdminCan from '@/components/AdminCan';
import AdminFormErrors from '@/components/AdminFormErrors';
import Pagination from '@/components/Pagination';
import { t } from '@/i18n';
import type { Album, Paginated } from '@/types/site';

export default function Albums({
    albums,
    filters,
}: {
    albums: Paginated<Album>;
    filters: { search: string; status: string };
}) {
    return (
        <AdminLayout
            title={t('albums.title')}
            description={t('albums.description')}
            actions={
                <AdminCan permission="albums.manage">
                    <Link href="/admin/albums/create" className="button">
                        {t('albums.create')}
                    </Link>
                </AdminCan>
            }
        >
            <section className="admin-card">
                <Form action="/admin/albums" method="get" className="admin-filters" key={JSON.stringify(filters)}>
                    {({ errors, processing }) => (
                        <>
                            <AdminFormErrors errors={errors} />
                            <input
                                name="search"
                                aria-label={t('albums.search')}
                                placeholder={t('albums.search')}
                                maxLength={100}
                                defaultValue={filters?.search ?? ''}
                            />
                            <select name="status" aria-label={t('common.status')} defaultValue={filters?.status ?? ''}>
                                <option value="">{t('common.all_statuses')}</option>
                                <option value="draft">{t('albums.hidden')}</option>
                                <option value="published">{t('albums.public')}</option>
                            </select>
                            <button className="button button-small" disabled={processing}>
                                {t('common.filter')}
                            </button>
                            <Link href="/admin/albums">{t('common.reset')}</Link>
                        </>
                    )}
                </Form>
                <div className="admin-table-wrap">
                    <table className="admin-table">
                        <thead>
                            <tr>
                                <th>{t('albums.name')}</th>
                                <th>{t('albums.photos')}</th>
                                <th>{t('common.status')}</th>
                                <th>{t('common.sort_order')}</th>
                                <th>{t('common.actions')}</th>
                            </tr>
                        </thead>
                        <tbody>
                            {albums?.data?.map((album) => (
                                <tr key={album.id}>
                                    <td>
                                        <Link href={'/admin/albums/' + album.id}>{album.title}</Link>
                                        <small>{album.description}</small>
                                    </td>
                                    <td>{t('albums.photo_count', { count: album.photos_count ?? 0 })}</td>
                                    <td>
                                        <span className={'status-badge ' + album.status}>
                                            {album.status === 'published' ? t('albums.public') : t('albums.hidden')}
                                        </span>
                                    </td>
                                    <td>{album.sort_order}</td>
                                    <td>
                                        <div className="button-row">
                                            <Link href={'/admin/albums/' + album.id}>{t('albums.open')}</Link>
                                            {album.status === 'published' && (
                                                <Link href={album.url}>{t('albums.view')}</Link>
                                            )}
                                            <AdminCan permission="albums.manage">
                                                <Form
                                                    action={'/admin/albums/' + album.id}
                                                    method="delete"
                                                    options={{ preserveScroll: true }}
                                                    onBefore={() =>
                                                        window.confirm(
                                                            t('albums.delete_warning', { title: album.title }),
                                                        )
                                                    }
                                                >
                                                    {({ errors, processing }) => (
                                                        <>
                                                            <input type="hidden" name="version" value={album.version} />
                                                            <button className="admin-danger" disabled={processing}>
                                                                {t('common.delete')}
                                                            </button>
                                                            <AdminFormErrors errors={errors} />
                                                            {errors.version && (
                                                                <Link href="/admin/albums">{t('albums.refresh')}</Link>
                                                            )}
                                                        </>
                                                    )}
                                                </Form>
                                            </AdminCan>
                                        </div>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
                {!albums?.data?.length && <p className="admin-empty">{t('albums.admin_empty')}</p>}
                {albums && <Pagination page={albums} />}
            </section>
        </AdminLayout>
    );
}
