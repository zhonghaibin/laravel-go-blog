import { t } from '@/i18n';
import { Link, router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import SiteLayout from '@/layouts/SiteLayout';
import Avatar from '@/components/Avatar';
import MemberActions from '@/components/MemberActions';
import type { Post, Paginated, MemberRelationship } from '@/types/site';

interface Member {
    id: number;
    name: string;
    bio: string;
    avatar_url: string;
    website: string;
    joined_at: string;
}
export default function MemberProfile({
    member,
    stats,
    relationship,
}: {
    member: Member;
    stats: { posts: number; comments: number; following?: number; followers?: number };
    relationship?: MemberRelationship;
}) {
    const [page, setPage] = useState(1);
    const [revision, setRevision] = useState(0);
    const [posts, setPosts] = useState<Paginated<Post> | null>(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');
    useEffect(() => {
        const controller = new AbortController();
        setLoading(true);
        setError('');
        void fetch(`/members/${member.id}/posts?page=${page}`, {
            headers: { Accept: 'application/json' },
            credentials: 'same-origin',
            signal: controller.signal,
        })
            .then(async (response) => {
                if (!response.ok) throw new Error(t('members.load_failed_retry'));
                const data = (await response.json()) as Paginated<Post>;
                if (!controller.signal.aborted) setPosts(data);
            })
            .catch((reason: unknown) => {
                if (!controller.signal.aborted)
                    setError(reason instanceof Error ? reason.message : t('members.load_failed'));
            })
            .finally(() => {
                if (!controller.signal.aborted) setLoading(false);
            });
        return () => controller.abort();
    }, [member.id, page, revision]);
    return (
        <SiteLayout>
            <div className="member-page">
                <Link href="/" className="back-link">
                    {t('common.back_site')}
                </Link>
                <section className="member-banner">
                    <Avatar name={member.name} url={member.avatar_url} large />
                    <div>
                        <p className="eyebrow">{t('members.eyebrow')}</p>
                        <h1>{member.name}</h1>
                        <p className="member-bio">{member.bio || t('members.empty_bio')}</p>
                        <div className="button-row">
                            <MemberActions
                                member={member}
                                relationship={relationship}
                                onChanged={() => router.reload({ only: ['relationship', 'stats'] })}
                            />
                            <span className="field-hint">
                                {t('members.joined', { date: member.joined_at?.slice(0, 10) ?? '' })}
                            </span>
                            {/^https?:\/\//i.test(member.website ?? '') && (
                                <a
                                    href={member.website}
                                    rel="noopener noreferrer nofollow ugc"
                                    target="_blank"
                                    className="text-button"
                                >
                                    {t('common.website_link')}
                                </a>
                            )}
                        </div>
                    </div>
                </section>
                <div className="community-stats">
                    <div>
                        <strong>{stats?.following ?? 0}</strong>
                        <span>{t('social.following_count')}</span>
                    </div>
                    <div>
                        <strong>{stats?.followers ?? 0}</strong>
                        <span>{t('social.followers_count')}</span>
                    </div>
                    <div>
                        <strong>{stats.posts ?? 0}</strong>
                        <span>{t('members.public_posts')}</span>
                    </div>
                    <div>
                        <strong>{stats.comments ?? 0}</strong>
                        <span>{t('members.public_comments')}</span>
                    </div>
                </div>
                <section className="community-card" aria-busy={loading}>
                    <div className="section-heading">
                        <h2>{t('members.published_posts')}</h2>
                    </div>
                    {error && (
                        <div className="form-alert" role="alert">
                            <p>{error}</p>
                            <button
                                type="button"
                                className="text-button"
                                onClick={() => setRevision((value) => value + 1)}
                            >
                                {t('common.reload')}
                            </button>
                        </div>
                    )}
                    {loading ? (
                        <p className="community-note" role="status">
                            {t('members.loading_posts')}
                        </p>
                    ) : (
                        !error && (
                            <>
                                {posts?.data?.map((post) => (
                                    <article className="member-post" key={post.id}>
                                        <span className="category-badge">{post.category}</span>
                                        <h3>
                                            <Link href={`/posts/${post.id}`}>{post.title}</Link>
                                        </h3>
                                        <p>{post.excerpt}</p>
                                        <div className="button-row">
                                            <span className="field-hint">
                                                {(post.published_at ?? post.created_at)?.slice(0, 10)}
                                            </span>
                                            <Link href={`/posts/${post.id}#comments`} className="text-button">
                                                {t('comments.count', { count: post.comments_count ?? 0 })}
                                            </Link>
                                        </div>
                                    </article>
                                ))}
                                {!posts?.data?.length && <p className="community-empty">{t('members.no_posts')}</p>}
                            </>
                        )
                    )}
                    {posts && posts.last_page > 1 && (
                        <nav className="pagination" aria-label={t('members.pagination')}>
                            <button
                                type="button"
                                className="text-button"
                                disabled={loading || page <= 1}
                                onClick={() => setPage((value) => value - 1)}
                            >
                                {t('common.previous_page')}
                            </button>
                            <span>
                                {t('common.page_summary', { current: posts.current_page, total: posts.last_page })}
                            </span>
                            <button
                                type="button"
                                className="text-button"
                                disabled={loading || page >= posts.last_page}
                                onClick={() => setPage((value) => value + 1)}
                            >
                                {t('common.next_page')}
                            </button>
                        </nav>
                    )}
                </section>
            </div>
        </SiteLayout>
    );
}
