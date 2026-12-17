import { Link } from '@inertiajs/react';
import { useState } from 'react';
import SiteLayout from '@/layouts/SiteLayout';
import PhotoImage from '@/components/PhotoImage';
import PhotoViewer from '@/components/PhotoViewer';
import Pagination from '@/components/Pagination';
import { t } from '@/i18n';
import type { Album, GalleryPhoto, Paginated } from '@/types/site';

export default function GalleryAlbum({ album, photos }: { album: Album; photos: Paginated<GalleryPhoto> }) {
    const [selectedID, setSelectedID] = useState<number | null>(null);
    const items = photos?.data ?? [];
    const index = items.findIndex((photo) => photo.id === selectedID);
    return (
        <SiteLayout>
            <div className="gallery-page">
                <Link href="/albums" className="back-link">
                    {t('albums.back')}
                </Link>
                <header className="gallery-heading">
                    <h1>{album?.title}</h1>
                    <p className="photo-caption">{album?.description}</p>
                    <small>{t('albums.photo_count', { count: photos?.total ?? 0 })}</small>
                </header>
                <div className="gallery-photos">
                    {items.map((photo) => (
                        <figure key={photo.id}>
                            <button
                                type="button"
                                className="gallery-photo-button"
                                aria-label={t('albums.preview') + ': ' + (photo.title || t('albums.photo_fallback'))}
                                onClick={() => setSelectedID(photo.id)}
                            >
                                <PhotoImage
                                    url={photo.url}
                                    alt={photo.alt_text || photo.title || t('albums.photo_fallback')}
                                    width={photo.width}
                                    height={photo.height}
                                />
                            </button>
                            {(photo.title || photo.caption) && (
                                <figcaption>
                                    {photo.title && <strong>{photo.title}</strong>}
                                    {photo.caption && <p className="photo-caption">{photo.caption}</p>}
                                </figcaption>
                            )}
                        </figure>
                    ))}
                </div>
                {!items.length && <p className="community-empty">{t('albums.no_photos')}</p>}
                {photos && <Pagination page={photos} />}
                {index >= 0 && (
                    <PhotoViewer
                        key={album?.id + ':' + photos?.current_page}
                        photos={items}
                        index={index}
                        onChange={(next) => setSelectedID(items[next]?.id ?? null)}
                        onClose={() => setSelectedID(null)}
                    />
                )}
            </div>
        </SiteLayout>
    );
}
