import { Link } from '@inertiajs/react';
import { useCommunity } from '@/components/CommunityProvider';
import { t } from '@/i18n';
export default function MessageLink() {
    const { unread } = useCommunity();
    return (
        <Link href="/account/messages" className="nav-link">
            {t('messages.title')}
            {unread > 0 && (
                <span className="count-badge" aria-label={t('messages.unread_count', { count: unread })}>
                    {unread > 99 ? '99+' : unread}
                </span>
            )}
        </Link>
    );
}
