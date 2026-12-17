import { Form, Link } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import AdminCan, { useAdminPermission } from '@/components/AdminCan';
import AdminFormErrors from '@/components/AdminFormErrors';
import AlbumUpload from '@/components/AlbumUpload';
import PhotoImage from '@/components/PhotoImage';
import Pagination from '@/components/Pagination';
import { t } from '@/i18n';
import type { Album, Photo, Paginated } from '@/types/site';

function PhotoCard({ photo, albumID }: { photo: Photo; albumID: number }) {
    const canManage = useAdminPermission('albums.manage');
    const endpoint = '/admin/albums/' + albumID + '/photos/' + photo.id;
    return (
        <article className="admin-photo-card">
            <a href={photo.url} target="_blank" rel="noopener noreferrer" aria-label={t('albums.open_original')}>
                <PhotoImage url={photo.url} alt={photo.alt_text || photo.title || t('albums.photo_fallback')} />
            </a>
            <div className="admin-photo-copy">
                <strong>{photo.title || t('albums.photo_fallback')}</strong>
                <p className="field-hint">
                    {t('albums.dimensions', {
                        width: photo.width,
                        height: photo.height,
                        size: (photo.size / 1024 / 1024).toFixed(2),
                    })}
                </p>
                <span className="status-badge">{photo.is_visible ? t('albums.visible') : t('albums.hidden')}</span>
                <details>
                    <summary>{t('albums.photo_details')}</summary>
                    <Form action={endpoint} method="put" options={{ preserveScroll: true }}>
                        {({ errors, processing }) => (
                            <fieldset className="admin-form-fields" disabled={processing || !canManage}>
                                <AdminFormErrors errors={errors} />
                                <input type="hidden" name="version" value={photo.version} />
                                <label>
                                    {t('albums.photo_title')}
                                    <input name="title" maxLength={120} defaultValue={photo.title} />
                                </label>
                                <label>
                                    {t('albums.alt_text')}
                                    <input name="alt_text" maxLength={200} defaultValue={photo.alt_text} />
                                </label>
                                <small>{t('albums.alt_hint')}</small>
                                <label>
                                    {t('albums.caption')}
                                    <textarea name="caption" rows={3} maxLength={1000} defaultValue={photo.caption} />
                                </label>
                                <label>
                                    {t('common.sort_order')}
                                    <input
                                        name="sort_order"
                                        type="number"
                                        required
                                        min={0}
                                        max={10000}
                                        defaultValue={photo.sort_order}
                                    />
                                </label>
                                <label className="admin-check">
                                    <input
                                        name="is_visible"
                                        type="checkbox"
                                        value="1"
                                        defaultChecked={photo.is_visible}
                                    />
                                    {t('albums.visible')}
                                </label>
                                <AdminCan permission="albums.manage">
                                    <button className="button button-small" disabled={processing}>
                                        {processing ? t('common.saving') : t('albums.save_photo')}
                                    </button>
                                </AdminCan>
                                {errors.version && <Link href={'/admin/albums/' + albumID}>{t('albums.refresh')}</Link>}
                            </fieldset>
                        )}
                    </Form>
                </details>
                <AdminCan permission="albums.manage">
                    <Form
                        action={endpoint}
                        method="delete"
                        options={{ preserveScroll: true }}
                        onBefore={() => window.confirm(t('albums.delete_photo_warning'))}
                    >
                        {({ errors, processing }) => (
                            <>
                                <input type="hidden" name="version" value={photo.version} />
                                <button className="admin-danger" disabled={processing}>
                                    {t('common.delete')}
                                </button>
                                <AdminFormErrors errors={errors} />
                                {errors.version && <Link href={'/admin/albums/' + albumID}>{t('albums.refresh')}</Link>}
                            </>
                        )}
                    </Form>
                </AdminCan>
            </div>
        </article>
    );
}

export default function AlbumEditor({ album, photos }: { album: Album | null; photos: Paginated<Photo> | null }) {
    const canManage = useAdminPermission('albums.manage');
    return (
        <AdminLayout
            title={album?.title ?? t('albums.create')}
            description={t('albums.description')}
            actions={
                <div className="button-row">
                    <Link href="/admin/albums">{t('albums.back')}</Link>
                    {album?.status === 'published' && <Link href={album.url}>{t('albums.view')}</Link>}
                </div>
            }
        >
            <div className="admin-stack">
                <section className="admin-card">
                    <h2>{t('albums.album_settings')}</h2>
                    <Form
                        key={(album?.id ?? 'new') + ':' + (album?.version ?? 1)}
                        action={album ? '/admin/albums/' + album.id : '/admin/albums'}
                        method={album ? 'put' : 'post'}
                        className="admin-form"
                        options={{ preserveScroll: true }}
                    >
                        {({ errors, processing }) => (
                            <fieldset className="admin-form-fields" disabled={processing || !canManage}>
                                <AdminFormErrors errors={errors} />
                                <input type="hidden" name="version" value={album?.version ?? 1} />
                                <div className="admin-form-grid">
                                    <div className="field">
                                        <label htmlFor="album-title">{t('albums.name')}</label>
                                        <input
                                            id="album-title"
                                            name="title"
                                            required
                                            maxLength={120}
                                            defaultValue={album?.title ?? ''}
                                        />
                                    </div>
                                    <div className="field">
                                        <label htmlFor="album-status">{t('common.status')}</label>
                                        <select id="album-status" name="status" defaultValue={album?.status ?? 'draft'}>
                                            <option value="draft">{t('albums.hidden')}</option>
                                            <option value="published">{t('albums.public')}</option>
                                        </select>
                                    </div>
                                </div>
                                <div className="field">
                                    <label htmlFor="album-description">{t('albums.introduction')}</label>
                                    <textarea
                                        id="album-description"
                                        name="description"
                                        maxLength={1000}
                                        rows={3}
                                        defaultValue={album?.description ?? ''}
                                    />
                                </div>
                                <div className="field">
                                    <label htmlFor="album-sort">{t('common.sort_order')}</label>
                                    <input
                                        id="album-sort"
                                        name="sort_order"
                                        type="number"
                                        required
                                        min={0}
                                        max={10000}
                                        defaultValue={album?.sort_order ?? 0}
                                    />
                                </div>
                                <AdminCan permission="albums.manage">
                                    <div className="button-row">
                                        <button className="button button-small" disabled={processing}>
                                            {processing ? t('common.saving') : t('common.save_changes')}
                                        </button>
                                        {errors.version && (
                                            <Link href={'/admin/albums/' + album?.id}>{t('albums.refresh')}</Link>
                                        )}
                                    </div>
                                </AdminCan>
                            </fieldset>
                        )}
                    </Form>
                </section>
                {album ? (
                    <>
                        <AdminCan permission="albums.manage">
                            <AlbumUpload albumID={album.id} />
                        </AdminCan>
                        <section className="admin-card">
                            <h2>{t('albums.photos')}</h2>
                            <p className="field-hint">{t('albums.cover_hint')}</p>
                            <div className="admin-photo-grid">
                                {photos?.data?.map((photo) => (
                                    <PhotoCard key={photo.id + ':' + photo.version} albumID={album.id} photo={photo} />
                                ))}
                            </div>
                            {!photos?.data?.length && <p className="admin-empty">{t('albums.no_photos')}</p>}
                            {photos && <Pagination page={photos} />}
                        </section>
                    </>
                ) : (
                    <p className="field-hint">{t('albums.unsaved')}</p>
                )}
            </div>
        </AdminLayout>
    );
}
