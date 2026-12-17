import { t } from '@/i18n';
import AdminCan from '@/components/AdminCan';
import { Link } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import type { Post } from '@/types/site';

export default function Dashboard({ stats, recent }: { stats: Record<string, number>; recent: Post[] }) {
    return (
        <AdminLayout
            title={t('admin.dashboard')}
            description={t('dashboard.description')}
            actions={
                <AdminCan permission="posts.manage">
                    <Link href="/admin/posts/create" className="button">
                        {t('admin_posts.create_link')}
                    </Link>
                </AdminCan>
            }
        >
            <section className="admin-stats" aria-label={t('dashboard.statistics_label')}>
                {(
                    [
                        ['all', t('common.all_posts'), t('dashboard.all_posts_hint')],
                        ['published', t('common.published'), t('dashboard.published_hint')],
                        ['draft', t('common.draft'), t('dashboard.draft_hint')],
                        ['users', t('users.site_users'), t('dashboard.users_hint')],
                    ] as const
                ).map(([key, label, hint]) => (
                    <div className="admin-stat" key={key}>
                        <p>{label}</p>
                        <strong>{stats[key] ?? 0}</strong>
                        <small>{hint}</small>
                    </div>
                ))}
            </section>
            <div className="admin-dashboard-grid">
                <section className="admin-card">
                    <div className="admin-card-heading">
                        <h2>{t('dashboard.recent_updates')}</h2>
                        <AdminCan permission="posts.view">
                            <Link href="/admin/posts" className="admin-text-link">
                                {t('dashboard.all_posts_link')}
                            </Link>
                        </AdminCan>
                    </div>
                    {recent.length ? (
                        recent.map((post) => (
                            <AdminCan key={post.id} permission="posts.view">
                                <Link className="admin-recent-row" href={`/posts/${post.id}`}>
                                    <div>
                                        <strong>{post.title}</strong>
                                        <small>
                                            {post.category} · {post.updated_at?.slice(0, 10)}
                                        </small>
                                    </div>
                                    <span className={`status-badge ${post.status}`}>
                                        {post.status === 'published' ? t('common.published') : t('common.draft')}
                                    </span>
                                </Link>
                            </AdminCan>
                        ))
                    ) : (
                        <div className="admin-empty">
                            <span>✎</span>
                            <h3>{t('dashboard.first_post')}</h3>
                            <p>{t('dashboard.first_post_hint')}</p>
                            <AdminCan permission="posts.manage">
                                <Link href="/admin/posts/create" className="button">
                                    {t('posts.write')}
                                </Link>
                            </AdminCan>
                        </div>
                    )}
                </section>
                <div className="admin-stack">
                    <section className="admin-card admin-quicklinks">
                        <h2>{t('dashboard.site_management')}</h2>
                        <AdminCan permission="comments.view">
                            <Link href="/admin/comments?status=pending">
                                <span>
                                    {t('dashboard.moderation')}
                                    <small>
                                        {t('dashboard.comment_summary', {
                                            pending: stats.comments_pending ?? 0,
                                            approved: stats.comments_approved ?? 0,
                                            rejected: stats.comments_rejected ?? 0,
                                        })}
                                    </small>
                                </span>
                                ↗
                            </Link>
                        </AdminCan>
                        <AdminCan permission="categories.view">
                            <Link href="/admin/categories">
                                <span>
                                    {t('admin.categories')}
                                    <small>{t('dashboard.category_count', { count: stats.categories ?? 0 })}</small>
                                </span>
                                ↗
                            </Link>
                        </AdminCan>
                        <AdminCan permission="navigation.view">
                            <Link href="/admin/navigation">
                                <span>
                                    {t('admin.navigation')}
                                    <small>
                                        {t('dashboard.navigation_count', { count: stats.navigation_items ?? 0 })}
                                    </small>
                                </span>
                                ↗
                            </Link>
                        </AdminCan>
                        <AdminCan permission="settings.view">
                            <Link href="/admin/settings">
                                <span>
                                    {t('dashboard.seo')}
                                    <small>{t('dashboard.seo_hint')}</small>
                                </span>
                                ↗
                            </Link>
                        </AdminCan>
                    </section>
                    <section className="admin-card admin-note">
                        <p className="eyebrow">{t('dashboard.eyebrow')}</p>
                        <h2>
                            {t('dashboard.writing_lead')}
                            <br />
                            {t('dashboard.writing_end')}
                        </h2>
                        <p>{t('dashboard.publish_hint')}</p>
                    </section>
                </div>
            </div>
        </AdminLayout>
    );
}
