// @vitest-environment jsdom
import { act } from 'react';
import type { ReactNode } from 'react';
import { createRoot } from 'react-dom/client';
import type { Root } from 'react-dom/client';
import { beforeEach, afterEach, describe, expect, it, vi } from 'vite-plus/test';
import { router } from '@inertiajs/react';
import MemberActions from '@/components/MemberActions';
import MessageRecipientPreview from '@/components/MessageRecipientPreview';
import Privacy from '@/pages/Account/Privacy';
import Connections from '@/pages/Account/Connections';
import { t } from '@/i18n';
import type { MemberRelationship, SharedProps } from '@/types/site';

const state = vi.hoisted(() => ({ props: {} as SharedProps }));
vi.mock('@inertiajs/react', async (original) => ({
    ...(await original<typeof import('@inertiajs/react')>()),
    usePage: () => ({ props: state.props, url: '/account/privacy' }),
    Link: ({ href, children }: { href: string; children: ReactNode }) => <a href={href}>{children}</a>,
}));
vi.mock('@/layouts/AccountLayout', () => ({
    default: ({ children }: { children: ReactNode }) => <main>{children}</main>,
}));
let root: Root;
let container: HTMLDivElement;
const member = { id: 2, name: '用户二', avatar_url: '' };
const relationship: MemberRelationship = {
    self: false,
    following: false,
    follows_you: false,
    blocked: false,
    can_follow: true,
    can_message: true,
    message_reason: '',
};
const response = (data: unknown) => ({ ok: true, status: 200, json: async () => data }) as Response;
function button(text: string) {
    const element = Array.from(container.querySelectorAll('button')).find((node) => node.textContent === text);
    if (!element) throw new Error('Missing button: ' + text);
    return element;
}
beforeEach(() => {
    Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
    vi.useFakeTimers();
    state.props = { auth: { user: { id: 1, name: '用户一', is_admin: false, email_verified: true } } };
    container = document.createElement('div');
    document.body.appendChild(container);
    root = createRoot(container);
    document.cookie = 'XSRF-TOKEN=csrf%3Dtoken; path=/';
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(response({ member, relationship })));
});
afterEach(async () => {
    await act(async () => root.unmount());
    container.remove();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
    vi.useRealTimers();
});
describe('关注、拉黑与私信接收范围', () => {
    it('游客显示登录入口，本人不显示关注和拉黑操作', async () => {
        state.props.auth.user = null;
        await act(async () => root.render(<MemberActions member={member} />));
        expect(container.querySelector('a')?.getAttribute('href')).toBe('/login');
        state.props.auth.user = { id: 2, name: '本人', is_admin: false };
        await act(async () => root.render(<MemberActions member={member} />));
        expect(container.querySelector('button')).toBeNull();
        expect(fetch).not.toHaveBeenCalled();
    });
    it('关注成功后更新状态，重复点击只发出一次请求', async () => {
        let resolve: (value: Response) => void = () => {};
        vi.mocked(fetch).mockImplementationOnce(
            () =>
                new Promise((done) => {
                    resolve = done;
                }),
        );
        await act(async () => root.render(<MemberActions member={member} relationship={relationship} />));
        await act(async () => {
            button(t('social.follow')).click();
            button(t('social.follow')).click();
        });
        expect(fetch).toHaveBeenCalledTimes(1);
        expect(fetch).toHaveBeenCalledWith(
            '/members/2/follow',
            expect.objectContaining({
                method: 'POST',
                headers: expect.objectContaining({ 'X-XSRF-TOKEN': 'csrf=token' }),
            }),
        );
        await act(async () => resolve(response({ relationship: { ...relationship, following: true } })));
        expect(button(t('social.unfollow')).disabled).toBe(false);
    });
    it('拉黑需要确认，成功后取消关注并隐藏发信入口，解除后不恢复关注', async () => {
        const blocked = {
            ...relationship,
            blocked: true,
            can_follow: false,
            can_message: false,
            message_reason: 'unavailable',
        };
        vi.mocked(fetch)
            .mockResolvedValueOnce(response({ relationship: blocked }))
            .mockResolvedValueOnce(response({ relationship }));
        await act(async () =>
            root.render(
                <MemberActions
                    member={member}
                    relationship={{ ...relationship, following: true, follows_you: true }}
                />,
            ),
        );
        await act(async () => button(t('social.block')).click());
        expect(fetch).not.toHaveBeenCalled();
        expect(container.textContent).toContain(t('social.block_hint'));
        await act(async () => button(t('social.confirm_block')).click());
        expect(fetch).toHaveBeenLastCalledWith('/members/2/block', expect.objectContaining({ method: 'POST' }));
        expect(container.querySelector('a[href*="recipient"]')).toBeNull();
        await act(async () => button(t('social.unblock')).click());
        expect(fetch).toHaveBeenLastCalledWith('/members/2/block', expect.objectContaining({ method: 'DELETE' }));
        expect(button(t('social.follow'))).toBeDefined();
    });
    it('关注失败保留原关系并显示错误', async () => {
        vi.mocked(fetch).mockResolvedValue({
            ok: false,
            status: 403,
            json: async () => ({ message: '当前无法关注该用户。' }),
        } as Response);
        await act(async () => root.render(<MemberActions member={member} relationship={relationship} />));
        await act(async () => button(t('social.follow')).click());
        expect(button(t('social.follow')).disabled).toBe(false);
        expect(container.querySelector('[role="alert"]')?.textContent).toContain('当前无法关注');
    });
    it('对方关闭私信时不提供发信链接', async () => {
        await act(async () =>
            root.render(
                <MemberActions
                    member={member}
                    relationship={{ ...relationship, can_message: false, message_reason: 'closed' }}
                />,
            ),
        );
        expect(container.textContent).toContain(t('social.reason_closed'));
        expect(container.querySelector('a[href*="recipient"]')).toBeNull();
    });
    it('检查收件权限，遇到互相关注限制时禁止发送', async () => {
        const availability = vi.fn();
        vi.mocked(fetch).mockResolvedValue(
            response({ member, relationship: { ...relationship, can_message: false, message_reason: 'mutual' } }),
        );
        await act(async () => root.render(<MessageRecipientPreview recipientID="2" onAvailability={availability} />));
        expect(availability).toHaveBeenLastCalledWith('2', false);
        await act(async () => {
            await vi.advanceTimersByTimeAsync(250);
        });
        expect(container.textContent).toContain(t('social.reason_mutual'));
        expect(availability).not.toHaveBeenCalledWith('2', true);
    });
    it('关系变更后重新核验收件权限，并立即禁止发送', async () => {
        const availability = vi.fn();
        await act(async () => root.render(<MessageRecipientPreview recipientID="2" onAvailability={availability} />));
        await act(async () => {
            await vi.advanceTimersByTimeAsync(250);
        });
        expect(availability).toHaveBeenLastCalledWith('2', true);
        vi.mocked(fetch).mockResolvedValueOnce(
            response({ member, relationship: { ...relationship, can_message: false, message_reason: 'unavailable' } }),
        );
        await act(async () => {
            window.dispatchEvent(new Event('relationships:changed'));
        });
        expect(availability).toHaveBeenLastCalledWith('2', false);
        await act(async () => {
            await vi.advanceTimersByTimeAsync(250);
        });
        expect(container.textContent).toContain(t('social.reason_unavailable'));
        expect(availability).toHaveBeenLastCalledWith('2', false);
    });
    it('切换收件人后忽略旧请求结果', async () => {
        const availability = vi.fn();
        let oldResolve: (value: Response) => void = () => {};
        vi.mocked(fetch).mockImplementationOnce(
            () =>
                new Promise((done) => {
                    oldResolve = done;
                }),
        );
        await act(async () => root.render(<MessageRecipientPreview recipientID="2" onAvailability={availability} />));
        await act(async () => {
            await vi.advanceTimersByTimeAsync(250);
        });
        vi.mocked(fetch).mockResolvedValueOnce(
            response({
                member: { ...member, id: 3, name: '用户三' },
                relationship: { ...relationship, can_message: false, message_reason: 'closed' },
            }),
        );
        await act(async () => root.render(<MessageRecipientPreview recipientID="3" onAvailability={availability} />));
        await act(async () => {
            await vi.advanceTimersByTimeAsync(250);
        });
        await act(async () => oldResolve(response({ member, relationship })));
        expect(container.textContent).toContain('用户三');
        expect(container.textContent).toContain(t('social.reason_closed'));
        expect(availability).not.toHaveBeenCalledWith('2', true);
        expect(availability).toHaveBeenLastCalledWith('3', false);
    });
    it('私信隐私表单携带当前版本和用户选择', async () => {
        const submit = vi.spyOn(router, 'put').mockImplementation(() => undefined);
        await act(async () => root.render(<Privacy privacy={{ message_privacy: 'everyone', version: 4 }} />));
        await act(async () => container.querySelector<HTMLInputElement>('input[value="following"]')?.click());
        await act(async () =>
            container.querySelector('form')?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true })),
        );
        expect(submit).toHaveBeenCalledWith(
            '/account/privacy',
            expect.objectContaining({ message_privacy: 'following', version: '4' }),
            expect.any(Object),
        );
    });
    it('黑名单列表提供解除拉黑和私信设置入口', async () => {
        const blocked = {
            ...relationship,
            blocked: true,
            can_follow: false,
            can_message: false,
            message_reason: 'unavailable' as const,
        };
        await act(async () =>
            root.render(
                <Connections
                    members={{
                        data: [{ ...member, relationship: blocked }],
                        total: 1,
                        current_page: 1,
                        last_page: 1,
                        prev_page_url: null,
                        next_page_url: null,
                    }}
                    filters={{ tab: 'blocked', search: '' }}
                    counts={{ following: 0, followers: 0, blocked: 1 }}
                />,
            ),
        );
        expect(button(t('social.unblock'))).toBeDefined();
        expect(container.querySelector('a[href="/account/privacy"]')).not.toBeNull();
        expect(container.querySelector('input[name="tab"]')?.getAttribute('value')).toBe('blocked');
    });
});
