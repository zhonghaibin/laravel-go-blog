// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { act } from 'react';
import type { ReactNode } from 'react';
import { createRoot } from 'react-dom/client';
import type { Root } from 'react-dom/client';
import { router } from '@inertiajs/react';
import type { Page } from '@inertiajs/core';
import Comments from '@/components/Comments';
import CommentForm from '@/components/CommentForm';
import CommentCard from '@/components/CommentCard';
import Moderation from '@/pages/Admin/Comments';
import ResetPassword from '@/pages/Auth/ResetPassword';
import VerifyEmail from '@/pages/Auth/VerifyEmail';
import Account from '@/pages/Account/Index';
import AccountComments from '@/pages/Account/Comments';
import Manage from '@/pages/Posts/Manage';
import type { AccountUser, Comment, Paginated, SharedProps } from '@/types/site';

const state = vi.hoisted(() => ({ props: {} as SharedProps, url: '/account' }));
vi.mock('@inertiajs/react', async (importOriginal) => ({
    ...(await importOriginal<typeof import('@inertiajs/react')>()),
    usePage: () => ({ props: state.props, url: state.url }),
    Link: ({ href, children, ...props }: { href: string; children: ReactNode }) => (
        <a href={href} {...props}>
            {children}
        </a>
    ),
}));
vi.mock('@/layouts/AdminLayout', () => ({
    default: ({ children }: { children: ReactNode }) => <main>{children}</main>,
}));
vi.mock('@/layouts/SiteLayout', () => ({
    default: ({ children }: { children: ReactNode }) => <main>{children}</main>,
}));

let container: HTMLDivElement;
let root: Root;
let comment: Comment;
const rules = { enabled: true, requires_verification: true, requires_approval: true };
function pageOf<T>(data: T[], currentPage = 1): Paginated<T> {
    return {
        data,
        total: data.length,
        current_page: currentPage,
        last_page: 1,
        prev_page_url: null,
        next_page_url: null,
    };
}
function response(data: unknown) {
    return { ok: true, json: async () => data } as Response;
}
beforeEach(() => {
    Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
    state.props = { auth: { user: null } };
    state.url = '/account';
    comment = {
        id: 7,
        post_id: 3,
        parent_id: null,
        body: '<img src=x onerror=alert(1)>普通文字',
        status: 'approved',
        version: 4,
        removed_at: null,
        created_at: '2026-12-17T01:00:00Z',
        updated_at: '2026-12-17T01:00:00Z',
        author: { id: 9, name: '读者', avatar_url: '' },
    };
    container = document.createElement('div');
    document.body.appendChild(container);
    root = createRoot(container);
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(response(pageOf([comment]))));
});
afterEach(async () => {
    await act(async () => root.unmount());
    container.remove();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
});
async function fill(selector: string, value: string) {
    const field = container.querySelector<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>(selector);
    if (!field) throw new Error(`Missing field ${selector}`);
    const prototype =
        field instanceof HTMLTextAreaElement
            ? HTMLTextAreaElement.prototype
            : field instanceof HTMLSelectElement
              ? HTMLSelectElement.prototype
              : HTMLInputElement.prototype;
    await act(async () => {
        Object.getOwnPropertyDescriptor(prototype, 'value')?.set?.call(field, value);
        field.dispatchEvent(new Event(field instanceof HTMLSelectElement ? 'change' : 'input', { bubbles: true }));
    });
}
async function submit(selector = 'form') {
    await act(async () => {
        container.querySelector(selector)?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    });
}
function button(text: string) {
    return Array.from(container.querySelectorAll<HTMLButtonElement>('button')).find(
        (item) => item.textContent === text,
    );
}

