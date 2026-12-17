import { createContext, useCallback, useContext, useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { usePage } from '@inertiajs/react';
import type { SharedProps } from '@/types/site';
import { communityRequest, csrfHeaders } from '@/components/communityRequest';

type Connection = 'disabled' | 'connecting' | 'connected' | 'disconnected';
const CommunityContext = createContext({ unread: 0, connection: 'disabled' as Connection, refreshUnread: () => {} });
export const useCommunity = () => useContext(CommunityContext);

export default function CommunityProvider({ children }: { children: ReactNode }) {
    const { auth, site, realtime } = usePage<SharedProps>().props;
    const userID = auth?.user?.id;
    const allowed = Boolean(userID && (!site?.require_email_verification || auth?.user?.email_verified));
    const [unread, setUnread] = useState(0);
    const [revision, setRevision] = useState(0);
    const [connection, setConnection] = useState<Connection>('disabled');
    const refreshUnread = useCallback(() => setRevision((value) => value + 1), []);
    useEffect(() => {
        if (!allowed) {
            setUnread(0);
            return;
        }
        const controller = new AbortController();
        void communityRequest<{ unread_count: number }>('/account/unread-messages', 'GET', undefined, controller.signal)
            .then((data) => {
                if (!controller.signal.aborted) setUnread(data.unread_count);
            })
            .catch(() => {});
        return () => controller.abort();
    }, [userID, allowed, revision]);
    useEffect(() => {
        const onRead = () => refreshUnread();
        window.addEventListener('messages:changed', onRead);
        return () => window.removeEventListener('messages:changed', onRead);
    }, [refreshUnread]);
    useEffect(() => {
        if (!allowed || !realtime?.enabled) {
            setConnection('disabled');
            return;
        }
        let disposed = false;
        let disconnect: (() => void) | undefined;
        setConnection('connecting');
        void Promise.all([import('laravel-echo'), import('pusher-js')])
            .then(([{ default: Echo }, { default: Pusher }]) => {
                if (disposed) return;
                const client = new Pusher(realtime.key, {
                    cluster: '',
                    wsHost: realtime.host,
                    wsPort: realtime.port,
                    wssPort: realtime.port,
                    forceTLS: realtime.scheme === 'https',
                    enabledTransports: ['ws', 'wss'],
                    channelAuthorization: {
                        endpoint: '/broadcasting/auth',
                        transport: 'ajax',
                        headersProvider: csrfHeaders,
                    },
                });
                const echo = new Echo({ broadcaster: 'reverb', key: realtime.key, client });
                disconnect = () => echo.disconnect();
                client.connection.bind('state_change', ({ current }: { current: string }) => {
                    if (!disposed && current === 'connected') {
                        refreshUnread();
                        window.dispatchEvent(new Event('inbox:changed'));
                    }
                    if (!disposed)
                        setConnection(
                            current === 'connected'
                                ? 'connected'
                                : current === 'connecting'
                                  ? 'connecting'
                                  : 'disconnected',
                        );
                });
                echo.private(`users.${userID}`)
                    .listen('.inbox.changed', () => {
                        refreshUnread();
                        window.dispatchEvent(new Event('inbox:changed'));
                    })
                    .listen('.like.changed', (detail: { target_type: string; target_id: number }) => {
                        window.dispatchEvent(new CustomEvent('like:changed', { detail }));
                    })
                    .error(() => {
                        if (!disposed) setConnection('disconnected');
                    });
            })
            .catch(() => {
                if (!disposed) setConnection('disconnected');
            });
        return () => {
            disposed = true;
            disconnect?.();
        };
    }, [
        allowed,
        userID,
        realtime?.enabled,
        realtime?.key,
        realtime?.host,
        realtime?.port,
        realtime?.scheme,
        refreshUnread,
    ]);
    return (
        <CommunityContext.Provider value={{ unread, connection, refreshUnread }}>{children}</CommunityContext.Provider>
    );
}
