import { Link, useForm } from '@inertiajs/react';
import { t } from '@/i18n';
import AdminLayout from '@/layouts/AdminLayout';
import AdminFormErrors from '@/components/AdminFormErrors';
import { useAdminPermission } from '@/components/AdminCan';
import RichTextEditor from '@/components/RichTextEditor';
import type { ContentPage } from '@/types/site';

function Editor({ page, content_html }: { page: ContentPage | null; content_html: string }) {
    const canManage = useAdminPermission('pages.manage');
    const values = (item: ContentPage | null, html: string) => ({
        title: item?.title ?? '',
        slug: item?.slug ?? '',
        body: html,
        body_format: 'html',
        summary: item?.summary ?? '',
        status: item?.status ?? 'draft',
        seo_title: item?.seo_title ?? '',
        seo_description: item?.seo_description ?? '',
        seo_noindex: item?.seo_noindex ?? false,
        version: item?.version ?? 1,
    });
    const form = useForm(values(page, content_html || '<p></p>'));
    return (
        <form
            className="admin-form"
            onSubmit={(event) => {
                event.preventDefault();
                if (!canManage) return;
                const options = {
                    preserveScroll: true,
                    onSuccess: (response: { props: Record<string, unknown> }) => {
                        const saved = values(response.props.page as ContentPage, response.props.content_html as string);
                        form.setData(saved);
                        form.setDefaults(saved);
                    },
                };
                if (page) form.put(`/admin/pages/${page.id}`, options);
                else form.post('/admin/pages', options);
            }}
        >
            <fieldset className="admin-form-fields" disabled={!canManage || form.processing}>
                <AdminFormErrors errors={form.errors} />
                <section className="admin-card admin-settings-section">
                    {!canManage && <p className="community-note">{t('access.read_only')}</p>}
                    <div className="field">
                        <label htmlFor="page-title">{t('pages.name')}</label>
                        <input
                            id="page-title"
                            required
                            maxLength={255}
                            value={form.data.title}
                            onChange={(e) => form.setData('title', e.target.value)}
                        />
                    </div>
                    <div className="field">
                        <label htmlFor="page-slug">{t('pages.slug')}</label>
                        <input
                            id="page-slug"
                            required
                            pattern="[a-z0-9]+(-[a-z0-9]+)*"
                            maxLength={100}
                            readOnly={Boolean(page?.published_at)}
                            value={form.data.slug}
                            onChange={(e) => form.setData('slug', e.target.value)}
                        />
                        <small>{page?.published_at ? t('pages.slug_locked') : t('pages.slug_hint')}</small>
                    </div>
                    <div className="field">
                        <label htmlFor="body">{t('editor.body')}</label>
                        <RichTextEditor
                            value={form.data.body}
                            onChange={(value) => form.setData('body', value)}
                            disabled={!canManage || form.processing}
                            error={form.errors.body}
                        />
                    </div>
                    <div className="field">
                        <label htmlFor="page-summary">{t('pages.summary')}</label>
                        <textarea
                            id="page-summary"
                            rows={3}
                            maxLength={300}
                            value={form.data.summary}
                            onChange={(e) => form.setData('summary', e.target.value)}
                        />
                    </div>
                    <div className="field">
                        <label htmlFor="page-status">{t('common.status')}</label>
                        <select
                            id="page-status"
                            value={form.data.status}
                            onChange={(e) => form.setData('status', e.target.value as ContentPage['status'])}
                        >
                            <option value="draft">{t('common.draft')}</option>
                            <option value="published">{t('common.published')}</option>
                        </select>
                    </div>
                </section>
                <section className="admin-card admin-settings-section">
                    <h2>{t('settings.seo_heading')}</h2>
                    <div className="field">
                        <label htmlFor="page-seo-title">{t('pages.seo_title')}</label>
                        <input
                            id="page-seo-title"
                            maxLength={70}
                            value={form.data.seo_title}
                            onChange={(e) => form.setData('seo_title', e.target.value)}
                        />
                    </div>
                    <div className="field">
                        <label htmlFor="page-seo-description">{t('pages.seo_description')}</label>
                        <textarea
                            id="page-seo-description"
                            rows={3}
                            maxLength={200}
                            value={form.data.seo_description}
                            onChange={(e) => form.setData('seo_description', e.target.value)}
                        />
                    </div>
                    <label className="admin-check">
                        <input
                            type="checkbox"
                            checked={form.data.seo_noindex}
                            onChange={(e) => form.setData('seo_noindex', e.target.checked)}
                        />
                        <span>{t('pages.noindex')}</span>
                    </label>
                </section>
            </fieldset>
            <div className="admin-savebar">
                <Link href="/admin/pages">{t('pages.back')}</Link>
                <div className="button-row">
                    {page?.status === 'published' && <Link href={page.url}>{t('pages.view')}</Link>}
                    {canManage && (
                        <button className="button" disabled={form.processing}>
                            {form.processing ? t('common.saving') : t('pages.save')}
                        </button>
                    )}
                </div>
            </div>
        </form>
    );
}
export default function PageEditor(props: { page: ContentPage | null; content_html: string }) {
    return (
        <AdminLayout title={props.page ? t('pages.edit') : t('pages.create')} description={t('pages.description')}>
            <Editor key={props.page?.id ?? 'new'} {...props} />
        </AdminLayout>
    );
}
