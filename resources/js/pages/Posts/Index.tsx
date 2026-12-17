import { t } from '@/i18n';
import LikeButton from '@/components/LikeButton';
import { Form, Link, usePage } from '@inertiajs/react';
import SiteLayout from '@/layouts/SiteLayout';
import PostMeta from '@/components/PostMeta';
import HomeCommunity from '@/components/HomeCommunity';
import Pagination from '@/components/Pagination';
import type { Post, HomeSidebar, Paginated, SharedProps } from '@/types/site';

interface Props {
    posts: Paginated<Post>;
    search: string;
    authors: Record<string, string>;
    category: string;
    categories: string[];
    sidebar?: HomeSidebar;
}

export default function Index({ posts, search, authors, category, categories, sidebar }: Props) {
    const { auth, site } = usePage<SharedProps>().props;

    return (
        <SiteLayout>
            <section className="home-intro">
                <div className="intro-copy">
                    <p className="eyebrow">
                        <span className="status-dot" /> {t('home.eyebrow')}
                    </p>
                    <h1>
                        {t('home.hero_lead')}
                        <br />
                        {t('home.hero_emphasis')}
                        <span className="serif-accent">{t('home.hero_end')}</span>
                    </h1>
                    <p className="intro-description">
                        {site?.description ?? t('home.introduction')}
                        <br className="desktop-break" />
                        {t('home.introduction_end')}
                    </p>
                </div>
                <div className="intro-art" aria-hidden="true">
                    <div className="art-orbit" />
                    <div className="art-paper">
                        <span>{t('home.notebook_label')}</span>
                        <div />
                        <div />
                        <div />
                        <i>
                            {t('home.note_lead')}
                            <br />
                            {t('home.note_end')}
                        </i>
                    </div>
                    <span className="art-star">✳</span>
                    <span className="art-caption">{t('home.art_caption')}</span>
                </div>
            </section>
            <div className="content-grid home-feed">
                <section className="posts-section" aria-labelledby="posts-heading">
                    <div className="section-heading">
                        <h2 id="posts-heading">
                            {search ? t('posts.search_results') : t('posts.latest')}
                            <span className="count-badge">{posts.total}</span>
                        </h2>
                        <span className="section-note">
                            {search ? t('posts.search_about', { search: search }) : t('posts.timeline_hint')}
                        </span>
                    </div>
                    <div className="category-filters" aria-label={t('posts.category_filter')}>
                        <Link
                            href={`/?${new URLSearchParams({ search })}`}
                            className={!category ? 'category-chip active' : 'category-chip'}
                        >
                            {t('common.all')}
                        </Link>
                        {categories?.map((name) => (
                            <Link
                                key={name}
                                href={`/?${new URLSearchParams({ category: name, search })}`}
                                className={category === name ? 'category-chip active' : 'category-chip'}
                            >
                                {name}
                            </Link>
                        ))}
                    </div>
                    <Form action="/" method="get" className="search-form">
                        <input type="hidden" name="category" value={category} />
                        <label htmlFor="search" className="sr-only">
                            {t('posts.search_label')}
                        </label>
                        <svg width="18" height="18" viewBox="0 0 24 24" fill="none" aria-hidden="true">
                            <circle cx="10.5" cy="10.5" r="6.5" stroke="currentColor" strokeWidth="1.6" />
                            <path d="m16 16 4 4" stroke="currentColor" strokeWidth="1.6" strokeLinecap="round" />
                        </svg>
                        <input
                            key={search}
                            id="search"
                            name="search"
                            type="search"
                            defaultValue={search}
                            maxLength={100}
                            placeholder={t('posts.search_placeholder')}
                        />
                        <button type="submit">
                            {t('common.search_with_space')}
                            <span aria-hidden="true">↵</span>
                        </button>
                    </Form>
                    {search && (
                        <Link href="/" className="clear-search">
                            {t('posts.clear_search')}
                        </Link>
                    )}
                    <div className="post-list">
                        {posts.data.map((post) => (
                            <article className="post-card" key={post.id}>
                                <div className="post-card-top">
                                    <span className="category-badge">{post.category}</span>
                                    <PostMeta
                                        author={authors[post.user_id] ?? t('common.author')}
                                        authorID={post.user_id}
                                        date={post.published_at ?? post.created_at}
                                        readingMinutes={post.reading_minutes}
                                        body={post.body}
                                    />
                                </div>
                                <h3>
                                    <Link href={`/posts/${post.id}`}>{post.title}</Link>
                                </h3>
                                <p className="post-excerpt">{post.excerpt}</p>
                                <div className="post-card-footer">
                                    <Link href={'/posts/' + post.id} className="read-link">
                                        {t('posts.read_full')}
                                        <span aria-hidden="true">↗</span>
                                    </Link>
                                    <div className="post-card-actions">
                                        <LikeButton
                                            kind="post"
                                            id={post.id}
                                            count={post.likes_count}
                                            liked={post.liked}
                                        />
                                        <Link href={'/posts/' + post.id + '#comments'} className="comment-count">
                                            {t('comments.count', { count: post.comments_count ?? 0 })}
                                        </Link>
                                    </div>
                                </div>
                            </article>
                        ))}
                        {posts.data.length === 0 && (
                            <div className="empty-state">
                                <span className="empty-mark" aria-hidden="true">
                                    ✎
                                </span>
                                <h3>{search ? t('posts.search_empty_title') : t('posts.first_story_title')}</h3>
                                <p>
                                    {search ? t('posts.search_empty_description') : t('posts.first_story_description')}
                                </p>
                                <Link
                                    href={search ? '/' : auth?.user ? '/posts/create' : '/register'}
                                    className="button button-quiet"
                                >
                                    {search ? t('posts.view_all') : t('posts.write_first')}{' '}
                                    <span aria-hidden="true">↗</span>
                                </Link>
                            </div>
                        )}
                    </div>
                    <Pagination page={posts} />
                </section>
                <aside className="home-aside">
                    <div className="about-card">
                        <span className="aside-symbol" aria-hidden="true">
                            ✳
                        </span>
                        <p className="eyebrow">{t('home.about_eyebrow')}</p>
                        <h2>
                            {t('home.about_lead')}
                            <br />
                            {t('home.about_end')}
                        </h2>
                        <p>{t('home.about_description')}</p>
                        <div className="aside-divider" />
                        <span className="handwritten">{t('home.about_wish')}</span>
                    </div>
                    <div className="write-card">
                        <p className="eyebrow">{t('home.write_eyebrow')}</p>
                        <h3>{t('home.write_title')}</h3>
                        <p>
                            {t('home.write_lead')}
                            <br />
                            {t('home.write_end')}
                        </p>
                        <Link href={auth?.user ? '/posts/create' : '/register'} className="read-link">
                            {t('home.start_recording')}
                            <span aria-hidden="true">↗</span>
                        </Link>
                    </div>
                    <HomeCommunity sidebar={sidebar} />
                </aside>
            </div>
        </SiteLayout>
    );
}
