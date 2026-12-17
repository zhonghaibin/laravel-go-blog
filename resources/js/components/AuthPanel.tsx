import { t } from '@/i18n';
import type { ReactNode } from 'react';
import { Link } from '@inertiajs/react';
import SiteLayout from '@/layouts/SiteLayout';

export default function AuthPanel({
    title,
    description,
    children,
}: {
    title: string;
    description: string;
    children: ReactNode;
}) {
    return (
        <SiteLayout>
            <div className="auth-grid">
                <section className="auth-intro">
                    <p className="eyebrow">{t('auth.panel_eyebrow')}</p>
                    <h1>
                        {t('auth.panel_heading')}
                        <br />
                        {t('admin_login.heading_emphasis')}
                        <span className="serif-accent">{t('admin_login.heading_end')}</span>
                    </h1>
                    <p>
                        {t('auth.panel_intro')}
                        <br />
                        {t('auth.panel_intro_end')}
                    </p>
                    <span className="auth-decoration" aria-hidden="true">
                        ✳
                    </span>
                </section>
                <section className="auth-card" aria-labelledby="auth-heading">
                    <h2 id="auth-heading">{title}</h2>
                    <p className="auth-subtitle">{description}</p>
                    {children}
                    <p className="auth-switch">
                        <Link href="/login">{t('auth.back_login_arrow')}</Link>
                    </p>
                </section>
            </div>
        </SiteLayout>
    );
}
