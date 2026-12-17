// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import type { Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vite-plus/test';
import CommunityProvider, { useCommunity } from '@/components/CommunityProvider';
import type { SharedProps } from '@/types/site';
const state = vi.hoisted(() => ({
    props: {} as SharedProps,
    channel: '',
    listeners: {} as Record<string, (data?: unknown) => void>,
    stateChanged: undefined as ((data: { current: string }) => void) | undefined,
    disconnect: vi.fn(),
}));
vi.mock('@inertiajs/react', () => ({ usePage: () => ({ props: state.props }) }));
vi.mock('pusher-js', () => ({
    default: class {
        connection = {
            bind: (_name: string, callback: (data: { current: string }) => void) => {
                state.stateChanged = callback;
            },
        };
    },
}));
vi.mock('laravel-echo', () => ({
    default: class {
        private(name: string) {
            state.channel = name;
            const channel = {
                listen(event: string, callback: (data?: unknown) => void) {
                    state.listeners[event] = callback;
                    return channel;
                },
                error() {
                    return channel;
                },
            };
            return channel;
        }
        disconnect() {
            state.disconnect();
        }
    },
}));
function Probe() {
    const { unread, connection } = useCommunity();
    return (
        <output>
            {unread}:{connection}
        </output>
    );
}
let root: Root;
let container: HTMLDivElement;
beforeEach(() => {
    Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
    state.props = {
        auth: { user: { id: 9, name: '读者', email_verified: true, is_admin: false } },
        site: {
            name: '博客',
            description: '',
            footer_text: '',
            registration_open: true,
            require_email_verification: true,
        },
        realtime: { enabled: true, key: 'public-key', host: 'localhost', port: 8080, scheme: 'http' },
    };
    state.channel = '';
    state.listeners = {};
    state.disconnect.mockClear();
    container = document.createElement('div');
    document.body.appendChild(container);
    root = createRoot(container);
    vi.stubGlobal(
        'fetch',
        vi.fn().mockResolvedValue({ ok: true, status: 200, json: async () => ({ unread_count: 2 }) }),
    );
});
afterEach(async () => {
    await act(async () => root.unmount());
    container.remove();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
});
it('订阅当前用户私有频道，广播更新未读数，切换账号验证状态后断开连接', async () => {
    await act(async () =>
        root.render(
            <CommunityProvider>
                <Probe />
            </CommunityProvider>,
        ),
    );
    await act(async () => {
        await vi.waitFor(() => expect(state.channel).toBe('users.9'));
    });
    await act(async () => state.stateChanged?.({ current: 'connected' }));
    expect(container.textContent).toBe('2:connected');
    vi.mocked(fetch).mockResolvedValueOnce({
        ok: true,
        status: 200,
        json: async () => ({ unread_count: 4 }),
    } as Response);
    await act(async () => state.listeners['.inbox.changed']?.());
    expect(container.textContent).toBe('4:connected');
    vi.mocked(fetch).mockResolvedValueOnce({
        ok: true,
        status: 200,
        json: async () => ({ unread_count: 6 }),
    } as Response);
    await act(async () => state.stateChanged?.({ current: 'disconnected' }));
    await act(async () => state.stateChanged?.({ current: 'connected' }));
    expect(container.textContent).toBe('6:connected');
    state.props.auth.user!.email_verified = false;
    await act(async () =>
        root.render(
            <CommunityProvider>
                <Probe />
            </CommunityProvider>,
        ),
    );
    expect(state.disconnect).toHaveBeenCalledTimes(1);
    expect(container.textContent).toBe('0:disabled');
});
