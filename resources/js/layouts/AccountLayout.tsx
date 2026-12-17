import { t } from '@/i18n';
import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import Avatar from '@/components/Avatar';
import SiteLayout from '@/layouts/SiteLayout';
import type { AccountUser, SharedProps } from '@/types/site';

const sections = [
    {
        href: '/account/connections',
        label: t('social.connections'),
        path: 'M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2M16 3a4 4 0 0 1 0 8M22 21v-2a4 4 0 0 0-3-4M13 7a4 4 0 1 1-8 0 4 4 0 0 1 8 0',
    },
    { href: '/account/messages', label: t('messages.title'), path: 'M3 5h18v14H3zM3 5l9 7 9-7' },
    {
        href: '/account',
        label: t('account.profile'),
        path: 'M20 21v-2a7 7 0 0 0-14 0v2M13 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8',
    },
    { href: '/manage', label: t('common.my_posts'), path: 'M5 3h14v18H5zM8 8h8M8 12h8M8 16h5' },
    {
        href: '/account/comments',
        label: t('account.my_comments'),
        path: 'M21 15a3 3 0 0 1-3 3H8l-5 3V6a3 3 0 0 1 3-3h12a3 3 0 0 1 3 3zM7 8h10M7 12h6',
    },
];

export default function AccountLayout({
    children,
    title = t('account.profile'),
    description = t('account.description'),
    user: accountUser,
    actions,
}: {
    children: ReactNode;
    title?: string;
    description?: string;
    user?: AccountUser;
    actions?: ReactNode;
}) {
    const { url, props } = usePage<SharedProps>();
    const path = url?.split(/[?#]/)?.[0];
    const user = accountUser ?? props.auth?.user;
    return (
        <SiteLayout>
            <div className="account-shell">
                <aside className="account-sidebar">
                    <div className="account-identity">
                        <Avatar name={user?.name ?? t('account.member')} url={user?.avatar_url} large />
                        <strong>{user?.name ?? t('account.member')}</strong>
                        <span>
                            {t('account.member_badge')}
                            {user?.id ? ` #${user.id}` : ''}
                        </span>
                        {user?.id && (
                            <Link href={`/members/${user.id}`} className="account-public-link">
                                {t('account.public_profile_link')}
                            </Link>
                        )}
                    </div>
                    <nav className="account-navigation" aria-label={t('account.navigation_label')}>
                        <p className="account-nav-label">{t('account.my_space')}</p>
                        {sections.map((section) => (
                            <Link
                                key={section.href}
                                href={section.href}
                                aria-current={path === section.href ? 'page' : undefined}
                            >
                                <svg
                                    width="18"
                                    height="18"
                                    viewBox="0 0 24 24"
                                    fill="none"
                                    stroke="currentColor"
                                    strokeWidth="1.5"
                                    strokeLinecap="round"
                                    strokeLinejoin="round"
                                    aria-hidden="true"
                                >
                                    <path d={section.path} />
                                </svg>
                                {section.label}
                            </Link>
                        ))}
                    </nav>
                    <nav className="account-shortcuts" aria-label={t('account.security_shortcuts')}>
                        <p className="account-nav-label">{t('account.settings')}</p>
                        <Link href="/account/privacy">
                            {t('social.privacy')}
                            <span aria-hidden="true">›</span>
                        </Link>
                        <Link href="/account#account-password" preserveState={path === '/account'}>
                            {t('account.change_password_spaced')}
                            <span aria-hidden="true">›</span>
                        </Link>
                        <Link href="/account#account-email" preserveState={path === '/account'}>
                            {t('account.change_email_spaced')}
                            <span aria-hidden="true">›</span>
                        </Link>
                    </nav>
                    <Link href="/" className="account-back-link">
                        {t('common.back_site')}
                    </Link>
                </aside>
                <div className="account-content">
                    <header className="account-page-header">
                        <div>
                            <div className="account-breadcrumb">
                                <Link href="/">{t('common.home')}</Link>
                                <span>/</span>
                                {t('account.center')}
                            </div>
                            <h1>{title}</h1>
                            <p>{description}</p>
                        </div>
                        {actions}
                    </header>
                    {children}
                </div>
            </div>
        </SiteLayout>
    );
}
