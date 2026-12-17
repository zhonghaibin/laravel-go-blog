// @vitest-environment jsdom
import { act } from 'react';
import type { ReactNode } from 'react';
import { createRoot } from 'react-dom/client';
import type { Root } from 'react-dom/client';
import { beforeEach, afterEach, describe, expect, it, vi } from 'vite-plus/test';
import { router } from '@inertiajs/react';
import Albums from '@/pages/Admin/Albums';
import AlbumEditor from '@/pages/Admin/AlbumEditor';
import Gallery from '@/pages/Albums/Index';
import GalleryAlbum from '@/pages/Albums/Show';
import AlbumUpload from '@/components/AlbumUpload';
import PhotoImage from '@/components/PhotoImage';
import Navigation from '@/pages/Admin/Navigation';
import NavigationMenuControl from '@/components/NavigationMenuControl';
import { t } from '@/i18n';
import type { Album, GalleryPhoto, Photo, Paginated, SharedProps } from '@/types/site';

const state = vi.hoisted(() => ({ props: {} as SharedProps }));
vi.mock('@inertiajs/react', async (original) => ({
    ...(await original<typeof import('@inertiajs/react')>()),
    usePage: () => ({ props: state.props, url: '/admin/albums/5' }),
    Link: ({
        href,
        children,
        ...props
    }: {
        href: string;
        children: ReactNode;
        className?: string;
        'aria-label'?: string;
    }) => (
        <a href={href} className={props.className} aria-label={props['aria-label']}>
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
vi.mock('@/layouts/SiteLayout', () => ({
    default: ({ children }: { children: ReactNode }) => <main>{children}</main>,
}));
const album: Album = {
    id: 5,
    title: '旅行',
    description: '<script>原样文本</script>',
    status: 'published',
    sort_order: 3,
    version: 4,
    created_at: '',
    updated_at: '',
    photos_count: 2,
    cover_url: '/media/photos/10',
    url: '/albums/5',
};
const photos: GalleryPhoto[] = [
    {
        id: 10,
        title: '山间',
        alt_text: '远山与云',
        caption: '<b>文本说明</b>',
        width: 640,
        height: 480,
        url: '/media/photos/10',
    },
    { id: 11, title: '海边', alt_text: '海浪', caption: '', width: 640, height: 480, url: '/media/photos/11' },
];
const photo: Photo = {
    ...photos[0]!,
    album_id: 5,
    mime_type: 'image/png',
    size: 100,
    sort_order: 0,
    is_visible: true,
    version: 7,
    created_at: '',
    updated_at: '',
};
function page<T>(data: T[]): Paginated<T> {
    return { data, total: data.length, current_page: 1, last_page: 1, prev_page_url: null, next_page_url: null };
}
let root: Root;
let container: HTMLDivElement;
function button(text: string) {
    const found = [...container.querySelectorAll('button')].find((item) => item.textContent === text);
    if (!found) throw new Error('Missing button: ' + text);
    return found;
}
async function submit(selector: string) {
    await act(async () => {
        container.querySelector(selector)?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    });
}
async function choose(files: File[]) {
    await act(async () => {
        const input = container.querySelector<HTMLInputElement>('input[type="file"]')!;
        Object.defineProperty(input, 'files', { configurable: true, value: files });
        input.dispatchEvent(new Event('change', { bubbles: true }));
    });
}

beforeEach(() => {
    Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
    state.props = { auth: { user: { id: 1, name: '管理员', is_admin: true, email_verified: true } } };
    container = document.createElement('div');
    document.body.appendChild(container);
    root = createRoot(container);
    vi.spyOn(window, 'confirm').mockReturnValue(true);
    Object.defineProperty(HTMLDialogElement.prototype, 'showModal', {
        configurable: true,
        value: function (this: HTMLDialogElement) {
            this.setAttribute('open', '');
        },
    });
    Object.defineProperty(HTMLDialogElement.prototype, 'close', {
        configurable: true,
        value: function (this: HTMLDialogElement) {
            this.removeAttribute('open');
        },
    });
    const OriginalURL = URL;
    vi.stubGlobal(
        'URL',
        class extends OriginalURL {
            static createObjectURL = vi.fn(() => 'blob:test');
            static revokeObjectURL = vi.fn();
        },
    );
});
afterEach(async () => {
    await act(async () => root.unmount());
    container.remove();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
});

describe('后台相册与前台图片展示', () => {
    it('前台相册展示封面、数量与详情链接，简介以文本显示', async () => {
        await act(async () => root.render(<Gallery albums={page([album])} filters={{ search: '' }} />));
        expect(container.querySelector('a[href="/albums/5"]')).not.toBeNull();
        expect(container.querySelector('img')?.getAttribute('src')).toBe('/media/photos/10');
        expect(container.textContent).toContain(t('albums.photo_count', { count: 2 }));
        expect(container.querySelector('script')).toBeNull();
        expect(container.textContent).toContain('<script>原样文本</script>');
    });
    it('前台没有相册和图片时显示空态', async () => {
        await act(async () => root.render(<Gallery albums={page([])} filters={{ search: '' }} />));
        expect(container.textContent).toContain(t('albums.empty'));
        await act(async () => root.render(<GalleryAlbum album={album} photos={page([])} />));
        expect(container.textContent).toContain(t('albums.no_photos'));
        expect(container.querySelector('dialog')).toBeNull();
    });
    it('图片可放大预览，通过键盘切换并关闭，恢复页面滚动', async () => {
        await act(async () => root.render(<GalleryAlbum album={album} photos={page(photos)} />));
        await act(async () => container.querySelector<HTMLButtonElement>('.gallery-photo-button')?.click());
        const dialog = container.querySelector('dialog')!;
        expect(dialog.hasAttribute('open')).toBe(true);
        expect(document.body.style.overflow).toBe('hidden');
        expect(dialog.querySelector('img')?.getAttribute('alt')).toBe('远山与云');
        expect(dialog.querySelector('b')).toBeNull();
        await act(async () => dialog.dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true })));
        expect(dialog.querySelector('h2')?.textContent).toBe('海边');
        expect(button(t('albums.next')).disabled).toBe(true);
        await act(async () => dialog.dispatchEvent(new Event('cancel', { cancelable: true })));
        expect(container.querySelector('dialog')).toBeNull();
        expect(document.body.style.overflow).toBe('');
    });
    it('图片加载失败时可重试', async () => {
        await act(async () => root.render(<PhotoImage url="/media/photos/1" alt="图片" retryable />));
        await act(async () => container.querySelector('img')?.dispatchEvent(new Event('error')));
        expect(container.textContent).toContain(t('albums.load_failed'));
        await act(async () => button(t('albums.retry')).click());
        expect(container.querySelector('img')?.getAttribute('src')).toBe('/media/photos/1');
    });
    it('删除相册需要确认，提交当前版本', async () => {
        const transport = vi.spyOn(router, 'delete').mockImplementation(() => undefined);
        await act(async () => root.render(<Albums albums={page([album])} filters={{ search: '', status: '' }} />));
        vi.mocked(window.confirm).mockReturnValueOnce(false);
        await submit('td form');
        const options = transport.mock.calls[0]?.[1];
        expect(options?.onBefore?.({} as never)).toBe(false);
        expect(window.confirm).toHaveBeenCalledWith(t('albums.delete_warning', { title: album.title }));
        vi.mocked(window.confirm).mockReturnValueOnce(true);
        expect(options?.onBefore?.({} as never)).toBe(true);
        expect(transport).toHaveBeenCalledWith('/admin/albums/5', expect.objectContaining({ data: { version: '4' } }));
    });
    it('相册表单提交状态、排序和版本，图片编辑使用图片自身版本', async () => {
        const transport = vi.spyOn(router, 'put').mockImplementation(() => undefined);
        await act(async () => root.render(<AlbumEditor album={album} photos={page([photo])} />));
        await submit('section.admin-card form');
        expect(transport).toHaveBeenCalledWith(
            '/admin/albums/5',
            expect.objectContaining({ title: '旅行', status: 'published', version: '4', sort_order: '3' }),
            expect.any(Object),
        );
        await submit('.admin-photo-card details form');
        expect(transport).toHaveBeenLastCalledWith(
            '/admin/albums/5/photos/10',
            expect.objectContaining({ version: '7', is_visible: '1' }),
            expect.any(Object),
        );
    });
    it('只有查看权限时隐藏上传、删除和保存操作', async () => {
        state.props.auth.user = { id: 2, name: '只读管理员', is_admin: false, admin_permissions: ['albums.view'] };
        await act(async () => root.render(<AlbumEditor album={album} photos={page([photo])} />));
        expect(container.querySelector('input[type="file"]')).toBeNull();
        expect(container.querySelector('form[method="delete"]')).toBeNull();
        expect(
            [...container.querySelectorAll('button')].some((item) => item.textContent === t('common.save_changes')),
        ).toBe(false);
        expect(container.querySelector('fieldset')?.disabled).toBe(true);
    });
    it('批量图片数量或大小超限时阻止提交', async () => {
        const transport = vi.spyOn(router, 'post').mockImplementation(() => undefined);
        await act(async () => root.render(<AlbumUpload albumID={5} />));
        await choose(Array.from({ length: 9 }, () => new File(['png'], 'image.png', { type: 'image/png' })));
        expect(container.textContent).toContain(t('albums.select_error'));
        expect(button(t('albums.upload')).disabled).toBe(true);
        await choose([new File([new Uint8Array(5 * 1024 * 1024 + 1)], 'large.png', { type: 'image/png' })]);
        await submit('form');
        expect(transport).not.toHaveBeenCalled();
    });
    it('上传发送文件并防止重复提交，成功后清空选择与预览', async () => {
        const transport = vi.spyOn(router, 'post').mockImplementation(() => undefined);
        await act(async () => root.render(<AlbumUpload albumID={5} />));
        const file = new File(['png'], 'image.png', { type: 'image/png' });
        await choose([file]);
        expect(container.querySelector('.album-upload-previews img')).not.toBeNull();
        await act(async () => {
            container.querySelector('form')?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
            container.querySelector('form')?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
        });
        expect(transport).toHaveBeenCalledTimes(1);
        expect(transport).toHaveBeenCalledWith(
            '/admin/albums/5/photos',
            { photos: [file] },
            expect.objectContaining({ forceFormData: true }),
        );
        await act(async () => {
            await transport.mock.calls[0]?.[2]?.onSuccess?.({} as never);
            transport.mock.calls[0]?.[2]?.onFinish?.({} as never);
        });
        expect(container.querySelector('.album-upload-previews img')).toBeNull();
        expect(button(t('albums.upload')).disabled).toBe(true);
        expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:test');
    });
    it('导航管理可选择相册内置入口', async () => {
        await act(async () =>
            root.render(
                <Navigation
                    items={[]}
                    categories={[]}
                    menus={[]}
                    staticOptions={[{ key: 'albums', label: '相册', url: '/albums' }]}
                />,
            ),
        );
        const select = container.querySelector<HTMLSelectElement>('#nav-kind')!;
        await act(async () => {
            const setter = Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, 'value')?.set;
            setter?.call(select, 'static');
            select.dispatchEvent(new Event('change', { bubbles: true }));
        });
        expect(container.querySelector('option[value="albums"]')?.textContent).toBe('相册');
    });
});

