import { useRef, useState } from 'react';
import { router } from '@inertiajs/react';
import { t } from '@/i18n';
import { communityRequest } from '@/components/communityRequest';
import type { NavigationItem } from '@/types/site';
export type NavigationMenu = { position: string; enabled: boolean; version: number; items: NavigationItem[] };
function node(item: NavigationItem): object {
    return {
        id: item.id,
        label: item.label,
        kind: item.kind,
        url: item.url,
        category_id: item.category_id,
        page_id: item.page_id ?? null,
        static_key: item.static_key ?? '',
        children_mode: item.children_mode ?? 'manual',
        enabled: item.enabled,
        open_in_new_tab: item.open_in_new_tab,
        children: item.children?.map(node) ?? [],
    };
}
export default function NavigationMenuControl({ menu }: { menu: NavigationMenu }) {
    const [busy, setBusy] = useState(false);
    const pending = useRef(false);
    const [error, setError] = useState('');
    const toggle = async () => {
        if (pending.current) return;
        pending.current = true;
        setBusy(true);
        setError('');
        try {
            await communityRequest(`/admin/navigation-menus/${menu.position}`, 'PUT', {
                version: menu.version,
                enabled: !menu.enabled,
                menus: menu.items.map(node),
            });
            router.reload({ only: ['menus', 'items'] });
        } catch (reason) {
            setError(reason instanceof Error ? reason.message : t('community.request_failed'));
        } finally {
            pending.current = false;
            setBusy(false);
        }
    };
    return (
        <div className="menu-control">
            <div className="menu-control-copy">
                <strong>{t('navigation.menu_visibility')}</strong>
                <p id={'menu-visibility-hint-' + menu?.position}>
                    {menu?.enabled ? t('navigation.menu_visible_hint') : t('navigation.menu_hidden_hint')}
                </p>
            </div>
            <button
                className="menu-visibility-toggle"
                type="button"
                role="switch"
                aria-checked={Boolean(menu?.enabled)}
                aria-label={t('navigation.menu_visibility_label', {
                    position: menu?.position === 'header' ? t('navigation.header') : t('navigation.footer'),
                })}
                aria-describedby={'menu-visibility-hint-' + menu?.position}
                aria-busy={busy}
                disabled={busy}
                onClick={() => void toggle()}
            >
                <span className="menu-toggle-track" aria-hidden="true">
                    <span />
                </span>
                <span>
                    {busy
                        ? t('common.saving')
                        : menu?.enabled
                          ? t('navigation.menu_visible')
                          : t('navigation.menu_hidden')}
                </span>
            </button>
            {error && (
                <p className="form-alert" role="alert">
                    {error}{' '}
                    <button
                        type="button"
                        className="text-button"
                        onClick={() => router.reload({ only: ['menus', 'items'] })}
                    >
                        {t('common.reload')}
                    </button>
                </p>
            )}
        </div>
    );
}
