// @vitest-environment jsdom
import { act } from 'react';
import type { ReactNode } from 'react';
import { createRoot } from 'react-dom/client';
import type { Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { router } from '@inertiajs/react';
import type { Page } from '@inertiajs/core';
import LikeButton from '@/components/LikeButton';
import Comments from '@/components/Comments';
import EmailVerificationPanel from '@/components/EmailVerificationPanel';
import Settings from '@/pages/Admin/Settings';
import MailSettings from '@/pages/Admin/MailSettings';
import Pages from '@/pages/Admin/Pages';
import PageEditor from '@/pages/Admin/PageEditor';
import Messages from '@/pages/Account/Messages';
import Navigation from '@/pages/Admin/Navigation';
import AdminLayout from '@/layouts/AdminLayout';
import { t } from '@/i18n';
import type { SiteSettings, ContentPage, Paginated, SharedProps } from '@/types/site';

const state = vi.hoisted(() => ({ props: {} as SharedProps, url: '/admin/settings' }));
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
}));
vi.mock('@/layouts/SiteLayout', () => ({
    default: ({ children }: { children: ReactNode }) => <main>{children}</main>,
}));
vi.mock('@/components/RichTextEditor', () => ({
    default: ({
        value,
        onChange,
        disabled,
    }: {
        value: string;
        onChange: (value: string) => void;
        disabled: boolean;
    }) => <textarea id="body" value={value} disabled={disabled} onChange={(event) => onChange(event.target.value)} />,
}));
let root: Root;
let container: HTMLDivElement;
const settings: SiteSettings = {
    name: '博客',
    description: '简介',
    footer_text: '',
    image: '',
    registration_open: true,
    indexable: true,
    require_email_verification: false,
    version: 3,
};
const pageOf = <T,>(data: T[]): Paginated<T> => ({
    data,
    total: data.length,
    last_page: 1,
    current_page: 1,
    prev_page_url: null,
    next_page_url: null,
});
function button(text: string) {
    return [...container.querySelectorAll('button')].find((node) => node.textContent === text);
}
async function fill(selector: string, value: string) {
    const field = container.querySelector<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>(selector)!;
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
async function submit(selector = 'form.admin-form') {
    await act(async () => {
        container.querySelector(selector)?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    });
}
beforeEach(() => {
    Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
    state.props = {
        auth: { user: { id: 9, name: '读者', email_verified: false, is_admin: true } },
        site: {
            name: '博客',
            description: '',
            footer_text: '',
            registration_open: true,
            require_email_verification: false,
            mail_available: true,
        },
    };
    state.url = '/admin/settings';
    container = document.createElement('div');
    document.body.appendChild(container);
    root = createRoot(container);
    document.cookie = 'XSRF-TOKEN=test%3Dtoken; path=/';
    vi.stubGlobal(
        'fetch',
        vi.fn().mockResolvedValue({ ok: true, status: 200, json: async () => ({ likes_count: 5, liked: true }) }),
    );
});
afterEach(async () => {
    await act(async () => root.unmount());
    container.remove();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
    document.cookie = 'XSRF-TOKEN=; max-age=0; path=/';
});
describe('补齐博客交互', () => {
    it('未登录和强制验证用户得到对应入口，关闭验证要求后可以点赞', async () => {
        state.props.auth.user = null;
        await act(async () => root.render(<LikeButton kind="post" id={3} count={4} />));
        expect(container.querySelector('a')?.getAttribute('href')).toBe('/login');
        state.props.auth.user = { id: 9, name: '读者', email_verified: false, is_admin: false };
        state.props.site!.require_email_verification = true;
        await act(async () => root.render(<LikeButton kind="post" id={3} count={4} />));
        expect(container.querySelector('a')?.getAttribute('href')).toBe('/account#email-verification');
        state.props.site!.require_email_verification = false;
        await act(async () => root.render(<LikeButton kind="post" id={3} count={4} />));
        await act(async () => button('点赞 · 4')?.click());
        expect(fetch).toHaveBeenCalledWith(
            '/posts/3/like',
            expect.objectContaining({
                method: 'POST',
                headers: expect.objectContaining({ 'X-XSRF-TOKEN': 'test=token' }),
            }),
        );
        expect(button('已点赞 · 5')?.getAttribute('aria-pressed')).toBe('true');
        vi.mocked(fetch).mockResolvedValueOnce({
            ok: true,
            status: 200,
            json: async () => ({ likes_count: 4, liked: false }),
        } as Response);
        await act(async () => button('已点赞 · 5')?.click());
        expect(vi.mocked(fetch).mock.calls.at(-1)?.[1]?.method).toBe('DELETE');
        expect(button('点赞 · 4')).toBeDefined();
    });
    it('点赞请求失败时保留原状态，并阻止并发重复提交', async () => {
        let finish: (response: Response) => void = () => {};
        vi.mocked(fetch).mockImplementationOnce(
            () =>
                new Promise((resolve) => {
                    finish = resolve;
                }),
        );
        await act(async () => root.render(<LikeButton kind="comment" id={8} count={2} />));
        await act(async () => {
            button('点赞 · 2')?.click();
            button('点赞 · 2')?.click();
        });
        expect(fetch).toHaveBeenCalledTimes(1);
        await act(async () => finish({ ok: false, status: 429, json: async () => ({}) } as Response));
        expect(button('点赞 · 2')?.getAttribute('aria-pressed')).toBe('false');
        expect(container.querySelector('[role="alert"]')?.textContent).toBe(t('common.rate_limit'));
    });
    it('未验证用户在关闭验证要求后可使用评论编辑器', async () => {
        vi.mocked(fetch).mockResolvedValue({ ok: true, status: 200, json: async () => pageOf([]) } as Response);
        await act(async () =>
            root.render(
                <Comments
                    postID={3}
                    commenting={{ enabled: true, requires_verification: false, requires_approval: false }}
                />,
            ),
        );
        expect(container.querySelector('.comment-form textarea')).not.toBeNull();
    });
    it('邮件未配置时禁用发送按钮，已验证用户只显示已验证状态', async () => {
        const verification = {
            verified: false,
            verification_required: false,
            mail_available: false,
            resend_url: '/account/email/verification-notification',
        };
        await act(async () =>
            root.render(<EmailVerificationPanel email="reader@example.com" verification={verification} />),
        );
        expect(button(t('auth.resend_verification'))?.disabled).toBe(true);
        expect(container.textContent).toContain(t('verification.mail_unavailable'));
        await act(async () =>
            root.render(
                <EmailVerificationPanel
                    email="reader@example.com"
                    verification={{ ...verification, verified: true }}
                />,
            ),
        );
        expect(container.querySelector('form')).toBeNull();
        expect(container.textContent).toContain(t('account.email_verified'));
    });
    it('普通站点保存不提交邮箱策略字段，切换策略时携带确认密码', async () => {
        const transport = vi.spyOn(router, 'put').mockImplementation(() => undefined);
        state.props.auth.user!.email_verified = true;
        await act(async () => root.render(<Settings settings={settings} siteURL="https://example.test" />));
        await submit();
        expect(transport.mock.calls[0]?.[1]).not.toHaveProperty('require_email_verification');
        const toggle = [...container.querySelectorAll<HTMLInputElement>('input[type="checkbox"]')].find((input) =>
            input.closest('label')?.textContent?.includes(t('verification.switch')),
        );
        await act(async () => toggle?.click());
        await fill('#verification-password', 'my-password');
        await submit();
        expect(transport.mock.calls[1]?.[1]).toMatchObject({
            require_email_verification: true,
            current_password: 'my-password',
            version: 3,
        });
    });
    it('邮件密码留空时保留原值，保存后清空确认密码并同步版本', async () => {
        const transport = vi.spyOn(router, 'put').mockImplementation(() => undefined);
        const mail = {
            enabled: true,
            host: 'smtp.example.test',
            port: 587,
            encryption: 'starttls' as const,
            username: 'sender',
            from_address: 'sender@example.test',
            from_name: '博客',
            version: 2,
        };
        await act(async () => root.render(<MailSettings settings={mail} has_password available />));
        await fill('#smtp-confirm', 'my-password');
        await submit();
        expect(transport.mock.calls[0]?.[1]).toMatchObject({
            password: '',
            clear_password: false,
            current_password: 'my-password',
            version: 2,
        });
        await act(async () => {
            await transport.mock.calls[0]?.[2]?.onSuccess?.({
                props: { settings: { ...mail, version: 3 } },
            } as unknown as Page);
        });
        expect(container.querySelector<HTMLInputElement>('#smtp-confirm')?.value).toBe('');
        await submit();
        expect(transport.mock.calls[1]?.[1]).toMatchObject({ version: 3 });
    });
    it('页面只读权限隐藏写入入口，邮件菜单和站点菜单高亮互不冲突', async () => {
        state.props.auth.user!.is_admin = false;
        state.props.auth.user!.admin_permissions = ['pages.view', 'visits.view', 'settings.view'];
        await act(async () => root.render(<Pages pages={pageOf([])} filters={{ search: '', status: '' }} />));
        expect(container.querySelector('a[href="/admin/pages/create"]')).toBeNull();
        expect(container.querySelector('nav a[href="/admin/pages"]')).not.toBeNull();
        expect(container.querySelector('nav a[href="/admin/visits"]')).not.toBeNull();
        expect(container.querySelector('nav a[href="/admin/settings/mail"]')).toBeNull();
        state.props.auth.user!.is_admin = true;
        state.url = '/admin/settings/mail';
        await act(async () => root.render(<AdminLayout title={t('mail.title')}>内容</AdminLayout>));
        expect(container.querySelector('nav a[href="/admin/settings/mail"]')?.getAttribute('aria-current')).toBe(
            'page',
        );
        expect(container.querySelector('nav a[href="/admin/settings"]')?.getAttribute('aria-current')).toBeNull();
    });
    it('已发布页面锁定路径，编辑提交携带版本号和富文本格式', async () => {
        const transport = vi.spyOn(router, 'put').mockImplementation(() => undefined);
        const page: ContentPage = {
            id: 6,
            title: '关于本站',
            slug: 'about',
            body: '<p>介绍</p>',
            body_format: 'html',
            summary: '',
            status: 'published',
            seo_title: '',
            seo_description: '',
            seo_noindex: false,
            published_at: '2026-12-17',
            updated_at: '',
            version: 7,
            url: '/pages/about',
        };
        await act(async () => root.render(<PageEditor page={page} content_html={page.body} />));
        expect(container.querySelector<HTMLInputElement>('#page-slug')?.readOnly).toBe(true);
        await fill('#page-title', '新的标题');
        await submit();
        expect(transport.mock.calls[0]?.[1]).toMatchObject({
            title: '新的标题',
            slug: 'about',
            version: 7,
            body_format: 'html',
        });
    });
    it('发信失败后重试复用请求标识，编辑内容后生成新标识，收件人按数字提交', async () => {
        const transport = vi.spyOn(router, 'post').mockImplementation(() => undefined);
        vi.mocked(fetch).mockResolvedValue({
            ok: true,
            status: 200,
            json: async () => ({
                member: { id: 12, name: '收件用户', avatar_url: '' },
                relationship: { can_message: true, message_reason: '' },
            }),
        } as Response);
        await act(async () =>
            root.render(
                <Messages
                    messages={pageOf([])}
                    unread_count={0}
                    filters={{ folder: 'inbox', status: '', search: '' }}
                />,
            ),
        );
        await fill('#compose-recipient', '12');
        await act(async () => {
            await new Promise((resolve) => window.setTimeout(resolve, 300));
        });
        await fill('#compose-body', '你好');
        await submit('#compose-message form');
        const first = transport.mock.calls[0]?.[1] as { client_id: string };
        expect(first).toMatchObject({ recipient_id: 12, body: '你好' });
        expect(first.client_id).toMatch(/^[0-9a-f-]{36}$/);
        await submit('#compose-message form');
        expect(transport.mock.calls[1]?.[1]).toMatchObject({ client_id: first.client_id });
        await fill('#compose-body', '更新内容');
        await submit('#compose-message form');
        expect((transport.mock.calls[2]?.[1] as { client_id: string } | undefined)?.client_id).not.toBe(
            first.client_id,
        );
    });
    it('打开收件自动标为已读，删除前需要明确确认', async () => {
        const reload = vi.spyOn(router, 'reload').mockImplementation(() => undefined);
        vi.mocked(fetch).mockImplementation(async (url) =>
            String(url).includes('/account/message-recipients/')
                ? ({
                      ok: true,
                      status: 200,
                      json: async () => ({
                          member: { id: 12, name: '作者', avatar_url: '' },
                          relationship: {
                              can_follow: true,
                              can_message: true,
                              following: false,
                              follows_you: false,
                              blocked: false,
                              self: false,
                              message_reason: '',
                          },
                      }),
                  } as Response)
                : ({ ok: true, status: 204 } as Response),
        );
        const message = {
            id: 5,
            subject: '问候',
            body: '<script>纯文本</script>',
            sender: { id: 12, name: '作者', avatar_url: '' },
            recipient: { id: 9, name: '读者', avatar_url: '' },
            read_at: null,
            created_at: '',
        };
        await act(async () =>
            root.render(
                <Messages
                    messages={pageOf([message])}
                    unread_count={1}
                    filters={{ folder: 'inbox', status: '', search: '' }}
                />,
            ),
        );
        await act(async () => button('问候')?.click());
        expect(fetch).toHaveBeenCalledWith('/account/messages/5/read', expect.objectContaining({ method: 'PUT' }));
        expect(container.querySelector('.message-body script')).toBeNull();
        expect(reload).toHaveBeenCalled();
        await act(async () => button(t('common.delete'))?.click());
        expect(vi.mocked(fetch).mock.calls.filter(([, options]) => options?.method === 'DELETE')).toHaveLength(0);
        await act(async () => button(t('common.confirm_delete'))?.click());
        expect(fetch).toHaveBeenCalledWith('/account/messages/5', expect.objectContaining({ method: 'DELETE' }));
    });
    it('导航可选择内置页面和上级菜单，并提交新的导航字段', async () => {
        const transport = vi.spyOn(router, 'post').mockImplementation(() => undefined);
        const items = [
            {
                id: 3,
                label: '社区',
                kind: 'link' as const,
                url: '/',
                href: '/',
                rel: '',
                category_id: null,
                position: 'header' as const,
                sort_order: 0,
                enabled: true,
                open_in_new_tab: false,
                version: 1,
                children_mode: 'manual' as const,
            },
        ];
        await act(async () =>
            root.render(
                <Navigation
                    items={items}
                    categories={[]}
                    staticOptions={[{ key: 'messages', label: '站内信', url: '/account/messages' }]}
                />,
            ),
        );
        await fill('#nav-label', '我的消息');
        await fill('#nav-kind', 'static');
        await fill('#nav-static', 'messages');
        await fill('#nav-parent', '3');
        await submit('.admin-form');
        expect(transport.mock.calls[0]?.[1]).toMatchObject({
            kind: 'static',
            static_key: 'messages',
            parent_id: 3,
            page_id: null,
            category_id: null,
            url: '',
        });
    });
});

describe('后台侧栏模块设置', () => {
    const selectors = ['#site-show-active-users', '#site-show-popular-posts', '#site-show-latest-comments'];
    function toggles() {
        return selectors.map((selector) => container.querySelector<HTMLInputElement>(selector)!);
    }

    it('旧配置默认开启，可提交全部关闭；失败保留选择，成功同步状态与版本', async () => {
        const transport = vi.spyOn(router, 'put').mockImplementation(() => undefined);
        await act(async () => root.render(<Settings settings={settings} siteURL="https://example.test" />));
        expect(toggles().map((input) => input.checked)).toEqual([true, true, true]);
        for (const input of toggles()) {
            await act(async () => input.click());
        }
        await submit();
        expect(transport.mock.calls[0]?.[0]).toBe('/admin/settings');
        expect(transport.mock.calls[0]?.[1]).toMatchObject({
            show_active_users: false,
            show_popular_posts: false,
            show_latest_comments: false,
            version: 3,
        });
        expect(transport.mock.calls[0]?.[1]).not.toHaveProperty('require_email_verification');
        expect(transport.mock.calls[0]?.[1]).not.toHaveProperty('current_password');
        await act(async () => {
            await transport.mock.calls[0]?.[2]?.onError?.({ version: '配置已更新，请刷新后重试。' });
        });
        expect(container.querySelector('[role="alert"]')?.textContent).toContain('配置已更新');
        expect(toggles().map((input) => input.checked)).toEqual([false, false, false]);
        const saved = {
            ...settings,
            show_active_users: true,
            show_popular_posts: false,
            show_latest_comments: true,
            version: 4,
        };
        await act(async () => {
            await transport.mock.calls[0]?.[2]?.onSuccess?.({ props: { settings: saved } } as unknown as Page);
        });
        expect(toggles().map((input) => input.checked)).toEqual([true, false, true]);
        expect(container.querySelector('[role="alert"]')).toBeNull();
        await submit();
        expect(transport.mock.calls[1]?.[1]).toMatchObject({
            show_active_users: true,
            show_popular_posts: false,
            show_latest_comments: true,
            version: 4,
        });
    });

    it('读取已保存的关闭状态，单独修改一个开关保留另外两个值', async () => {
        const transport = vi.spyOn(router, 'put').mockImplementation(() => undefined);
        await act(async () =>
            root.render(
                <Settings
                    settings={{
                        ...settings,
                        show_active_users: false,
                        show_popular_posts: true,
                        show_latest_comments: false,
                    }}
                    siteURL="https://example.test"
                />,
            ),
        );
        expect(toggles().map((input) => input.checked)).toEqual([false, true, false]);
        await act(async () => toggles()[1]!.click());
        await submit();
        expect(transport.mock.calls[0]?.[1]).toMatchObject({
            show_active_users: false,
            show_popular_posts: false,
            show_latest_comments: false,
        });
    });

    it('只读管理员可查看开关状态，不能修改或提交', async () => {
        const transport = vi.spyOn(router, 'put').mockImplementation(() => undefined);
        state.props.auth.user!.is_admin = false;
        state.props.auth.user!.admin_permissions = ['settings.view'];
        await act(async () => root.render(<Settings settings={settings} siteURL="https://example.test" />));
        for (const input of toggles()) {
            expect(input.matches(':disabled')).toBe(true);
            await act(async () => input.click());
            expect(input.checked).toBe(true);
        }
        await submit();
        expect(transport).not.toHaveBeenCalled();
    });
});
