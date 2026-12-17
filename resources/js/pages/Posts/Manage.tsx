import { locale, t } from '@/i18n';
import { Form, Link } from '@inertiajs/react';
import AccountLayout from '@/layouts/AccountLayout';
import Pagination from '@/components/Pagination';
import type { Post, Paginated } from '@/types/site';

interface Props {
    posts: Paginated<Post>;
    search: string;
    statusFilter: string;
    stats: { all: number; draft: number; published: number };
}

export default function Manage({ posts, search, statusFilter, stats }: Props) {
    const filters = [
        { value: '', label: t('common.all_posts'), count: stats.all },
        { value: 'published', label: t('common.published'), count: stats.published },
        { value: 'draft', label: t('posts.drafts'), count: stats.draft },
    ];
    return (
        <AccountLayout
            title={t('common.my_posts')}
            description={t('posts.manage_description')}
            actions={
                <Link href="/posts/create" className="button button-small">
                    {t('posts.write_article')}
                </Link>
            }
        >
            <section className="account-panel account-articles">
                <div className="manage-tabs" aria-label={t('posts.status_filter')}>
                    {filters.map((filter) => (
                        <Link
                            key={filter.value}
                            href={`/manage?${new URLSearchParams({ status: filter.value, search })}`}
                            className={statusFilter === filter.value ? 'manage-tab active' : 'manage-tab'}
                            aria-current={statusFilter === filter.value ? 'page' : undefined}
                        >
                            {filter.label}
                            <span>{filter.count}</span>
                        </Link>
                    ))}
                </div>
                <Form action="/manage" method="get" className="search-form">
                    <input type="hidden" name="status" value={statusFilter} />
                    <label className="sr-only" htmlFor="manage-search">
                        {t('posts.search_mine_label')}
                    </label>
                    <input
                        key={search}
                        id="manage-search"
                        name="search"
                        type="search"
                        defaultValue={search}
                        maxLength={100}
                        placeholder={t('posts.search_mine_placeholder')}
                    />
                    <button type="submit">{t('common.search_enter')}</button>
                    {search && (
                        <Link href={`/manage?status=${statusFilter}`} className="text-button">
                            {t('common.clear')}
                        </Link>
                    )}
                </Form>
                <div className="manage-list">
                    {posts.data.map((post) => (
                        <article className="manage-row" key={post.id}>
                            <div className="manage-row-main">
                                <div className="article-labels">
                                    <span className={`status-badge ${post.status}`}>
                                        {post.status === 'draft' ? t('common.draft') : t('common.published')}
                                    </span>
                                    <span className="category-badge">{post.category}</span>
                                </div>
                                <h2>
                                    <Link href={`/posts/${post.id}/edit`}>{post.title}</Link>
                                </h2>
                                <p>{post.excerpt}</p>
                                <span className="manage-date">
                                    {t('posts.updated_at')}{' '}
                                    {new Date(post.updated_at).toLocaleDateString(locale, {
                                        timeZone: 'Asia/Shanghai',
                                    })}{' '}
                                    {t('posts.version', { version: post.version })}
                                </span>
                            </div>
                            <div className="button-row">
                                <Link href={`/posts/${post.id}`} className="text-button">
                                    {post.status === 'draft' ? t('common.preview') : t('common.view')}
                                </Link>
                                <Link href={`/posts/${post.id}/edit`} className="button button-quiet button-small">
                                    {t('posts.continue_editing')}
                                </Link>
                            </div>
                        </article>
                    ))}
                </div>
                {posts.data.length === 0 && (
                    <div className="empty-state">
                        <span className="empty-mark" aria-hidden="true">
                            ✎
                        </span>
                        <h2>
                            {search
                                ? t('posts.no_matches')
                                : statusFilter === 'draft'
                                  ? t('posts.no_drafts')
                                  : t('posts.start_first')}
                        </h2>
                        <p>{search ? t('posts.search_empty_hint') : t('posts.draft_empty_hint')}</p>
                        <Link href="/posts/create" className="button button-quiet">
                            {t('posts.start_writing')}
                        </Link>
                    </div>
                )}
                <Pagination page={posts} />
                <p className="manage-note">{t('posts.visibility_hint')}</p>
            </section>
        </AccountLayout>
    );
}
