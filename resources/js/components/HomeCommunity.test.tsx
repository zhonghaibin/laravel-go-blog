// @vitest-environment node
import { describe, expect, it, vi } from 'vite-plus/test';
import type { ReactNode } from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import HomeCommunity from '@/components/HomeCommunity';
import Index from '@/pages/Posts/Index';
import Show from '@/pages/Posts/Show';
import type { Post, HomeSidebar } from '@/types/site';

vi.mock('@inertiajs/react', () => ({
    usePage: () => ({ props: { auth: { user: null } } }),
    Link: ({ href, children, className }: { href: string; children: ReactNode; className?: string }) => (
        <a href={href} className={className}>
            {children}
        </a>
    ),
    Form: ({ children, action }: { children: ReactNode; action: string }) => <form action={action}>{children}</form>,
}));
vi.mock('@/layouts/SiteLayout', () => ({
    default: ({ children }: { children: ReactNode }) => <main>{children}</main>,
}));

function sidebar(): HomeSidebar {
    return {
        active_users: [
            { id: 9, name: '活跃读者', avatar_url: '', posts_count: 0, comments_count: 3, activity_count: 3 },
        ],
        popular_posts: [{ id: 8, title: '受欢迎的文章', likes_count: 12, comments_count: 4 }],
        latest_comments: [
            {
                id: 77,
                post_id: 8,
                post_title: '受欢迎的文章',
                author_id: 9,
                author_name: '活跃读者',
                avatar_url: '',
                excerpt: '这篇文章很有帮助。',
                created_at: '2026-12-16T18:00:00Z',
            },
        ],
    };
}

describe('首页社区侧栏', () => {
    it('显示三个榜单、统计说明及对应用户和文章链接', () => {
        const markup = renderToStaticMarkup(<HomeCommunity sidebar={sidebar()} />);
        expect(markup).toContain('活跃用户');
        expect(markup).toContain('近 30 天发文与公开评论');
        expect(markup).toContain('热门文章');
        expect(markup).toContain('最新评论');
        expect(markup).toContain('href="/members/9"');
        expect(markup).toContain('0 篇文章 · 3 条评论');
        expect(markup).toContain('href="/posts/8"');
        expect(markup).toContain('12 次点赞 · 4 条评论');
        expect(markup).toContain('href="/posts/8#comments"');
        expect(markup).toContain('评论于《受欢迎的文章》');
        expect(markup).toContain('12月17日');
    });

    it('无数据和旧页面未传入侧栏时显示独立空状态', () => {
        for (const value of [undefined, null, { active_users: [], popular_posts: [], latest_comments: [] }]) {
            const markup = renderToStaticMarkup(<HomeCommunity sidebar={value} />);
            expect(markup).toContain('还没有近期活跃的用户');
            expect(markup).toContain('还没有公开文章');
            expect(markup).toContain('还没有公开评论');
            expect(markup).not.toContain('<ul');
            expect(markup).not.toContain('<ol');
        }
    });

    it('用户名称、文章标题和评论摘要均以纯文本展示', () => {
        const value = sidebar();
        value.active_users[0].name = '<script>user</script>';
        value.popular_posts[0].title = '<script>post</script>';
        value.latest_comments[0].excerpt = '<img src=x onerror=alert(1)>';
        const markup = renderToStaticMarkup(<HomeCommunity sidebar={value} />);
        expect(markup).not.toContain('<script>');
        expect(markup).not.toContain('<img');
        expect(markup).toContain('&lt;script&gt;user&lt;/script&gt;');
        expect(markup).toContain('&lt;script&gt;post&lt;/script&gt;');
        expect(markup).toContain('&lt;img src=x onerror=alert(1)&gt;');
    });

    it('在首页右侧区域挂载榜单，主文章列表保留空状态', () => {
        const markup = renderToStaticMarkup(
            <Index
                posts={{ data: [], total: 0, current_page: 1, last_page: 1, prev_page_url: null, next_page_url: null }}
                search=""
                authors={{}}
                category=""
                categories={[]}
                sidebar={sidebar()}
            />,
        );
        const aside = markup.slice(markup.indexOf('<aside'), markup.indexOf('</aside>'));
        expect(aside).toContain('active-users-heading');
        expect(aside).toContain('popular-posts-heading');
        expect(aside).toContain('latest-comments-heading');
        expect(markup).toContain('posts-section');
        expect(markup).toContain('empty-state');
    });
});

