import { Link } from '@inertiajs/react';
import Avatar from '@/components/Avatar';
import { locale, t } from '@/i18n';
import type { HomeSidebar } from '@/types/site';

export default function HomeCommunity({ sidebar }: { sidebar?: HomeSidebar | null }) {
    const users = sidebar?.active_users ?? [];
    const posts = sidebar?.popular_posts ?? [];
    const comments = sidebar?.latest_comments ?? [];

    return (
        <>
            {(sidebar?.visibility?.active_users ?? true) && (
                <section className="sidebar-card" aria-labelledby="active-users-heading">
                    <h2 id="active-users-heading">{t('home.active_users')}</h2>
                    <p className="sidebar-card-note">{t('home.active_users_hint')}</p>
                    {users.length ? (
                        <ul className="sidebar-user-list">
                            {users.map((user) => (
                                <li key={user.id}>
                                    <Link href={`/members/${user.id}`} className="sidebar-user">
                                        <Avatar name={user.name} url={user.avatar_url} />
                                        <span className="sidebar-identity">
                                            <strong>{user.name}</strong>
                                            <small>
                                                {t('home.user_activity', {
                                                    posts: user.posts_count,
                                                    comments: user.comments_count,
                                                })}
                                            </small>
                                        </span>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    ) : (
                        <p className="sidebar-empty">{t('home.active_users_empty')}</p>
                    )}
                </section>
            )}
            {(sidebar?.visibility?.popular_posts ?? true) && (
                <section className="sidebar-card" aria-labelledby="popular-posts-heading">
                    <h2 id="popular-posts-heading">{t('home.popular_posts')}</h2>
                    <p className="sidebar-card-note">{t('home.popular_posts_hint')}</p>
                    {posts.length ? (
                        <ol className="sidebar-post-list">
                            {posts.map((post, index) => (
                                <li key={post.id}>
                                    <span className="sidebar-rank" aria-hidden="true">
                                        {index + 1}
                                    </span>
                                    <div>
                                        <Link href={`/posts/${post.id}`} className="sidebar-post-title">
                                            {post.title}
                                        </Link>
                                        <p className="sidebar-item-meta">
                                            {t('home.post_popularity', {
                                                likes: post.likes_count,
                                                comments: post.comments_count,
                                            })}
                                        </p>
                                    </div>
                                </li>
                            ))}
                        </ol>
                    ) : (
                        <p className="sidebar-empty">{t('home.popular_posts_empty')}</p>
                    )}
                </section>
            )}
            {(sidebar?.visibility?.latest_comments ?? true) && (
                <section className="sidebar-card" aria-labelledby="latest-comments-heading">
                    <h2 id="latest-comments-heading">{t('home.latest_comments')}</h2>
                    <p className="sidebar-card-note">{t('home.latest_comments_hint')}</p>
                    {comments.length ? (
                        <ul className="sidebar-comment-list">
                            {comments.map((comment) => (
                                <li key={comment.id}>
                                    <div className="sidebar-comment-meta">
                                        <Link href={`/members/${comment.author_id}`} className="sidebar-comment-author">
                                            <Avatar name={comment.author_name} url={comment.avatar_url} />
                                            <strong>{comment.author_name}</strong>
                                        </Link>
                                        <time dateTime={comment.created_at}>
                                            {new Date(comment.created_at).toLocaleDateString(locale, {
                                                month: 'short',
                                                day: 'numeric',
                                                timeZone: 'Asia/Shanghai',
                                            })}
                                        </time>
                                    </div>
                                    <Link href={`/posts/${comment.post_id}#comments`} className="sidebar-comment-link">
                                        <p className="sidebar-comment-excerpt">{comment.excerpt}</p>
                                        <span className="sidebar-comment-context">
                                            {t('home.comment_on', { title: comment.post_title })}
                                        </span>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    ) : (
                        <p className="sidebar-empty">{t('home.latest_comments_empty')}</p>
                    )}
                </section>
            )}
        </>
    );
}