describe('评论区与权限', () => {
    it('访客能阅读纯文本评论，只能通过登录参与讨论', async () => {
        await act(async () => root.render(<Comments postID={3} commenting={rules} count={1} />));
        expect(container.textContent).toContain(comment.body);
        expect(container.querySelector('img')).toBeNull();
        expect(container.querySelector('textarea')).toBeNull();
        expect(container.querySelector('a[href="/login"]')).not.toBeNull();
        expect(container.querySelector('a[href="/members/9"]')).not.toBeNull();
        expect(button('删除')).toBeUndefined();
    });
    it('未验证会员只有验证提示，不能发表评论', async () => {
        state.props.auth.user = { id: 9, name: '读者', is_admin: false, email_verified: false };
        await act(async () => root.render(<Comments postID={3} commenting={rules} />));
        expect(container.querySelector('a[href="/email/verify"]')).not.toBeNull();
        expect(container.querySelector('textarea')).toBeNull();
    });
    it('关闭评论后保留阅读与作者删除，隐藏编辑和回复', async () => {
        state.props.auth.user = { id: 9, name: '读者', is_admin: false, email_verified: true };
        await act(async () => root.render(<Comments postID={3} commenting={{ ...rules, enabled: false }} />));
        expect(container.querySelector('textarea')).toBeNull();
        expect(button('编辑')).toBeUndefined();
        expect(button('回复')).toBeUndefined();
        expect(button('删除')).not.toBeUndefined();
    });
    it('管理员可以删除他人的评论，不能改写正文', async () => {
        state.props.auth.user = { id: 15, name: '管理员', is_admin: true, email_verified: true };
        await act(async () => root.render(<CommentCard comment={comment} allowEdit />));
        expect(button('编辑')).toBeUndefined();
        expect(button('删除')).not.toBeUndefined();
    });
    it('回复表单携带正确的父评论与文章，成功后清空正文', async () => {
        const transport = vi.spyOn(router, 'post').mockImplementation(() => undefined);
        const saved = vi.fn();
        await act(async () => root.render(<CommentForm postID={3} parentID={7} replyTo="读者" onSaved={saved} />));
        await fill('textarea', '友善的回复');
        await submit();
        expect(transport).toHaveBeenCalledWith(
            '/posts/3/comments',
            expect.objectContaining({ body: '友善的回复', parent_id: 7 }),
            expect.objectContaining({ errorBag: 'comment-7' }),
        );
        await act(async () => {
            await transport.mock.calls[0]?.[2]?.onSuccess?.({ props: {} } as Page);
        });
        expect(container.querySelector('textarea')?.value).toBe('');
        expect(saved).toHaveBeenCalledOnce();
    });
    it('编辑发生版本冲突时保留草稿与旧版本，显示重试指引', async () => {
        const transport = vi.spyOn(router, 'put').mockImplementation(() => undefined);
        await act(async () => root.render(<CommentForm postID={3} comment={comment} />));
        await fill('textarea', '尚未保存的修改');
        await submit();
        expect(transport.mock.calls[0]?.[1]).toMatchObject({ body: '尚未保存的修改', version: 4 });
        await act(async () => {
            transport.mock.calls[0]?.[2]?.onError?.({ version: '评论已被修改，请刷新。' });
            root.render(<CommentForm postID={3} comment={{ ...comment, version: 5 }} />);
        });
        expect(container.querySelector('textarea')?.value).toBe('尚未保存的修改');
        expect(container.textContent).toContain('请先复制草稿');
        await submit();
        expect(transport.mock.calls[1]?.[1]).toMatchObject({ version: 4 });
    });
    it('加载失败提供重试并重新获取评论', async () => {
        const transport = vi.mocked(fetch).mockRejectedValueOnce(new Error('网络中断'));
        await act(async () => root.render(<Comments postID={3} commenting={rules} />));
        expect(container.textContent).toContain('网络中断');
        await act(async () => button('重新加载')?.click());
        expect(transport).toHaveBeenCalledTimes(2);
        expect(container.textContent).toContain(comment.body);
    });
});

