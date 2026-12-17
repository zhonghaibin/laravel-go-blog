import { t } from '@/i18n';
import { useState } from 'react';

export default function Avatar({ name, url, large = false }: { name: string; url?: string; large?: boolean }) {
    const [failedURL, setFailedURL] = useState('');
    const safe = typeof url === 'string' && /^https?:\/\//i.test(url);
    return (
        <span className={`member-avatar${large ? ' member-avatar-large' : ''}`} aria-hidden="true">
            {safe && url !== failedURL ? (
                <img
                    src={url}
                    alt=""
                    referrerPolicy="no-referrer"
                    loading="lazy"
                    onError={() => setFailedURL(url ?? '')}
                />
            ) : (
                (name?.trim()?.[0] ?? t('brand.avatar_fallback'))
            )}
        </span>
    );
}
