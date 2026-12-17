import { t } from '@/i18n';
import { Link } from '@inertiajs/react';
import SiteLayout from '@/layouts/SiteLayout';

interface Props {
    error: { status: number; message: string };
}

const messages: Record<number, { title: string; description: string }> = {
    401: { title: t('errors.unauthenticated_title'), description: t('errors.unauthenticated_description') },
    403: { title: t('errors.forbidden_title'), description: t('errors.forbidden_description') },
    404: { title: t('errors.not_found_title'), description: t('errors.not_found_description') },
    429: { title: t('errors.rate_limit_title'), description: t('errors.rate_limit_description') },
    500: { title: t('errors.server_title'), description: t('errors.server_description') },
};

export default function Error({ error }: Props) {
    const message = messages[error.status] ?? { title: t('errors.fallback_title'), description: error.message };

    return (
        <SiteLayout>
            <section className="error-page">
                <span className="error-code">{error.status}</span>
                <h1>{message.title}</h1>
                <p>{message.description}</p>
                {error.status === 403 && (
                    <div className="auth-help">
                        <Link href="/email/verify">{t('auth.verify_again')}</Link>
                        <Link href="/login">{t('auth.back_login')}</Link>
                    </div>
                )}
                <Link href={error.status === 401 ? '/login' : '/'} className="button">
                    {error.status === 401 ? t('auth.go_login') : t('common.back_home')}{' '}
                    <span aria-hidden="true">↗</span>
                </Link>
            </section>
        </SiteLayout>
    );
}
