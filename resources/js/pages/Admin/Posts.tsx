import { t } from '@/i18n';
import AdminCan from '@/components/AdminCan';
import { Form, Link } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import Pagination from '@/components/Pagination';
import type { Post, Category, Paginated } from '@/types/site';

interface Props {
    posts: Paginated<Post>;
    search: string;
    statusFilter: string;
    category: string;
    categoryOptions: Category[];
    authors: Record<string, string>;
    stats: Record<string, number>;
}
export default function Posts({ posts, search, statusFilter, category, categoryOptions, authors, stats }: Props) {
    return (
        <AdminLayout
            title={t('admin.posts')}
            description={t('admin_posts.description')}
            actions={
                <AdminCan permission="posts.manage">
                    <Link className="button" href="/admin/posts/create">
                        {t('admin_posts.create_link')}
                    </Link>
                </AdminCan>
            }
        >
            <section className="admin-card">
                <div className="admin-tabs">
                    {[
                        ['', t('common.all'), stats.all],
                        ['published', t('common.published'), stats.published],
                        ['draft', t('common.draft'), stats.draft],
                    ].map(([status, label, count]) => (
                        <Link
                            key={status}
                            href={`/admin/posts?${new URLSearchParams({ search, category, status: String(status) })}`}
                            className={statusFilter === status ? 'active' : ''}
                        >
                            {label}
                            <span>{count ?? 0}</span>
                        </Link>
                    ))}
                </div>
                <Form action="/admin/posts" method="get" className="admin-filters">
                    <input type="hidden" name="status" value={statusFilter} />
                    <input
                        name="search"
                        aria-label={t('admin_posts.search_label')}
                        placeholder={t('admin_posts.search_placeholder')}
                        defaultValue={search}
                        maxLength={100}
                        key={search}
                    />
                    <select
                        name="category"
                        aria-label={t('admin_posts.category_filter')}
                        defaultValue={category}
                        key={category}
                    >
                        <option value="">{t('common.all_categories')}</option>
                        {categoryOptions?.map((item) => (
                            <option key={item.id} value={item.name}>
                                {item.name}
                            </option>
                        ))}
                    </select>
                    <button className="button button-small">{t('common.filter')}</button>
                    <Link href="/admin/posts" className="admin-text-link">
                        {t('common.reset')}
                    </Link>
                </Form>
                <div className="admin-table-wrap">
                    <table className="admin-table">
                        <thead>
                            <tr>
                                <th>{t('common.article')}</th>
                                <th>{t('admin_posts.author_category')}</th>
                                <th>{t('common.status')}</th>
                                <th>{t('common.updated_date')}</th>
                                <th>{t('common.actions')}</th>
                            </tr>
                        </thead>
                        <tbody>
                            {posts.data?.map((post) => (
                                <tr key={`${post.id}:${post.version}`}>
                                    <td>
                                        <Link href={`/posts/${post.id}`} className="admin-post-title">
                                            {post.title}
                                        </Link>
                                        <small>
                                            {post.seo_noindex
                                                ? t('admin_posts.noindex')
                                                : post.seo_title
                                                  ? t('admin_posts.custom_seo')
                                                  : t('admin_posts.default_seo')}
                                        </small>
                                    </td>
                                    <td>
                                        {authors[post.user_id] ?? t('common.author')}
                                        <small>{post.category}</small>
                                    </td>
                                    <td>
                                        <span className={`status-badge ${post.status}`}>
                                            {post.status === 'published' ? t('common.published') : t('common.draft')}
                                        </span>
                                    </td>
                                    <td className="admin-nowrap">{post.updated_at?.slice(0, 10)}</td>
                                    <td>
                                        <div className="button-row">
                                            <AdminCan permission="posts.manage">
                                                <Link href={`/admin/posts/${post.id}/edit`} className="admin-text-link">
                                                    {t('common.edit')}
                                                </Link>
                                            </AdminCan>
                                            <Link href={`/posts/${post.id}`} className="admin-text-link">
                                                {t('common.view')}
                                            </Link>
                                            <AdminCan permission="posts.manage">
                                                <Form
                                                    action={`/admin/posts/${post.id}`}
                                                    method="delete"
                                                    onBefore={() =>
                                                        window.confirm(
                                                            t('admin_posts.delete_confirm', { title: post.title }),
                                                        )
                                                    }
                                                >
                                                    {({ processing, errors }) => (
                                                        <>
                                                            <input type="hidden" name="version" value={post.version} />
                                                            <button className="admin-danger" disabled={processing}>
                                                                {t('common.delete')}
                                                            </button>
                                                            {errors.version && (
                                                                <p className="field-error" role="alert">
                                                                    {errors.version}
                                                                </p>
                                                            )}
                                                        </>
                                                    )}
                                                </Form>
                                            </AdminCan>
                                        </div>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
                {!posts.data?.length && (
                    <div className="admin-empty">
                        <span>▤</span>
                        <h3>{t('admin_posts.no_results')}</h3>
                        <p>{t('admin_posts.no_results_hint')}</p>
                    </div>
                )}
                <Pagination page={posts} />
            </section>
        </AdminLayout>
    );
}
