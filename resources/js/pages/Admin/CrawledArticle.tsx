import { Form, Link, useForm } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import { useAdminPermission } from '@/components/AdminCan';
import AdminFormErrors from '@/components/AdminFormErrors';
import RichTextEditor from '@/components/RichTextEditor';
import { t } from '@/i18n';
import type { CrawlerSource, CrawledArticle, Category } from '@/types/site';
function ArticleContent({
    source,
    article,
    categories,
}: {
    source: CrawlerSource;
    article: CrawledArticle;
    categories: Category[];
}) {
    const canManage = useAdminPermission('crawlers.manage');
    const canManagePosts = useAdminPermission('posts.manage');
    const canImport = canManage && canManagePosts;
    const endpoint = '/admin/crawlers/' + source?.id + '/articles/' + article?.id;
    const form = useForm({
        title: article?.title ?? '',
        body: article?.body ?? '',
        summary: article?.summary ?? '',
        version: article?.version ?? 1,
    });
    const editable = canManage && !article?.imported_at;
    return (
        <div className="admin-stack">
            <section className="admin-card">
                <a href={article?.source_url} target="_blank" rel="noopener noreferrer nofollow">
                    {t('crawlers.source_url')} ↗
                </a>
                {article?.imported_at && (
                    <p className="community-note">
                        {t('crawlers.imported_hint')}{' '}
                        {article.post_id && canManagePosts ? (
                            <Link href={'/admin/posts/' + article.post_id + '/edit'}>{t('crawlers.edit_post')}</Link>
                        ) : !article.post_id ? (
                            t('crawlers.post_deleted')
                        ) : null}
                    </p>
                )}
                <form
                    className="admin-form"
                    onSubmit={(event) => {
                        event.preventDefault();
                        if (editable && !form.processing) form.put(endpoint, { preserveScroll: true });
                    }}
                >
                    <fieldset className="admin-form-fields" disabled={!editable || form.processing}>
                        <AdminFormErrors errors={form.errors} />
                        <div className="field">
                            <label htmlFor="collected-title">{t('editor.title_label')}</label>
                            <input
                                id="collected-title"
                                maxLength={255}
                                required
                                value={form.data.title}
                                onChange={(e) => form.setData('title', e.target.value)}
                            />
                        </div>
                        <div className="field">
                            <label htmlFor="collected-summary">{t('pages.summary')}</label>
                            <textarea
                                id="collected-summary"
                                maxLength={300}
                                rows={3}
                                value={form.data.summary}
                                onChange={(e) => form.setData('summary', e.target.value)}
                            />
                        </div>
                        <div className="field">
                            <label htmlFor="body">{t('editor.body')}</label>
                            <RichTextEditor
                                value={form.data.body}
                                onChange={(body) => form.setData('body', body)}
                                disabled={!editable || form.processing}
                                error={form.errors.body}
                            />
                        </div>
                        {editable && (
                            <button className="button button-small" disabled={form.processing}>
                                {form.processing ? t('common.saving') : t('common.save_changes')}
                            </button>
                        )}
                    </fieldset>
                </form>
            </section>
            {!article?.imported_at && (
                <section className="admin-card">
                    <h2>{t('crawlers.import')}</h2>
                    <p className="field-hint">{t('crawlers.import_hint')}</p>
                    {canImport ? (
                        <Form action={endpoint + '/imports'} method="post">
                            {({ errors, processing }) => (
                                <fieldset
                                    className="admin-form-fields"
                                    disabled={processing || form.isDirty || form.processing}
                                >
                                    <AdminFormErrors errors={errors} />
                                    <input type="hidden" name="version" value={article?.version ?? 1} />
                                    <label htmlFor="crawler-category">{t('crawlers.category')}</label>
                                    <select id="crawler-category" name="category_id" defaultValue="">
                                        <option value="">{t('crawlers.default_category')}</option>
                                        {categories?.map((category) => (
                                            <option value={category.id} key={category.id}>
                                                {category.name}
                                            </option>
                                        ))}
                                    </select>
                                    <button
                                        className="button button-small"
                                        disabled={processing || form.isDirty || form.processing}
                                    >
                                        {t('crawlers.import')}
                                    </button>
                                </fieldset>
                            )}
                        </Form>
                    ) : (
                        <p className="community-note">{t('crawlers.import_permission')}</p>
                    )}
                    {form.isDirty && <p className="field-hint">{t('crawlers.article_saved_hint')}</p>}
                </section>
            )}
        </div>
    );
}
export default function CrawledArticleEditor(props: {
    source: CrawlerSource;
    article: CrawledArticle;
    categories: Category[];
}) {
    return (
        <AdminLayout
            title={props.article?.title ?? t('crawlers.review')}
            description={t('crawlers.article_description')}
            actions={
                <Link href={'/admin/crawlers/' + props.source?.id + '/articles'}>{t('crawlers.view_results')}</Link>
            }
        >
            <ArticleContent key={props.article?.id + ':' + props.article?.version} {...props} />
        </AdminLayout>
    );
}