describe('后台审核与账号页面', () => {
    it('个人空间导航在评论筛选和文章分页时保持正确高亮', async () => {
        state.props.auth.user = { id: 9, name: '读者', is_admin: false };
        state.url = '/account/comments?status=pending&page=2';
        await act(async () => root.render(<AccountComments comments={pageOf([])} filters={{ status: 'pending' }} />));
        const navigation = () => container.querySelector('nav[aria-label="个人中心导航"]');
        expect(navigation()?.querySelector('a[aria-current="page"]')?.getAttribute('href')).toBe('/account/comments');
        expect(container.querySelector<HTMLSelectElement>('select[name="status"]')?.value).toBe('pending');
        expect(container.querySelector('h1')?.textContent).toBe('我的评论');
        state.url = '/manage?status=draft&page=2';
        await act(async () =>
            root.render(
                <Manage posts={pageOf([])} search="" statusFilter="draft" stats={{ all: 0, draft: 0, published: 0 }} />,
            ),
        );
        expect(navigation()?.querySelector('a[aria-current="page"]')?.getAttribute('href')).toBe('/manage');
        expect(container.querySelector('h1')?.textContent).toBe('我的文章');
        expect(container.querySelector('a[href="/posts/create"]')).not.toBeNull();
    });
    it('审核成功同步服务器版本，下一次审核使用新版本', async () => {
        state.props.auth.user = { id: 1, name: '管理员', is_admin: true };
        const transport = vi.spyOn(router, 'put').mockImplementation(() => undefined);
        const item = { comment, moderated_by: null, moderated_at: null };
        await act(async () =>
            root.render(<Moderation comments={pageOf([item])} filters={{ status: '', search: '', post_id: null }} />),
        );
        await fill('.moderation-actions select', 'rejected');
        await submit('.moderation-actions');
        expect(transport.mock.calls[0]?.[1]).toMatchObject({ status: 'rejected', version: 4 });
        await act(async () => {
            await transport.mock.calls[0]?.[2]?.onSuccess?.({
                props: { comments: pageOf([{ ...item, comment: { ...comment, status: 'rejected', version: 5 } }]) },
            } as unknown as Page);
        });
        await fill('.moderation-actions select', 'approved');
        await submit('.moderation-actions');
        expect(transport.mock.calls[1]?.[1]).toMatchObject({ status: 'approved', version: 5 });
    });
    it('过期重置链接不显示密码提交表单，提供重新申请入口', async () => {
        await act(async () => root.render(<ResetPassword linkValid={false} />));
        expect(container.querySelector('input[type="password"]')).toBeNull();
        expect(container.querySelector('a[href="/forgot-password"]')).not.toBeNull();
    });
    it('有效重置链接提交携带原邮箱和一次性令牌', async () => {
        await act(async () =>
            root.render(<ResetPassword linkValid email="reader@example.com" token="one-time-token" />),
        );
        expect(container.querySelector<HTMLInputElement>('input[name="email"]')?.value).toBe('reader@example.com');
        expect(container.querySelector<HTMLInputElement>('input[name="token"]')?.value).toBe('one-time-token');
        expect(container.querySelector('form')?.getAttribute('action')).toBe('/reset-password');
    });
    it('邮箱验证页可重发链接，并说明邮件有效期', async () => {
        await act(async () => root.render(<VerifyEmail />));
        expect(container.textContent).toContain('60 分钟');
        expect(container.querySelector('form')?.getAttribute('action')).toBe('/email/verification-notification');
        expect(container.querySelector('input[name="email"]')).not.toBeNull();
    });
    it('个人中心保存资料后同步邮箱表单版本，避免重复提交产生版本冲突', async () => {
        const transport = vi.spyOn(router, 'put').mockImplementation(() => undefined);
        const user: AccountUser = {
            id: 9,
            name: '读者',
            email: 'reader@example.com',
            bio: '简介',
            avatar_url: '',
            website: '',
            profile_version: 8,
            email_verified_at: '2026-12-17',
        };
        state.props.auth.user = { id: 9, name: user.name, is_admin: false };
        await act(async () =>
            root.render(<Account user={user} stats={{ posts: 2, comments: 4, pending_comments: 1 }} />),
        );
        expect(
            container.querySelector('form[action="/account/profile"] input[name="version"]')?.getAttribute('value'),
        ).toBe('8');
        expect(
            container.querySelector('form[action="/account/email"] input[name="version"]')?.getAttribute('value'),
        ).toBe('8');
        expect(container.querySelector('form[action="/account/password"]')).not.toBeNull();
        expect(container.querySelector('a[href="/account/comments?status=pending"]')?.textContent).toContain('1');
        expect(container.querySelector('a[href="/members/9"]')).not.toBeNull();
        expect(container.querySelector('a[href="/account#account-password"]')).not.toBeNull();
        expect(container.querySelector('#account-password input[name="password"]')).not.toBeNull();
        expect(container.querySelector('a[href="/account#account-email"]')).not.toBeNull();
        expect(container.querySelector('#account-email input[name="email"]')).not.toBeNull();
        await fill('input[name="name"]', '新的昵称');
        await submit('form[action="/account/profile"]');
        expect(transport.mock.calls[0]?.[1]).toMatchObject({ name: '新的昵称', version: '8' });
        await act(async () => {
            await transport.mock.calls[0]?.[2]?.onSuccess?.({
                props: { user: { ...user, name: '新的昵称', profile_version: 9 } },
            } as unknown as Page);
        });
        expect(
            container.querySelector('form[action="/account/email"] input[name="version"]')?.getAttribute('value'),
        ).toBe('9');
        await submit('form[action="/account/email"]');
        expect(transport.mock.calls[1]?.[1]).toMatchObject({ version: '9' });
    });
});
