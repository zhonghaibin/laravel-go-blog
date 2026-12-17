import { Form, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { t } from '@/i18n';
import AdminCan, { useAdminPermission } from '@/components/AdminCan';
import AdminLayout from '@/layouts/AdminLayout';
import AdminFormErrors from '@/components/AdminFormErrors';
import NavigationPagePicker from '@/components/NavigationPagePicker';
import NavigationMenuControl from '@/components/NavigationMenuControl';
import type { NavigationMenu } from '@/components/NavigationMenuControl';
import type { Category, NavigationItem } from '@/types/site';

type StaticOption = { key: string; label: string; url: string };
type Props = {
    items: NavigationItem[];
    categories: Category[];
    menus?: NavigationMenu[];
    staticOptions?: StaticOption[];
};
function values(item?: NavigationItem) {
    return {
        label: item?.label ?? '',
        kind: item?.kind ?? 'link',
        url: item?.url ?? '/',
        category_id: item?.category_id?.toString() ?? '',
        page_id: item?.page_id?.toString() ?? '',
        static_key: item?.static_key ?? '',
        parent_id: item?.parent_id?.toString() ?? '',
        children_mode: item?.children_mode ?? 'manual',
        position: item?.position ?? 'header',
        sort_order: item?.sort_order ?? 0,
        enabled: item?.enabled ?? true,
        open_in_new_tab: item?.open_in_new_tab ?? false,
        version: item?.version ?? 1,
    };
}
function NavigationForm({ item, items, categories, staticOptions = [] }: Props & { item?: NavigationItem }) {
    const form = useForm(values(item));
    const hasChildren = item && items.some((candidate) => candidate.parent_id === item.id);
    return (
        <form
            className="admin-form"
            onSubmit={(event) => {
                event.preventDefault();
                form.transform((data) => ({
                    ...data,
                    category_id: data.kind === 'category' && data.category_id ? Number(data.category_id) : null,
                    page_id: data.kind === 'page' && data.page_id ? Number(data.page_id) : null,
                    static_key: data.kind === 'static' ? data.static_key : '',
                    parent_id: data.parent_id ? Number(data.parent_id) : null,
                    url: data.kind === 'link' ? data.url : '',
                }));
                form.submit(item ? 'put' : 'post', item ? `/admin/navigation/${item.id}` : '/admin/navigation', {
                    preserveScroll: true,
                    onSuccess: (page) => {
                        if (!item) {
                            form.reset();
                            return;
                        }
                        const saved = (page.props.items as NavigationItem[] | undefined)?.find(
                            (candidate) => candidate.id === item.id,
                        );
                        if (saved) {
                            const data = values(saved);
                            form.setData(data);
                            form.setDefaults(data);
                        }
                    },
                });
            }}
        >
            <fieldset disabled={form.processing} className="admin-form-fields">
                <AdminFormErrors errors={form.errors} />
                {form.errors.version && (
                    <button type="button" className="text-button" onClick={() => window.location.reload()}>
                        {t('common.reload')}
                    </button>
                )}
                <div className="field">
                    <label htmlFor="nav-label">{t('navigation.name')}</label>
                    <input
                        id="nav-label"
                        required
                        maxLength={50}
                        value={form.data.label}
                        onChange={(e) => form.setData('label', e.target.value)}
                    />
                </div>
                <div className="admin-form-grid">
                    <div className="field">
                        <label htmlFor="nav-kind">{t('navigation.link_type')}</label>
                        <select
                            id="nav-kind"
                            value={form.data.kind}
                            onChange={(e) => form.setData('kind', e.target.value as NavigationItem['kind'])}
                        >
                            <option value="link">{t('navigation.custom_link')}</option>
                            <option value="category">{t('posts.category_filter')}</option>
                            <option value="page">{t('navigation.page')}</option>
                            <option value="static">{t('navigation.static')}</option>
                        </select>
                    </div>
                    <div className="field">
                        <label htmlFor="nav-position">{t('navigation.position')}</label>
                        <select
                            id="nav-position"
                            value={form.data.position}
                            onChange={(e) => {
                                form.setData('position', e.target.value as NavigationItem['position']);
                                form.setData('parent_id', '');
                            }}
                        >
                            <option value="header">{t('navigation.header')}</option>
                            <option value="footer">{t('navigation.footer')}</option>
                        </select>
                    </div>
                </div>
                {form.data.kind === 'category' ? (
                    <div className="field">
                        <label htmlFor="nav-category">{t('navigation.category')}</label>
                        <select
                            id="nav-category"
                            required
                            value={form.data.category_id}
                            onChange={(e) => form.setData('category_id', e.target.value)}
                        >
                            <option value="">{t('navigation.select_category')}</option>
                            {categories?.map((category) => (
                                <option key={category.id} value={category.id}>
                                    {category.name}
                                    {category.is_visible ? '' : t('common.hidden_parentheses')}
                                </option>
                            ))}
                        </select>
                        <small>{t('navigation.category_hint')}</small>
                    </div>
                ) : form.data.kind === 'page' ? (
                    <NavigationPagePicker
                        value={form.data.page_id}
                        onChange={(value) => form.setData('page_id', value)}
                    />
                ) : form.data.kind === 'static' ? (
                    <div className="field">
                        <label htmlFor="nav-static">{t('navigation.static')}</label>
                        <select
                            id="nav-static"
                            required
                            value={form.data.static_key}
                            onChange={(e) => form.setData('static_key', e.target.value)}
                        >
                            <option value="">{t('navigation.select_static')}</option>
                            {staticOptions.map((option) => (
                                <option key={option.key} value={option.key}>
                                    {option.label}
                                </option>
                            ))}
                        </select>
                    </div>
                ) : (
                    <div className="field">
                        <label htmlFor="nav-url">{t('common.link_url')}</label>
                        <input
                            id="nav-url"
                            required
                            maxLength={2000}
                            placeholder={t('navigation.url_placeholder')}
                            value={form.data.url}
                            onChange={(e) => form.setData('url', e.target.value)}
                        />
                        <small>{t('navigation.url_hint')}</small>
                    </div>
                )}
                <div className="field">
                    <label htmlFor="nav-parent">{t('navigation.parent')}</label>
                    <select
                        id="nav-parent"
                        value={form.data.parent_id}
                        disabled={Boolean(hasChildren)}
                        onChange={(e) => {
                            form.setData('parent_id', e.target.value);
                            if (e.target.value && form.data.children_mode === 'categories')
                                form.setData('children_mode', 'none');
                        }}
                    >
                        <option value="">{t('navigation.root')}</option>
                        {items
                            .filter(
                                (candidate) =>
                                    !candidate.parent_id &&
                                    candidate.id !== item?.id &&
                                    candidate.position === form.data.position &&
                                    (candidate.children_mode ?? 'manual') === 'manual',
                            )
                            .map((candidate) => (
                                <option key={candidate.id} value={candidate.id}>
                                    {candidate.label}
                                </option>
                            ))}
                    </select>
                    <small>{t('navigation.depth_hint')}</small>
                </div>
                <div className="field">
                    <label htmlFor="nav-children">{t('navigation.children_mode')}</label>
                    <select
                        id="nav-children"
                        disabled={Boolean(hasChildren)}
                        value={form.data.children_mode}
                        onChange={(e) =>
                            form.setData('children_mode', e.target.value as 'manual' | 'none' | 'categories')
                        }
                    >
                        <option value="manual">{t('navigation.children_manual')}</option>
                        <option value="none">{t('navigation.children_none')}</option>
                        {!form.data.parent_id && (
                            <option value="categories">{t('navigation.children_categories')}</option>
                        )}
                    </select>
                    {hasChildren && <small>{t('navigation.move_children_first')}</small>}
                </div>
                <div className="field">
                    <label htmlFor="nav-sort">{t('common.sort_order')}</label>
                    <input
                        id="nav-sort"
                        type="number"
                        required
                        min={0}
                        max={10000}
                        value={form.data.sort_order}
                        onChange={(e) => form.setData('sort_order', Number(e.target.value))}
                    />
                </div>
                <label className="admin-check">
                    <input
                        type="checkbox"
                        checked={form.data.enabled}
                        onChange={(e) => form.setData('enabled', e.target.checked)}
                    />
                    {t('navigation.enabled')}
                </label>
                <label className="admin-check">
                    <input
                        type="checkbox"
                        checked={form.data.open_in_new_tab}
                        onChange={(e) => form.setData('open_in_new_tab', e.target.checked)}
                    />
                    {t('navigation.new_tab')}
                </label>
                <button className="button" disabled={form.processing}>
                    {form.processing ? t('common.saving') : item ? t('common.save_changes') : t('navigation.create')}
                </button>
            </fieldset>
        </form>
    );
}
export default function Navigation({ items = [], categories, menus = [], staticOptions = [] }: Props) {
    const canManage = useAdminPermission('navigation.manage');
    const [selectedID, setSelectedID] = useState<number | null>(null);
    const selected = items.find((item) => item.id === selectedID);
    const ordered = (position: string) => {
        const roots = items.filter((item) => item.position === position && !item.parent_id);
        return roots.flatMap((root) => [root, ...items.filter((item) => item.parent_id === root.id)]);
    };
    return (
        <AdminLayout
            title={t('admin.navigation')}
            description={t('navigation.description')}
            actions={
                <AdminCan permission="navigation.manage">
                    <button className="button" onClick={() => setSelectedID(null)}>
                        {t('navigation.create_link')}
                    </button>
                </AdminCan>
            }
        >
            <div className={canManage ? 'admin-split' : 'admin-stack'}>
                <div className="admin-stack">
                    {(['header', 'footer'] as const).map((position) => (
                        <section className="admin-card" key={position}>
                            <div className="admin-card-heading">
                                <h2>{position === 'header' ? t('navigation.header') : t('navigation.footer')}</h2>
                                <span className="field-hint">{t('navigation.sort_hint')}</span>
                            </div>
                            <AdminCan permission="navigation.manage">
                                {menus
                                    .filter((menu) => menu.position === position)
                                    .map((menu) => (
                                        <NavigationMenuControl key={menu.position} menu={menu} />
                                    ))}
                            </AdminCan>
                            {ordered(position).map((item) => (
                                <div
                                    className={`admin-navigation-row ${selectedID === item.id ? 'selected' : ''}`}
                                    style={{ paddingLeft: item.parent_id ? 28 : undefined }}
                                    key={`${item.id}:${item.version}`}
                                >
                                    <span className="admin-nav-order">{item.sort_order}</span>
                                    <div className="admin-navigation-copy">
                                        <strong>
                                            {item.parent_id ? '↳ ' : ''}
                                            {item.label}{' '}
                                            {!item.enabled && (
                                                <span className="admin-default-badge">{t('common.disabled')}</span>
                                            )}
                                        </strong>
                                        <small>
                                            {item.href || item.url}
                                            {item.open_in_new_tab ? t('navigation.new_tab_suffix') : ''}
                                        </small>
                                    </div>
                                    <AdminCan permission="navigation.manage">
                                        <div className="button-row">
                                            <button className="admin-text-link" onClick={() => setSelectedID(item.id)}>
                                                {t('common.edit')}
                                            </button>
                                            <Form
                                                action={`/admin/navigation/${item.id}`}
                                                method="delete"
                                                onBefore={() =>
                                                    window.confirm(
                                                        t('navigation.delete_confirm', { label: item.label }),
                                                    )
                                                }
                                            >
                                                {({ errors, processing }) => (
                                                    <>
                                                        <input type="hidden" name="version" value={item.version} />
                                                        <button className="admin-danger" disabled={processing}>
                                                            {t('common.delete')}
                                                        </button>
                                                        <AdminFormErrors errors={errors} />
                                                    </>
                                                )}
                                            </Form>
                                        </div>
                                    </AdminCan>
                                </div>
                            ))}
                            {!items.some((item) => item.position === position) && (
                                <div className="admin-empty">
                                    <p>{t('navigation.no_links')}</p>
                                </div>
                            )}
                        </section>
                    ))}
                </div>
                <AdminCan permission="navigation.manage">
                    <section className="admin-card admin-form-card">
                        <h2>{selected ? t('navigation.edit') : t('navigation.new')}</h2>
                        <p>{t('navigation.save_hint')}</p>
                        <NavigationForm
                            key={selected?.id ?? 'new'}
                            item={selected}
                            items={items}
                            categories={categories}
                            staticOptions={staticOptions}
                        />
                    </section>
                </AdminCan>
            </div>
        </AdminLayout>
    );
}
