import { t } from '@/i18n';
import AdminCan, { useAdminPermission } from '@/components/AdminCan';
import { Form, useForm } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import AdminFormErrors from '@/components/AdminFormErrors';
import type { Category } from '@/types/site';

function CategoryForm({ category }: { category?: Category }) {
    const form = useForm({
        name: category?.name ?? '',
        description: category?.description ?? '',
        sort_order: category?.sort_order ?? 0,
        is_visible: category?.is_visible ?? true,
        version: category?.version ?? 1,
    });
    return (
        <form
            className="admin-form"
            onSubmit={(event) => {
                event.preventDefault();
                form.submit(
                    category ? 'put' : 'post',
                    category ? `/admin/categories/${category.id}` : '/admin/categories',
                    {
                        preserveScroll: true,
                        onSuccess: (page) => {
                            if (!category) {
                                form.reset();
                                return;
                            }
                            const saved = (page.props.categories as Category[] | undefined)?.find(
                                (item) => item.id === category.id,
                            );
                            if (saved) {
                                const data = {
                                    name: saved.name,
                                    description: saved.description,
                                    sort_order: saved.sort_order,
                                    is_visible: saved.is_visible,
                                    version: saved.version,
                                };
                                form.setData(data);
                                form.setDefaults(data);
                            }
                        },
                    },
                );
            }}
        >
            <fieldset disabled={form.processing} className="admin-form-fields">
                <AdminFormErrors errors={form.errors} />
                <div className="field">
                    <label htmlFor="category-name">{t('categories.name')}</label>
                    <input
                        id="category-name"
                        required
                        maxLength={50}
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                        placeholder={t('categories.name_placeholder')}
                    />
                </div>
                <div className="field">
                    <label htmlFor="category-description">{t('categories.description_label')}</label>
                    <textarea
                        id="category-description"
                        rows={3}
                        maxLength={300}
                        value={form.data.description}
                        onChange={(e) => form.setData('description', e.target.value)}
                    />
                </div>
                <div className="field">
                    <label htmlFor="category-sort">{t('common.sort_order')}</label>
                    <input
                        id="category-sort"
                        type="number"
                        min={0}
                        max={10000}
                        required
                        value={form.data.sort_order}
                        onChange={(e) => form.setData('sort_order', Number(e.target.value))}
                    />
                    <small>{t('categories.sort_hint')}</small>
                </div>
                <label className="admin-check">
                    <input
                        type="checkbox"
                        checked={form.data.is_visible}
                        disabled={category?.is_default}
                        onChange={(e) => form.setData('is_visible', e.target.checked)}
                    />
                    <span>
                        {t('categories.visible')}
                        {category?.is_default && <small>{t('categories.default_visible_hint')}</small>}
                    </span>
                </label>
                <button className="button" disabled={form.processing}>
                    {form.processing
                        ? t('common.saving')
                        : category
                          ? t('common.save_changes')
                          : t('categories.create')}
                </button>
            </fieldset>
        </form>
    );
}

export default function Categories({ categories }: { categories: Category[] }) {
    const canManage = useAdminPermission('categories.manage');
    const [selectedID, setSelectedID] = useState<number | null>(null);
    const selected = categories?.find((item) => item.id === selectedID);
    return (
        <AdminLayout
            title={t('admin.categories')}
            description={t('categories.description')}
            actions={
                <AdminCan permission="categories.manage">
                    <button className="button" onClick={() => setSelectedID(null)}>
                        {t('categories.create_link')}
                    </button>
                </AdminCan>
            }
        >
            <div className={canManage ? 'admin-split' : 'admin-stack'}>
                <section className="admin-card">
                    <div className="admin-card-heading">
                        <h2>
                            {t('categories.all_spaced')}
                            <span className="count-badge">{categories?.length ?? 0}</span>
                        </h2>
                        <span className="field-hint">{t('categories.count_hint')}</span>
                    </div>
                    <div className="admin-table-wrap">
                        <table className="admin-table">
                            <thead>
                                <tr>
                                    <th>{t('categories.name_description')}</th>
                                    <th>{t('common.article')}</th>
                                    <th>{t('categories.sort_visibility')}</th>
                                    <th>{t('common.actions')}</th>
                                </tr>
                            </thead>
                            <tbody>
                                {categories?.map((category) => (
                                    <tr
                                        key={`${category.id}:${category.version}`}
                                        className={selectedID === category.id ? 'selected' : ''}
                                    >
                                        <td>
                                            <strong>{category.name}</strong>
                                            {category.is_default && (
                                                <span className="admin-default-badge">{t('common.default')}</span>
                                            )}
                                            <small>{category.description || t('categories.empty_description')}</small>
                                        </td>
                                        <td>{category.posts_count ?? 0}</td>
                                        <td>
                                            {category.sort_order}
                                            <small>
                                                {category.is_visible ? t('categories.public') : t('categories.hidden')}
                                            </small>
                                        </td>
                                        <td>
                                            <AdminCan permission="categories.manage">
                                                <div className="button-row">
                                                    <button
                                                        className="admin-text-link"
                                                        onClick={() => setSelectedID(category.id)}
                                                    >
                                                        {t('common.edit')}
                                                    </button>
                                                    {!category.is_default && (
                                                        <Form
                                                            action={`/admin/categories/${category.id}`}
                                                            method="delete"
                                                            onBefore={() =>
                                                                window.confirm(
                                                                    t('categories.delete_confirm', {
                                                                        name: category.name,
                                                                    }),
                                                                )
                                                            }
                                                        >
                                                            {({ processing, errors }) => (
                                                                <>
                                                                    <input
                                                                        type="hidden"
                                                                        name="version"
                                                                        value={category.version}
                                                                    />
                                                                    <button
                                                                        className="admin-danger"
                                                                        disabled={processing}
                                                                    >
                                                                        {t('common.delete')}
                                                                    </button>
                                                                    <AdminFormErrors errors={errors} />
                                                                </>
                                                            )}
                                                        </Form>
                                                    )}
                                                </div>
                                            </AdminCan>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                    {!categories?.length && (
                        <div className="admin-empty">
                            <h3>{t('categories.empty_title')}</h3>
                            <p>{t('categories.empty_hint')}</p>
                        </div>
                    )}
                </section>
                <AdminCan permission="categories.manage">
                    <section className="admin-card admin-form-card">
                        <h2>
                            {selected ? t('categories.edit_title', { name: selected.name }) : t('categories.new_title')}
                        </h2>
                        <p>{t('categories.rename_hint')}</p>
                        <CategoryForm key={selected?.id ?? 'new'} category={selected} />
                    </section>
                </AdminCan>
            </div>
        </AdminLayout>
    );
}