describe('导航前台显示开关', () => {
    it('提交期间阻止重复切换，服务端刷新后显示最新状态', async () => {
        let resolveResponse!: (response: Response) => void;
        const transport = vi.fn(
            () =>
                new Promise<Response>((resolve) => {
                    resolveResponse = resolve;
                }),
        );
        vi.stubGlobal('fetch', transport);
        const reload = vi.spyOn(router, 'reload').mockImplementation(() => undefined);
        const menu = { position: 'header', enabled: true, version: 4, items: [] };
        await act(async () => root.render(<NavigationMenuControl menu={menu} />));
        const toggle = container.querySelector<HTMLButtonElement>('[role="switch"]')!;
        expect(toggle.getAttribute('aria-checked')).toBe('true');
        expect(toggle.getAttribute('aria-label')).toBe(
            t('navigation.menu_visibility_label', { position: t('navigation.header') }),
        );
        await act(async () => {
            toggle.click();
            toggle.click();
        });
        expect(transport).toHaveBeenCalledTimes(1);
        expect(toggle.disabled).toBe(true);
        expect(toggle.getAttribute('aria-checked')).toBe('true');
        expect(transport).toHaveBeenCalledWith(
            '/admin/navigation-menus/header',
            expect.objectContaining({
                method: 'PUT',
                body: JSON.stringify({ version: 4, enabled: false, menus: [] }),
            }),
        );
        await act(async () => resolveResponse({ ok: true, status: 200, json: async () => ({}) } as Response));
        expect(reload).toHaveBeenCalledWith({ only: ['menus', 'items'] });
        await act(async () => root.render(<NavigationMenuControl menu={{ ...menu, enabled: false, version: 5 }} />));
        expect(toggle.getAttribute('aria-checked')).toBe('false');
        expect(toggle.textContent).toBe(t('navigation.menu_hidden'));
    });

    it('保存失败保留原显示状态，并提供错误提示与刷新操作', async () => {
        vi.stubGlobal(
            'fetch',
            vi.fn(async () => ({
                ok: false,
                status: 409,
                json: async () => ({ message: '导航已更新，请刷新后重试。' }),
            })),
        );
        const reload = vi.spyOn(router, 'reload').mockImplementation(() => undefined);
        await act(async () =>
            root.render(<NavigationMenuControl menu={{ position: 'footer', enabled: false, version: 2, items: [] }} />),
        );
        const toggle = container.querySelector<HTMLButtonElement>('[role="switch"]')!;
        await act(async () => toggle.click());
        expect(toggle.getAttribute('aria-checked')).toBe('false');
        expect(toggle.disabled).toBe(false);
        expect(container.querySelector('[role="alert"]')?.textContent).toContain('导航已更新，请刷新后重试。');
        expect(reload).not.toHaveBeenCalled();
        await act(async () => button(t('common.reload')).click());
        expect(reload).toHaveBeenCalledWith({ only: ['menus', 'items'] });
    });
});
