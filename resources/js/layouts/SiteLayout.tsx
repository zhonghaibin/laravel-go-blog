import { t } from '@/i18n';
import CommunityProvider from '@/components/CommunityProvider';
import MessageLink from '@/components/MessageLink';
import { Form, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import type { NavigationItem, SharedProps } from '@/types/site';

function NavigationLink({ item }: { item: NavigationItem }) {
    const href = item.href || item.url;
    if (item.open_in_new_tab || !href.startsWith('/') || /\.(xml|txt)(\?|$)/.test(href)) {
        return (
            <a
                href={href}
                target={item.open_in_new_tab ? '_blank' : undefined}
                rel={item.rel || undefined}
                className="nav-link"
            >
                {item.label}
                {item.open_in_new_tab && ' ↗'}
            </a>
        );
    }
    return (
        <Link href={href} className="nav-link">
            {item.label}
        </Link>
    );
}

function NavigationBranch({ item }: { item: NavigationItem }) {
    if (!item.children?.length) return <NavigationLink item={item} />;
    return (
        <details className="nav-dropdown">
            <summary className="nav-link">
                {item.label}
                <span aria-hidden="true">⌄</span>
            </summary>
            <div className="nav-dropdown-menu">
                <NavigationLink item={item} />
                {item.children.map((child) => (
                    <NavigationLink key={child.id} item={child} />
                ))}
            </div>
        </details>
    );
}

export default function SiteLayout({ children }: { children: ReactNode }) {
    const { auth, status, site, navigation } = usePage<SharedProps>().props;
    const user = auth?.user;
    const name = site?.name ?? t('brand.default_name');
    return (
        <CommunityProvider>
            <div className="site-page">
                <header className="site-header">
                    <div className="site-header-inner">
                        <Link href="/" className="brand" aria-label={t('brand.home_label', { name: name })}>
                            <span className="brand-mark" aria-hidden="true">
                                {name?.[0] ?? t('brand.monogram')}
                            </span>
                            <span className="brand-copy">
                                <strong>{name}</strong>
                                <span>{t('brand.tagline')}</span>
                            </span>
                        </Link>
                        <nav className="site-nav" aria-label={t('navigation.main_label')}>
                            <div className="site-nav-links">
                                {navigation ? (
                                    navigation
                                        .filter((item) => item.position === 'header')
                                        .map((item) => <NavigationBranch key={item.id} item={item} />)
                                ) : (
                                    <Link href="/" className="nav-link">
                                        {t('navigation.all_posts')}
                                    </Link>
                                )}
                            </div>
                            <div className="site-nav-actions">
                                {user ? (
                                    <>
                                        {(user.is_admin || user.can_access_admin) && (
                                            <Link href={user.admin_url ?? '/admin'} className="nav-link">
                                                {t('navigation.admin_dashboard')}
                                            </Link>
                                        )}
                                        <Link href="/manage" className="nav-link">
                                            {t('common.my_posts')}
                                        </Link>
                                        <MessageLink />
                                        <Link href="/account" className="nav-link" title={user.name}>
                                            {t('account.center')}
                                        </Link>
                                        <Form action="/logout" method="post">
                                            {({ processing }) => (
                                                <button className="nav-link" type="submit" disabled={processing}>
                                                    {t('auth.logout')}
                                                </button>
                                            )}
                                        </Form>
                                        <Link
                                            href={
                                                user.is_admin || user.admin_permissions?.includes('posts.manage')
                                                    ? '/admin/posts/create'
                                                    : '/posts/create'
                                            }
                                            className="button button-small"
                                        >
                                            {t('navigation.write_post')}
                                        </Link>
                                    </>
                                ) : (
                                    <>
                                        <Link href="/login" className="nav-link">
                                            {t('auth.login')}
                                        </Link>
                                        {site?.registration_open !== false && (
                                            <Link href="/register" className="button button-small">
                                                {t('navigation.start_recording')}
                                            </Link>
                                        )}
                                    </>
                                )}
                            </div>
                        </nav>
                    </div>
                </header>
                <div className="site-shell">
                    <main className="site-main">
                        {typeof status === 'string' && status && (
                            <div className="notice" role="status">
                                {status}
                            </div>
                        )}
                        {children}
                    </main>
                    <footer className="site-footer">
                        <Link href="/" className="footer-brand">
                            {name}
                            <span> / </span>
                            {site?.footer_text ?? t('brand.default_footer')}
                        </Link>
                        <div className="button-row">
                            {navigation ? (
                                navigation
                                    .filter((item) => item.position === 'footer')
                                    .map((item) => <NavigationBranch key={item.id} item={item} />)
                            ) : (
                                <a href="/feed.xml" className="nav-link">
                                    {t('navigation.rss')}
                                </a>
                            )}
                            <Link href="/admin/login" className="nav-link">
                                {t('navigation.admin_login')}
                            </Link>
                        </div>
                    </footer>
                </div>
            </div>
        </CommunityProvider>
    );
}
