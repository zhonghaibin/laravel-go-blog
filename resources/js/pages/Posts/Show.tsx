import { t } from '@/i18n';
import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import SiteLayout from '@/layouts/SiteLayout';
import PostMeta from '@/components/PostMeta';
import Comments from '@/components/Comments';
import LikeButton from '@/components/LikeButton';
import HomeCommunity from '@/components/HomeCommunity';
import type { ArticleHeading, Post, Commenting, HomeSidebar } from '@/types/site';

interface Props {
    post: Post;
    author: string;
    canEdit: boolean;
    contentHTML: string;
    headings: ArticleHeading[];
    related: Post[];
    commenting?: Commenting;
    sidebar?: HomeSidebar;
}

export default function Show({ post, author, canEdit, contentHTML, headings, related, commenting, sidebar }: Props) {
    const [confirmingDelete, setConfirmingDelete] = useState(false);
    const [copyStatus, setCopyStatus] = useState('');
    const copyLink = async () => {
        try {
            await navigator.clipboard.writeText(window.location.href);
            setCopyStatus(t('posts.link_copied'));
        } catch {
            setCopyStatus(t('posts.copy_failed'));
        }
    };
    return (
        <SiteLayout>
            <div className="content-grid article-layout">
                <div className="article-main">
                    <Link href={post.status === 'draft' ? '/manage' : '/'} className="back-link">
                        ← {post.status === 'draft' ? t('posts.back_to_mine') : t('posts.back_to_list')}
                    </Link>
                    <article className="article-detail">
                        <div className="article-labels">
                            <Link href={`/?category=${encodeURIComponent(post.category)}`} className="category-badge">
                                {post.category}
                            </Link>
                            {post.status === 'draft' && (
                                <span className="status-badge draft">{t('posts.private_draft')}</span>
                            )}
                        </div>
                        <h1>{post.title}</h1>
                        <PostMeta
                            author={author}
                            authorID={post.user_id}
                            date={post.published_at ?? post.created_at}
                            body={post.body}
                            readingMinutes={post.reading_minutes}
                        />
                        {post.summary && <p className="article-summary">{post.summary}</p>}
                        {canEdit && (
                            <div className="author-toolbar">
                                <span>{post.status === 'draft' ? t('posts.draft_hint') : t('posts.your_article')}</span>
                                <div className="button-row">
                                    <Link href={`/posts/${post.id}/edit`} className="text-button">
                                        {t('posts.edit_link')}
                                    </Link>
                                    <button
                                        type="button"
                                        className="text-button danger-text"
                                        onClick={() => setConfirmingDelete(true)}
                                    >
                                        {t('common.delete')}
                                    </button>
                                </div>
                            </div>
                        )}
                        {canEdit && confirmingDelete && (
                            <div className="delete-confirmation" role="alert" aria-labelledby="delete-heading">
                                <div>
                                    <strong id="delete-heading">{t('posts.delete_confirm')}</strong>
                                    <p>{t('posts.delete_warning')}</p>
                                </div>
                                <Form action={`/posts/${post.id}`} method="delete">
                                    {({ processing, errors }) => (
                                        <div>
                                            <input type="hidden" name="version" value={post.version} />
                                            <div className="button-row">
                                                <button
                                                    type="button"
                                                    className="button button-quiet"
                                                    disabled={processing}
                                                    onClick={() => setConfirmingDelete(false)}
                                                >
                                                    {t('posts.keep_article')}
                                                </button>
                                                <button
                                                    type="submit"
                                                    className="button button-danger"
                                                    disabled={processing}
                                                >
                                                    {processing ? t('common.deleting') : t('common.confirm_delete')}
                                                </button>
                                            </div>
                                            {errors.version && <p className="field-error">{errors.version}</p>}
                                        </div>
                                    )}
                                </Form>
                            </div>
                        )}
                        {headings.length > 1 && (
                            <details className="article-toc" open>
                                <summary>{t('posts.toc')}</summary>
                                <nav aria-label={t('posts.toc')}>
                                    {headings.map((heading) => (
                                        <a
                                            href={`#${heading.id}`}
                                            key={heading.id}
                                            className={`toc-level-${heading.level}`}
                                        >
                                            {heading.text || t('posts.untitled_section')}
                                        </a>
                                    ))}
                                </nav>
                            </details>
                        )}
                        <div className="article-body rich-content" dangerouslySetInnerHTML={{ __html: contentHTML }} />
                        <div className="article-end">
                            <span />
                            {t('posts.thanks')}
                            <span />
                        </div>
                        {post.status === 'published' && (
                            <div className="article-share">
                                {post.status === 'published' && (
                                    <LikeButton kind="post" id={post.id} count={post.likes_count} liked={post.liked} />
                                )}
                                <button
                                    type="button"
                                    className="button button-quiet button-small"
                                    onClick={() => {
                                        void copyLink();
                                    }}
                                >
                                    {t('posts.copy_link')}
                                </button>
                                <span role="status">{copyStatus}</span>
                            </div>
                        )}
                    </article>
                    {post.status === 'published' && (
                        <Comments
                            key={post.id}
                            postID={post.id}
                            commenting={
                                commenting ?? { enabled: false, requires_verification: true, requires_approval: true }
                            }
                            count={post.comments_count ?? 0}
                        />
                    )}
                    {related.length > 0 && (
                        <section className="related-posts">
                            <div className="section-heading">
                                <h2>{t('posts.continue_reading')}</h2>
                                <span className="section-note">{t('posts.related_hint')}</span>
                            </div>
                            {related.map((article) => (
                                <article key={article.id}>
                                    <h3>
                                        <Link href={`/posts/${article.id}`}>{article.title} ↗</Link>
                                    </h3>
                                    <p>{article.excerpt}</p>
                                </article>
                            ))}
                        </section>
                    )}
                    <Link href="/" className="back-link">
                        {t('posts.read_others')}
                    </Link>
                </div>
                <aside className="home-aside article-aside">
                    <HomeCommunity sidebar={sidebar} />
                </aside>
            </div>
        </SiteLayout>
    );
}
