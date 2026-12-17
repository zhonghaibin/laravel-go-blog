import { useState } from 'react';
import { t } from '@/i18n';

export default function PhotoImage({
    url,
    alt,
    width,
    height,
    eager = false,
    retryable = false,
}: {
    url: string;
    alt: string;
    width?: number;
    height?: number;
    eager?: boolean;
    retryable?: boolean;
}) {
    const [failedURL, setFailedURL] = useState('');
    const [revision, setRevision] = useState(0);
    return failedURL === url ? (
        <span className="photo-load-error" role="status">
            {t('albums.load_failed')}
            {retryable && (
                <button
                    type="button"
                    className="text-button"
                    onClick={(event) => {
                        event.stopPropagation();
                        event.preventDefault();
                        setFailedURL('');
                        setRevision((value) => value + 1);
                    }}
                >
                    {t('albums.retry')}
                </button>
            )}
        </span>
    ) : (
        <img
            key={url + ':' + revision}
            src={url}
            alt={alt}
            width={width}
            height={height}
            loading={eager ? 'eager' : 'lazy'}
            decoding="async"
            onError={() => setFailedURL(url)}
        />
    );
}
