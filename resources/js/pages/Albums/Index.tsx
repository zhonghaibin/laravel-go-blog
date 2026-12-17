import { Form, Link } from '@inertiajs/react';
import SiteLayout from '@/layouts/SiteLayout';
import AdminFormErrors from '@/components/AdminFormErrors';
import PhotoImage from '@/components/PhotoImage';
import Pagination from '@/components/Pagination';
import { t } from '@/i18n';
import type { Album, Paginated } from '@/types/site';

export default function Gallery({ albums, filters }: { albums: Paginated<Album>; filters: { search: string } }) {
    return (
        <SiteLayout>
            <div className="gallery-page">
                <header className="gallery-heading">
                    <p className="eyebrow">{t('albums.gallery')}</p>
                    <h1>{t('albums.gallery')}</h1>
                    <p>{t('albums.gallery_description')}</p>
                </header>
                <Form action="/albums" method="get" className="admin-filters" key={filters?.search}>
                    {({ errors, processing }) => (
                        <>
                            <AdminFormErrors errors={errors} />
                            <input
                                name="search"
                                maxLength={100}
                                defaultValue={filters?.search ?? ''}
                                aria-label={t('albums.search')}
                                placeholder={t('albums.search')}
                            />
                            <button className="button button-small" disabled={processing}>
                                {t('common.filter')}
                            </button>
                            {filters?.search && <Link href="/albums">{t('common.reset')}</Link>}
                        </>
                    )}
                </Form>
                <div className="gallery-albums">
                    {albums?.data?.map((album) => (
                        <article className="gallery-album" key={album.id}>
                            <Link href={album.url} className="gallery-album-cover" aria-label={album.title}>
                                {album.cover_url ? (
                                    <PhotoImage url={album.cover_url} alt={album.title} />
                                ) : (
                                    <span aria-hidden="true">▧</span>
                                )}
                            </Link>
                            <div>
                                <h2>
                                    <Link href={album.url}>{album.title}</Link>
                                </h2>
                                <p>{album.description}</p>
                                <small>{t('albums.photo_count', { count: album.photos_count ?? 0 })}</small>
                            </div>
                        </article>
                    ))}
                </div>
                {!albums?.data?.length && <p className="community-empty">{t('albums.empty')}</p>}
                {albums && <Pagination page={albums} />}
            </div>
        </SiteLayout>
    );
}
