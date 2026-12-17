// @vitest-environment jsdom
import { act } from 'react';
import type { ReactNode } from 'react';
import { createRoot } from 'react-dom/client';
import type { Root } from 'react-dom/client';
import { beforeEach, afterEach, describe, expect, it, vi } from 'vite-plus/test';
import { router } from '@inertiajs/react';
import Crawlers from '@/pages/Admin/Crawlers';
import CrawlerEditor from '@/pages/Admin/CrawlerEditor';
import CrawlerRun from '@/pages/Admin/CrawlerRun';
import CrawledArticles from '@/pages/Admin/CrawledArticles';
import CrawledArticle from '@/pages/Admin/CrawledArticle';
import { t } from '@/i18n';
import type { CrawlerSource, CrawlRun, CrawledArticle as Article, SharedProps, Paginated } from '@/types/site';
const state = vi.hoisted(() => ({ props: {} as SharedProps, start: vi.fn(), stop: vi.fn() }));
vi.mock('@inertiajs/react', async (original) => ({
    ...(await original<typeof import('@inertiajs/react')>()),
    usePage: () => ({ props: state.props, url: '/admin/crawlers/5' }),
    usePoll: () => ({ start: state.start, stop: state.stop }),
    Link: ({ href, children, ...props }: { href: string; children: ReactNode; className?: string }) => (
        <a href={href} className={props.className}>
            {children}
        </a>
    ),
}));
vi.mock('@/layouts/AdminLayout', () => ({
    default: ({ children, actions }: { children: ReactNode; actions?: ReactNode }) => (
        <main>
            {actions}
            {children}
        </main>
    ),
}));
vi.mock('@/components/RichTextEditor', () => ({
    default: ({ value, disabled }: { value: string; disabled: boolean }) => (
        <textarea data-editor value={value} readOnly disabled={disabled} />
    ),
}));
const source: CrawlerSource = {
    id: 5,
    name: '采集来源',
    enabled: true,
    version: 7,
    created_at: '',
    updated_at: '',
    rules: {
        start_url: 'https://example.com/articles',
        mode: 'list',
        link_selector: '.posts a',
        next_selector: 'a.next',
        title_selector: 'h1',
        body_selector: 'article',
        summary_selector: '',
        remove_selector: '.ad',
        max_pages: 2,
        max_articles: 20,
        delay_ms: 1000,
    },
};
const run: CrawlRun = {
    id: 8,
    source_id: 5,
    requested_by: 1,
    rules: source.rules,
    status: 'queued',
    pages_count: 1,
    processed_count: 0,
    saved_count: 0,
    skipped_count: 0,
    failed_count: 0,
    discovered_count: 2,
    error_message: '',
    logs: [],
    available_at: '',
    started_at: null,
    finished_at: null,
    version: 3,
    created_at: '',
    updated_at: '',
};
const article: Article = {
    id: 9,
    source_id: 5,
    run_id: 8,
    source_url: 'https://example.com/post',
    title: '采集标题',
    body: '<p>正文</p>',
    summary: '摘要',
    post_id: null,
    imported_at: null,
    version: 4,
    created_at: '',
    updated_at: '',
};
function page<T>(data: T[]): Paginated<T> {
    return { data, total: data.length, current_page: 1, last_page: 1, prev_page_url: null, next_page_url: null };
}
let root: Root;
let container: HTMLDivElement;
async function submit(selector: string) {
    await act(async () => {
        container.querySelector(selector)?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    });
}
beforeEach(() => {
    vi.restoreAllMocks();
    vi.clearAllMocks();
    state.props = { auth: { user: { id: 1, name: '管理员', is_admin: true } } };
    Object.defineProperty(globalThis, 'IS_REACT_ACT_ENVIRONMENT', { value: true, configurable: true });
    vi.stubGlobal(
        'confirm',
        vi.fn(() => true),
    );
    container = document.createElement('div');
    document.body.appendChild(container);
    root = createRoot(container);
});
afterEach(async () => {
    await act(async () => root.unmount());
    container.remove();
    vi.unstubAllGlobals();
});
describe('爬虫管理', () => {
    it('列表展示来源配置、采集结果入口和操作', async () => {
        await act(async () => root.render(<Crawlers sources={page([source])} filters={{ search: '' }} />));
        expect(container.textContent).toContain(source.name);
        expect(container.querySelector('a[href="/admin/crawlers/5/articles"]')).not.toBeNull();
        expect(container.querySelector('a[href="/admin/crawlers/create"]')).not.toBeNull();
    });
    it('配置保存携带提取规则、频率和当前版本', async () => {
        const transport = vi.spyOn(router, 'put').mockImplementation(() => undefined);
        await act(async () => root.render(<CrawlerEditor source={source} runs={page([])} />));
        await submit('form.admin-form');
        expect(transport).toHaveBeenCalledWith(
            '/admin/crawlers/5',
            expect.objectContaining({
                name: source.name,
                body_selector: 'article',
                link_selector: '.posts a',
                delay_ms: 1000,
                max_pages: 2,
                version: 7,
            }),
            expect.any(Object),
        );
    });
    it('单篇模式禁用列表选择器，新建来源不提供测试或启动任务', async () => {
        await act(async () =>
            root.render(
                <CrawlerEditor source={{ ...source, rules: { ...source.rules, mode: 'article' } }} runs={page([])} />,
            ),
        );
        expect(container.querySelector<HTMLInputElement>('#crawler-link_selector')?.disabled).toBe(true);
        await act(async () => root.render(<CrawlerEditor source={null} runs={null} />));
        expect(container.textContent).toContain(t('crawlers.save_first'));
        expect(container.querySelector('#crawler-preview-url')).toBeNull();
    });
    it('只读权限不提供上传式测试、启动、删除或保存操作', async () => {
        state.props.auth.user = { id: 2, name: '只读', is_admin: false, admin_permissions: ['crawlers.view'] };
        await act(async () => root.render(<CrawlerEditor source={source} runs={page([])} />));
        expect(container.querySelector('fieldset')?.disabled).toBe(true);
        expect(container.querySelector('#crawler-preview-url')).toBeNull();
        expect(
            [...container.querySelectorAll('button')].some((button) => button.textContent === t('crawlers.start')),
        ).toBe(false);
    });
    it('已保存规则测试发送同站文章地址并展示返回内容', async () => {
        const fetch = vi.fn(async () => ({
            ok: true,
            status: 200,
            json: async () => ({ title: '测试标题', summary: '摘要', body: '<p>测试正文</p>' }),
        }));
        vi.stubGlobal('fetch', fetch);
        await act(async () =>
            root.render(
                <CrawlerEditor source={{ ...source, rules: { ...source.rules, mode: 'article' } }} runs={page([])} />,
            ),
        );
        await submit('section.admin-card form.admin-form:not(:has(fieldset))');
        expect(fetch).toHaveBeenCalledWith(
            '/admin/crawlers/5/previews',
            expect.objectContaining({ method: 'POST', body: JSON.stringify({ url: source.rules.start_url }) }),
        );
        expect(container.textContent).toContain('测试正文');
    });
    it('活动任务启用轮询，取消操作提交任务版本并要求确认', async () => {
        const transport = vi.spyOn(router, 'delete').mockImplementation(() => undefined);
        await act(async () => root.render(<CrawlerRun source={source} run={run} recoverable />));
        expect(state.start).toHaveBeenCalled();
        await submit('form[method="delete"]');
        expect(transport).toHaveBeenCalledWith(
            '/admin/crawlers/5/runs/8',
            expect.objectContaining({ data: { version: '3' } }),
        );
        const options = transport.mock.calls[0]?.[1];
        expect(options?.onBefore?.({} as never)).toBe(true);
        expect(window.confirm).toHaveBeenCalledWith(t('crawlers.cancel_warning'));
    });
    it('已转入记录隐藏删除操作，保留审核与原文链接', async () => {
        await act(async () =>
            root.render(
                <CrawledArticles
                    source={source}
                    articles={page([{ ...article, imported_at: '2026-12-17', post_id: 42 }])}
                    filters={{ search: '', status: '' }}
                />,
            ),
        );
        expect(container.querySelector('form[method="delete"]')).toBeNull();
        expect(container.querySelector('a[href="/admin/crawlers/5/articles/9"]')).not.toBeNull();
        expect(container.querySelector('a[href="https://example.com/post"]')).not.toBeNull();
    });
    it('转入提交文章版本与分类，缺少文章管理权限时不提供转入按钮', async () => {
        const transport = vi.spyOn(router, 'post').mockImplementation(() => undefined);
        await act(async () => root.render(<CrawledArticle source={source} article={article} categories={[]} />));
        await submit('form[method="post"]');
        expect(transport).toHaveBeenCalledWith(
            '/admin/crawlers/5/articles/9/imports',
            expect.objectContaining({ version: '4', category_id: '' }),
            expect.any(Object),
        );
        state.props.auth.user = {
            id: 2,
            name: '采集管理员',
            is_admin: false,
            admin_permissions: ['crawlers.view', 'crawlers.manage'],
        };
        await act(async () => root.render(<CrawledArticle source={source} article={article} categories={[]} />));
        expect(container.textContent).toContain(t('crawlers.import_permission'));
        expect(container.querySelector('form[method="post"]')).toBeNull();
    });
});
