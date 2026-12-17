import { useEffect, useRef } from 'react';
import PhotoImage from '@/components/PhotoImage';
import { t } from '@/i18n';
import type { GalleryPhoto } from '@/types/site';

export default function PhotoViewer({
    photos,
    index,
    onChange,
    onClose,
}: {
    photos: GalleryPhoto[];
    index: number;
    onChange: (index: number) => void;
    onClose: () => void;
}) {
    const dialog = useRef<HTMLDialogElement>(null);
    const photo = photos[index];
    useEffect(() => {
        const element = dialog.current;
        if (!element) return;
        element.showModal();
        const overflow = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        return () => {
            element.close();
            document.body.style.overflow = overflow;
        };
    }, []);
    if (!photo) return null;
    return (
        <dialog
            ref={dialog}
            className="photo-viewer"
            aria-labelledby="photo-viewer-title"
            onCancel={(event) => {
                event.preventDefault();
                onClose();
            }}
            onClick={(event) => {
                if (event.target === event.currentTarget) onClose();
            }}
            onKeyDown={(event) => {
                if (event.key === 'ArrowLeft' && index > 0) {
                    event.preventDefault();
                    onChange(index - 1);
                }
                if (event.key === 'ArrowRight' && index < photos.length - 1) {
                    event.preventDefault();
                    onChange(index + 1);
                }
            }}
        >
            <div className="photo-viewer-content">
                <header>
                    <h2 id="photo-viewer-title">{photo.title || t('albums.photo_fallback')}</h2>
                    <button
                        type="button"
                        className="text-button"
                        onClick={onClose}
                        aria-label={t('albums.close_preview')}
                        autoFocus
                    >
                        ×
                    </button>
                </header>
                <PhotoImage
                    key={photo.id}
                    url={photo.url}
                    alt={photo.alt_text || photo.title || t('albums.photo_fallback')}
                    eager
                    retryable
                />
                {photo.caption && <p className="photo-caption">{photo.caption}</p>}
                <footer>
                    <button
                        type="button"
                        className="text-button"
                        disabled={index === 0}
                        onClick={() => onChange(index - 1)}
                    >
                        {t('albums.previous')}
                    </button>
                    <span>{t('albums.preview_position', { current: index + 1, total: photos.length })}</span>
                    <button
                        type="button"
                        className="text-button"
                        disabled={index === photos.length - 1}
                        onClick={() => onChange(index + 1)}
                    >
                        {t('albums.next')}
                    </button>
                </footer>
            </div>
        </dialog>
    );
}
