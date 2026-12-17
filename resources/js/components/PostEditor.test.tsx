// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { act } from 'react';
import type { ReactNode } from 'react';
import { createRoot } from 'react-dom/client';
import type { Root } from 'react-dom/client';
import { router } from '@inertiajs/react';
import type { Page } from '@inertiajs/core';
import AdminEditor from '@/pages/Admin/PostEditor';
import type { Post, SharedProps } from '@/types/site';

const state = vi.hoisted(() => ({ props: {} as SharedProps }));
vi.mock('@inertiajs/react', async (importOriginal) => ({
    ...(await importOriginal<typeof import('@inertiajs/react')>()),
    usePage: () => ({ props: state.props, url: '/admin/posts/7/edit' }),
    Link: ({ href, children }: { href: string; children: ReactNode }) => <a href={href}>{children}</a>,
}));
vi.mock('@/layouts/AdminLayout', () => ({
    default: ({ children }: { children: ReactNode }) => <main>{children}</main>,
}));
vi.mock('@/components/RichTextEditor', () => ({
    default: ({ value }: { value: string }) => <div role="textbox">{value}</div>,
}));
let container: HTMLDivElement;
let root: Root;
let post: Post;
beforeEach(() => {
    Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
    localStorage.clear();
    state.props = {
        auth: { user: { id: 9, name: '管理员', is_admin: true } },
        categoryOptions: [
            { id: 3, name: '技术', is_default: true, is_visible: true, description: '', sort_order: 0, version: 1 },
        ],
    };
    post = {
        id: 7,
        user_id: 4,
        title: '原始标题',
        body: '<p>正文</p>',
        body_format: 'html',
        summary: '',
        category: '技术',
        status: 'draft',
        published_at: null,
        excerpt: '正文',
        reading_minutes: 1,
        version: 1,
        seo_title: '',
        seo_description: '',
        seo_noindex: false,
        created_at: '',
        updated_at: '',
    };
    container = document.createElement('div');
    document.body.appendChild(container);
    root = createRoot(container);
});
afterEach(async () => {
    await act(async () => root.unmount());
    container.remove();
    vi.restoreAllMocks();
    localStorage.clear();
});
async function input(selector: string, value: string) {
    const field = container.querySelector<HTMLInputElement>(selector);
    if (!field) throw new Error(`Missing input ${selector}`);
    await act(async () => {
        Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set?.call(field, value);
        field.dispatchEvent(new Event('input', { bubbles: true }));
    });
}
async function submit() {
    await act(async () => {
        container.querySelector('form')?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    });
}

describe('后台文章编辑与并发保护', () => {
    it('携带 SEO、分类和版本提交，冲突后保留输入与本地备份', async () => {
        const transport = vi.spyOn(router, 'put').mockImplementation(() => undefined);
        await act(async () => root.render(<AdminEditor post={post} initialHTML={post.body} />));
        await input('#title', '尚未保存的标题');
        await input('#seo-title', '新的搜索标题');
        await submit();
        expect(transport).toHaveBeenCalledWith(
            '/admin/posts/7',
            expect.objectContaining({
                title: '尚未保存的标题',
                seo_title: '新的搜索标题',
                category: '技术',
                status: 'published',
                version: 1,
            }),
            expect.any(Object),
        );
        await act(async () => {
            transport.mock.calls[0]?.[2]?.onError?.({ version: '文章已经被修改，请刷新后重试。' });
            root.render(
                <AdminEditor post={{ ...post, title: '其他人的修改', version: 2 }} initialHTML="<p>其他正文</p>" />,
            );
        });
        expect(container.querySelector<HTMLInputElement>('#title')?.value).toBe('尚未保存的标题');
        expect(container.querySelector<HTMLInputElement>('#seo-title')?.value).toBe('新的搜索标题');
        expect(container.textContent).toContain('文章已经被修改');
        expect(JSON.parse(localStorage.getItem('site:draft:9:7') ?? '{}')).toMatchObject({
            title: '尚未保存的标题',
            seo_title: '新的搜索标题',
            version: 1,
        });
    });
    it('保存成功后同步新版本，下一次保存携带服务器版本', async () => {
        const transport = vi.spyOn(router, 'put').mockImplementation(() => undefined);
        await act(async () => root.render(<AdminEditor post={post} initialHTML={post.body} />));
        await submit();
        localStorage.setItem('blog:draft:9:7', 'obsolete backup');
        const saved = { ...post, title: '已保存的标题', status: 'published' as const, version: 2 };
        await act(async () => {
            await transport.mock.calls[0]?.[2]?.onSuccess?.({
                props: { post: saved, initialHTML: saved.body },
            } as unknown as Page);
        });
        expect(container.querySelector<HTMLInputElement>('#title')?.value).toBe('已保存的标题');
        expect(localStorage.getItem('site:draft:9:7')).toBeNull();
        expect(localStorage.getItem('blog:draft:9:7')).toBeNull();
        await input('#title', '再次编辑');
        await submit();
        expect(transport.mock.calls[1]?.[1]).toMatchObject({ title: '再次编辑', version: 2 });
    });
    it('恢复旧版本草稿并迁移存储键', async () => {
        const legacy = JSON.stringify({
            title: '旧版本未发布内容',
            body: '<p>旧正文</p>',
            summary: '',
            category: '技术',
            version: 1,
            savedAt: new Date().toISOString(),
        });
        localStorage.setItem('blog:draft:9:7', legacy);
        await act(async () => root.render(<AdminEditor post={post} initialHTML={post.body} />));
        expect(localStorage.getItem('site:draft:9:7')).toBe(legacy);
        expect(localStorage.getItem('blog:draft:9:7')).toBeNull();
        await act(async () => {
            Array.from(container.querySelectorAll('button'))
                .find((button) => button.textContent === '恢复内容')
                ?.click();
        });
        expect(container.querySelector<HTMLInputElement>('#title')?.value).toBe('旧版本未发布内容');
    });
    it('新旧草稿同时存在时优先显示新草稿', async () => {
        const draft = {
            body: '<p>正文</p>',
            summary: '',
            category: '技术',
            version: 1,
            savedAt: new Date().toISOString(),
        };
        localStorage.setItem('blog:draft:9:7', JSON.stringify({ ...draft, title: '旧草稿' }));
        const current = JSON.stringify({ ...draft, title: '新草稿' });
        localStorage.setItem('site:draft:9:7', current);
        await act(async () => root.render(<AdminEditor post={post} initialHTML={post.body} />));
        await act(async () => {
            Array.from(container.querySelectorAll('button'))
                .find((button) => button.textContent === '恢复内容')
                ?.click();
        });
        expect(container.querySelector<HTMLInputElement>('#title')?.value).toBe('新草稿');
        expect(localStorage.getItem('site:draft:9:7')).toBe(current);
        expect(localStorage.getItem('blog:draft:9:7')).not.toBeNull();
    });
});
