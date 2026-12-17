// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import type { Root } from 'react-dom/client';
import SiteLayout from './SiteLayout';
import type { SharedProps } from '@/types/site';

const state = vi.hoisted(() => ({ props: {} as SharedProps }));
vi.mock('@inertiajs/react', () => ({
    usePage: () => ({ props: state.props }),
    Link: ({ href, children, ...props }: { href: string; children: React.ReactNode }) => (
        <a href={href} {...props}>
            {children}
        </a>
    ),
    Form: ({ children }: { children: (props: { processing: boolean }) => React.ReactNode }) => (
        <div>{children({ processing: false })}</div>
    ),
}));
let container: HTMLDivElement;
let root: Root;
beforeEach(() => {
    Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
    container = document.createElement('div');
    document.body.appendChild(container);
    root = createRoot(container);
    state.props = {
        auth: { user: null },
        site: { name: '技术札记', description: '分享开发经验', footer_text: '保持好奇', registration_open: false },
        navigation: [
            {
                id: 1,
                label: '技术分类',
                kind: 'category',
                url: '',
                href: '/?category=技术',
                category_id: 2,
                position: 'header',
                sort_order: 0,
                enabled: true,
                open_in_new_tab: false,
                rel: '',
                version: 1,
            },
            {
                id: 2,
                label: '项目源码',
                kind: 'link',
                url: 'https://example.com',
                href: 'https://example.com',
                category_id: null,
                position: 'footer',
                sort_order: 1,
                enabled: true,
                open_in_new_tab: true,
                rel: 'noopener noreferrer',
                version: 1,
            },
        ],
    };
});
afterEach(async () => {
    await act(async () => root.unmount());
    container.remove();
});
describe('后台配置在前台的展示', () => {
    it('使用站点品牌、分类导航和页脚外链，并遵守注册开关', async () => {
        await act(async () =>
            root.render(
                <SiteLayout>
                    <h1>文章列表</h1>
                </SiteLayout>,
            ),
        );
        expect(container.querySelector('.brand-copy strong')?.textContent).toBe('技术札记');
        expect(container.querySelector('.footer-brand')?.textContent).toContain('保持好奇');
        expect(container.querySelector('nav a')?.getAttribute('href')).toBe('/?category=技术');
        expect(container.querySelector('a[href="/register"]')).toBeNull();
        const external = container.querySelector('footer a[href="https://example.com"]');
        expect(external?.getAttribute('target')).toBe('_blank');
        expect(external?.getAttribute('rel')).toBe('noopener noreferrer');
        expect(container.querySelector('a[href="/admin/login"]')?.textContent).toBe('后台管理');
    });
    it('只向管理员展示控制台快捷入口', async () => {
        state.props.auth.user = { id: 1, name: '作者', is_admin: false };
        await act(async () => root.render(<SiteLayout>正文</SiteLayout>));
        expect(container.querySelector('a[href="/admin"]')).toBeNull();
        state.props.auth.user.is_admin = true;
        await act(async () => root.render(<SiteLayout>正文</SiteLayout>));
        expect(container.querySelector('a[href="/admin"]')?.textContent).toBe('管理后台');
        expect(container.querySelector('a[href="/admin/posts/create"]')).not.toBeNull();
    });
});
