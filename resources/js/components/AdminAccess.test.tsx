// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { act } from 'react';
import type { ReactNode } from 'react';
import { createRoot } from 'react-dom/client';
import type { Root } from 'react-dom/client';
import { router } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import Groups from '@/pages/Admin/Groups';
import Users from '@/pages/Admin/Users';
import Categories from '@/pages/Admin/Categories';
import Moderation from '@/pages/Admin/Comments';
import type { Paginated, SharedProps } from '@/types/site';

const state = vi.hoisted(() => ({ props: {} as SharedProps, url: '/admin/account' }));
vi.mock('@inertiajs/react', async (original) => ({
    ...(await original<typeof import('@inertiajs/react')>()),
    usePage: () => ({ props: state.props, url: state.url }),
    Link: ({
        href,
        children,
        preserveScroll: _preserveScroll,
        ...props
    }: {
        href: string;
        children: ReactNode;
        preserveScroll?: boolean;
    }) => (
        <a href={href} {...props}>
            {children}
        </a>
    ),
    Form: ({
        children,
        action,
    }: {
        children: ReactNode | ((props: { processing: boolean }) => ReactNode);
        action: string;
    }) => <div data-action={action}>{typeof children === 'function' ? children({ processing: false }) : children}</div>,
}));
let root: Root;
let container: HTMLDivElement;
function pageOf<T>(data: T[]): Paginated<T> {
    return { data, total: data.length, current_page: 1, last_page: 1, prev_page_url: null, next_page_url: null };
}
function button(text: string) {
    return [...container.querySelectorAll('button')].find((node) => node.textContent === text);
}
beforeEach(() => {
    Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
    state.props = {
        auth: {
            user: {
                id: 9,
                name: '编辑',
                is_admin: false,
                admin_permissions: ['posts.view'],
                admin_url: '/admin/posts',
            },
        },
    };
    container = document.createElement('div');
    document.body.appendChild(container);
    root = createRoot(container);
});
afterEach(async () => {
    await act(async () => root.unmount());
    container.remove();
    vi.restoreAllMocks();
});

describe('后台用户组与权限', () => {
    it('按权限过滤菜单，权限撤销后入口同步消失', async () => {
        await act(async () => root.render(<AdminLayout title="文章">内容</AdminLayout>));
        const nav = () => container.querySelector('nav[aria-label="后台导航"]') ?? container.querySelector('nav');
        expect(nav()?.querySelector('a[href="/admin/posts"]')).not.toBeNull();
        expect(nav()?.querySelector('a[href="/admin/groups"]')).toBeNull();
        expect(nav()?.querySelector('a[href="/admin/users"]')).toBeNull();
        expect(nav()?.querySelector('a[href="/admin"]')).toBeNull();
        expect(nav()?.querySelector('a[href="/admin/account"]')).not.toBeNull();
        state.props.auth.user!.admin_permissions = [];
        await act(async () => root.render(<AdminLayout title="账号">内容</AdminLayout>));
        expect(nav()?.querySelector('a[href="/admin/posts"]')).toBeNull();
        state.props.auth.user!.is_admin = true;
        await act(async () => root.render(<AdminLayout title="账号">内容</AdminLayout>));
        expect(nav()?.querySelector('a[href="/admin/groups"]')).not.toBeNull();
    });
    it('只读用户看见列表，但没有分类写入和评论审核控件', async () => {
        state.props.auth.user!.admin_permissions = ['categories.view', 'comments.view'];
        await act(async () =>
            root.render(
                <Categories
                    categories={[
                        {
                            id: 1,
                            name: '技术',
                            description: '',
                            sort_order: 0,
                            is_default: false,
                            is_visible: true,
                            version: 1,
                        },
                    ]}
                />,
            ),
        );
        expect(container.textContent).toContain('技术');
        expect(container.querySelector('form')).toBeNull();
        expect(button('编辑')).toBeUndefined();
        await act(async () =>
            root.render(
                <Moderation
                    filters={{ status: '', search: '', post_id: null }}
                    comments={pageOf([
                        {
                            comment: {
                                id: 1,
                                post_id: 2,
                                parent_id: null,
                                body: '待审评论',
                                status: 'pending',
                                version: 1,
                                removed_at: null,
                                created_at: '',
                                updated_at: '',
                                author: { id: 4, name: '读者', avatar_url: '' },
                            },
                            moderated_by: null,
                            moderated_at: null,
                        },
                    ])}
                />,
            ),
        );
        expect(container.textContent).toContain('待审评论');
        expect(container.querySelector('.moderation-actions')).toBeNull();
    });
    it('新增组可按模块勾选权限，并自动补齐查看权限', async () => {
        state.props.auth.user!.is_admin = true;
        await act(async () =>
            root.render(
                <Groups
                    groups={pageOf([])}
                    permissions={[
                        { code: 'posts.view', label: '查看文章', module: '文章' },
                        { code: 'posts.manage', label: '管理文章', module: '文章' },
                    ]}
                />,
            ),
        );
        await act(async () => button('新增用户组')?.click());
        const checks = container.querySelectorAll<HTMLInputElement>('.permission-module input');
        await act(async () => checks[1]?.click());
        expect(checks[0]?.checked).toBe(true);
        expect(checks[1]?.checked).toBe(true);
        await act(async () => button('清空')?.click());
        expect(checks[0]?.checked).toBe(false);
        expect(checks[1]?.checked).toBe(false);
        expect(container.querySelector('input[autocomplete="current-password"]')).not.toBeNull();
    });
    it('用户组分配携带版本与选中组，普通权限管理员不能更改超级管理员身份', async () => {
        state.props.auth.user!.admin_permissions = ['users.view', 'access.manage'];
        const transport = vi.spyOn(router, 'put').mockImplementation(() => undefined);
        await act(async () =>
            root.render(
                <Users
                    search=""
                    groups={[{ id: 3, name: '文章编辑', enabled: true }]}
                    memberships={{ '12': [3] }}
                    users={pageOf([
                        {
                            id: 12,
                            name: '作者',
                            email: 'writer@example.com',
                            is_admin: false,
                            admin_version: 4,
                            created_at: '',
                        },
                    ])}
                />,
            ),
        );
        await act(async () => button('分配用户组')?.click());
        expect(container.querySelector('.permission-module input')?.hasAttribute('checked')).toBe(true);
        expect(
            [...container.querySelectorAll('label')].some((label) => label.textContent?.trim() === '超级管理员'),
        ).toBe(false);
        await act(async () =>
            container.querySelector('form')?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true })),
        );
        expect(transport.mock.calls[0]?.[1]).toMatchObject({ group_ids: [3], version: 4, is_admin: false });
    });
});
