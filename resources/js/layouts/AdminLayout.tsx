import { t } from '@/i18n';
import { canAdmin } from '@/components/AdminCan';
import { Form, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import type { ReactNode } from 'react';
import type { SharedProps } from '@/types/site';

const sections = [
    ['/admin', '◫', t('admin.dashboard'), 'dashboard.view'],
    ['/admin/posts', '▤', t('admin.posts'), 'posts.view'],
    ['/admin/pages', '▣', t('pages.title'), 'pages.view'],
    ['/admin/albums', '▧', t('albums.title'), 'albums.view'],
    ['/admin/crawlers', '⇩', t('crawlers.title'), 'crawlers.view'],
    ['/admin/visits', '◉', t('visits.title'), 'visits.view'],
    ['/admin/settings/mail', '✉', t('mail.title'), 'settings.manage'],
    ['/admin/comments', '☷', t('admin.comments'), 'comments.view'],
    ['/admin/categories', '▦', t('admin.categories'), 'categories.view'],
    ['/admin/navigation', '⇄', t('admin.navigation'), 'navigation.view'],
    ['/admin/settings', '⚙', t('admin.settings'), 'settings.view'],
    ['/admin/users', '♙', t('admin.users'), 'users.view'],
    ['/admin/groups', '♧', t('access.title'), 'access.manage'],
    ['/admin/account', '◇', t('account.security')],
];

export default function AdminLayout({
    title,
    description,
    children,
    actions,
}: {
    title: string;
    description?: string;
    children: ReactNode;
    actions?: ReactNode;
}) {
    const { url, props } = usePage<SharedProps>();
    const [open, setOpen] = useState(false);
    const path = url.split('?')[0];
    return (
        <div className="admin-shell">
            <aside className={`admin-sidebar ${open ? 'is-open' : ''}`}>
                <Link href={props.auth?.user?.admin_url ?? '/admin'} className="admin-brand">
                    <span>{t('brand.monogram')}</span>
                    <div>
                        <strong>{t('admin.brand')}</strong>
                        <small>{t('admin.studio')}</small>
                    </div>
                </Link>
                <p className="admin-nav-label">{t('admin.workspace')}</p>
                <nav aria-label={t('admin.navigation_label')}>
                    {sections
                        .filter(([, , , permission]) => !permission || canAdmin(props.auth?.user, permission))
                        .map(([href, icon, label]) => (
                            <Link
                                key={href}
                                href={href}
                                onClick={() => setOpen(false)}
                                className={`admin-nav-item ${(href === '/admin' || href === '/admin/settings' ? path === href : path === href || path?.startsWith(href + '/')) ? 'active' : ''}`}
                                aria-current={
                                    (
                                        href === '/admin' || href === '/admin/settings'
                                            ? path === href
                                            : path === href || path?.startsWith(href + '/')
                                    )
                                        ? 'page'
                                        : undefined
                                }
                            >
                                <span aria-hidden="true">{icon}</span>
                                {label}
                            </Link>
                        ))}
                </nav>
                <div className="admin-sidebar-bottom">
                    <span className="status-dot" />
                    {t('admin.motto')}
                </div>
            </aside>
            {open && (
                <button
                    className="admin-overlay"
                    aria-label={t('admin.close_navigation')}
                    onClick={() => setOpen(false)}
                />
            )}
            <div className="admin-workspace">
                <header className="admin-topbar">
                    <button
                        className="admin-menu-toggle"
                        aria-label={t('admin.toggle_navigation')}
                        aria-expanded={open}
                        onClick={() => setOpen(!open)}
                    >
                        ☰
                    </button>
                    <span className="admin-breadcrumb">
                        {t('admin.workspace_spaced')}
                        <span>/</span> {title}
                    </span>
                    <div className="button-row">
                        <Link href="/" className="admin-text-link">
                            {t('admin.visit_site')}
                        </Link>
                        <span className="admin-current-user">
                            {props.auth?.user?.name ?? t('common.administrator')}
                        </span>
                        <Form action="/admin/logout" method="post">
                            {({ processing }) => (
                                <button type="submit" className="admin-text-link" disabled={processing}>
                                    {t('auth.logout')}
                                </button>
                            )}
                        </Form>
                    </div>
                </header>
                <main className="admin-main">
                    <div className="admin-heading">
                        <div>
                            <p className="eyebrow">{t('admin.eyebrow')}</p>
                            <h1>{title}</h1>
                            {description && <p>{description}</p>}
                        </div>
                        {actions}
                    </div>
                    {typeof props.status === 'string' && props.status && (
                        <div className="notice" role="status">
                            {props.status}
                        </div>
                    )}
                    {children}
                </main>
                <footer className="admin-footer">
                    {props.site?.name ?? t('brand.default_name')} <span>{t('admin.footer')}</span>
                </footer>
            </div>
        </div>
    );
}