function article(status: Post['status']): Post {
    return {
        id: 3,
        user_id: 9,
        title: '内容页文章',
        body: '完整正文',
        body_format: 'plain',
        summary: '文章摘要',
        category: '随笔',
        status,
        published_at: null,
        excerpt: '完整正文',
        reading_minutes: 1,
        seo_title: '',
        seo_description: '',
        seo_noindex: false,
        version: 1,
        created_at: '2026-12-17T00:00:00Z',
        updated_at: '2026-12-17T00:00:00Z',
    };
}

describe('内容页社区侧栏', () => {
    it('正文、目录、评论区、相关文章及侧栏同时展示', () => {
        const markup = renderToStaticMarkup(
            <Show
                post={article('published')}
                author="作者"
                canEdit={false}
                contentHTML="<h2 id='section-one'>正文标题</h2><p>完整正文</p>"
                headings={[
                    { id: 'section-one', text: '正文标题', level: 2 },
                    { id: 'section-two', text: '第二节', level: 2 },
                ]}
                related={[{ ...article('published'), id: 4, title: '相关文章' }]}
                commenting={{ enabled: true, requires_approval: true, requires_verification: true }}
                sidebar={sidebar()}
            />,
        );
        const aside = markup.slice(markup.indexOf('<aside'), markup.indexOf('</aside>'));
        expect(markup).toContain('content-grid article-layout');
        expect(markup).toContain('article-main');
        expect(markup).toContain('<h1>内容页文章</h1>');
        expect(markup).toContain('完整正文');
        expect(markup).toContain('href="#section-one"');
        expect(markup).toContain('id="comments"');
        expect(markup).toContain('href="/posts/4"');
        expect(aside).toContain('active-users-heading');
        expect(aside).toContain('popular-posts-heading');
        expect(aside).toContain('latest-comments-heading');
        expect(aside).toContain('href="/posts/8#comments"');
    });

    it('草稿预览保留作者操作并兼容未传入侧栏的数据', () => {
        const markup = renderToStaticMarkup(
            <Show
                post={article('draft')}
                author="作者"
                canEdit
                contentHTML="<p>草稿正文</p>"
                headings={[]}
                related={[]}
            />,
        );
        expect(markup).toContain('草稿正文');
        expect(markup).toContain('href="/posts/3/edit"');
        expect(markup).toContain('未发布草稿');
        expect(markup).not.toContain('id="comments"');
        expect(markup).toContain('还没有近期活跃的用户');
        expect(markup).toContain('还没有公开文章');
        expect(markup).toContain('还没有公开评论');
    });
});

describe('侧栏模块显示设置', () => {
    it.each(Array.from({ length: 8 }, (_, mask) => mask))('首页和内容页支持独立开关组合 %i', (mask) => {
        const visibility = {
            active_users: Boolean(mask & 1),
            popular_posts: Boolean(mask & 2),
            latest_comments: Boolean(mask & 4),
        };
        for (const data of [sidebar(), { active_users: [], popular_posts: [], latest_comments: [] }]) {
            const value: HomeSidebar = { ...data, visibility };
            const community = renderToStaticMarkup(<HomeCommunity sidebar={value} />);
            const home = renderToStaticMarkup(
                <Index
                    posts={{
                        data: [],
                        total: 0,
                        current_page: 1,
                        last_page: 1,
                        prev_page_url: null,
                        next_page_url: null,
                    }}
                    search=""
                    authors={{}}
                    category=""
                    categories={[]}
                    sidebar={value}
                />,
            );
            const show = renderToStaticMarkup(
                <Show
                    post={article('published')}
                    author="作者"
                    canEdit={false}
                    contentHTML="<p>正文保留</p>"
                    headings={[]}
                    related={[]}
                    sidebar={value}
                />,
            );
            for (const markup of [community, home, show]) {
                expect(markup.includes('aria-labelledby="active-users-heading"')).toBe(visibility.active_users);
                expect(markup.includes('aria-labelledby="popular-posts-heading"')).toBe(visibility.popular_posts);
                expect(markup.includes('aria-labelledby="latest-comments-heading"')).toBe(visibility.latest_comments);
            }
            expect(home).toContain('write-card');
            expect(show).toContain('正文保留');
            if (visibility.active_users) {
                expect(home.indexOf('write-card')).toBeLessThan(home.indexOf('active-users-heading'));
            }
            if (mask === 0) {
                expect(community).toBe('');
            }
        }
    });

    it('只缺少部分可见状态时默认显示，显式关闭的模块保持隐藏', () => {
        const markup = renderToStaticMarkup(
            <HomeCommunity sidebar={{ ...sidebar(), visibility: { active_users: false } }} />,
        );
        expect(markup).not.toContain('active-users-heading');
        expect(markup).toContain('popular-posts-heading');
        expect(markup).toContain('latest-comments-heading');
    });
});
