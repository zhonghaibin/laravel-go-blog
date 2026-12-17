import { t } from '@/i18n';
import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import type { FormEvent } from 'react';
import RichTextEditor from '@/components/RichTextEditor';
import type { Post, SharedProps } from '@/types/site';

interface EditorData {
    title: string;
    body: string;
    body_format: string;
    summary: string;
    category: string;
    seo_title: string;
    seo_description: string;
    seo_noindex: boolean;
    comments_enabled: boolean;
    status: 'draft' | 'published';
    version: number;
}
interface Backup {
    title: string;
    body: string;
    summary: string;
    category: string;
    version: number;
    savedAt: string;
    seo_title?: string;
    seo_description?: string;
    seo_noindex?: boolean;
    comments_enabled?: boolean;
}

function serializeDraft(data: EditorData) {
    return JSON.stringify({
        title: data.title,
        body: data.body,
        summary: data.summary,
        category: data.category,
        version: data.version,
        savedAt: new Date().toISOString(),
        seo_title: data.seo_title,
        seo_description: data.seo_description,
        seo_noindex: data.seo_noindex,
        comments_enabled: data.comments_enabled,
    });
}

function removeDraft(key: string) {
    localStorage.removeItem(key);
    localStorage.removeItem(key.replace(/^site:/, 'blog:'));
}

export default function PostEditor({
    post,
    initialHTML = '<p></p>',
    basePath = '/posts',
}: {
    post?: Post;
    initialHTML?: string;
    basePath?: string;
}) {
    const { auth, categoryOptions = [] } = usePage<SharedProps>().props;
    const form = useForm<EditorData>({
        title: post?.title ?? '',
        body: initialHTML,
        body_format: 'html',
        summary: post?.summary ?? '',
        category:
            post?.category ??
            categoryOptions?.find((category) => category.is_default)?.name ??
            categoryOptions?.[0]?.name ??
            t('editor.default_category'),
        seo_title: post?.seo_title ?? '',
        seo_description: post?.seo_description ?? '',
        seo_noindex: post?.seo_noindex ?? false,
        comments_enabled: post?.comments_enabled ?? true,
        status: post?.status ?? 'draft',
        version: post?.version ?? 1,
    });
    const backupKey = `site:draft:${auth?.user?.id ?? 'guest'}:${post?.id ?? 'new'}`;
    const [backup, setBackup] = useState<Backup | null>(null);
    const [backupStatus, setBackupStatus] = useState('');
    const submitted = useRef(false);
    const cancelURL = basePath === '/admin/posts' ? basePath : post ? `/posts/${post.id}` : '/manage';
    const { data, isDirty, processing, errors, setData } = form;

    useEffect(() => {
        try {
            const legacyKey = backupKey.replace(/^site:/, 'blog:');
            const current = localStorage.getItem(backupKey);
            const raw = current ?? localStorage.getItem(legacyKey);
            if (!raw || raw.length > 1000000) return;
            const saved: unknown = JSON.parse(raw);
            if (
                saved &&
                typeof saved === 'object' &&
                'title' in saved &&
                'body' in saved &&
                'summary' in saved &&
                'category' in saved &&
                'version' in saved &&
                'savedAt' in saved &&
                typeof saved.title === 'string' &&
                typeof saved.body === 'string' &&
                typeof saved.summary === 'string' &&
                typeof saved.category === 'string' &&
                typeof saved.version === 'number' &&
                typeof saved.savedAt === 'string'
            ) {
                setBackup(saved as Backup);
                if (current === null) {
                    localStorage.setItem(backupKey, raw);
                    localStorage.removeItem(legacyKey);
                }
            }
        } catch {
            setBackupStatus(t('editor.backup_read_failed'));
        }
    }, [backupKey]);

    useEffect(() => {
        if (!isDirty || submitted.current || backup) return;
        const timer = window.setTimeout(() => {
            try {
                localStorage.setItem(backupKey, serializeDraft(data));
                setBackupStatus(t('editor.backup_saved'));
            } catch {
                setBackupStatus(t('editor.backup_unavailable'));
            }
        }, 800);
        return () => window.clearTimeout(timer);
    }, [data, isDirty, backupKey, backup]);

    useEffect(() => {
        const beforeUnload = (event: BeforeUnloadEvent) => {
            if (!isDirty || processing || submitted.current) return;
            if (!backup) {
                try {
                    localStorage.setItem(backupKey, serializeDraft(data));
                } catch {
                    /* Storage can be unavailable. */
                }
            }
            event.preventDefault();
            event.returnValue = '';
        };
        window.addEventListener('beforeunload', beforeUnload);
        const remove = router.on('before', (event) => {
            if (!isDirty || processing || submitted.current || event.detail.visit.method !== 'get') return;
            if (!window.confirm(t('editor.leave_confirm'))) event.preventDefault();
        });
        return () => {
            window.removeEventListener('beforeunload', beforeUnload);
            remove();
        };
    }, [isDirty, processing, data, backup, backupKey]);

    const save = (status: 'draft' | 'published') => {
        if (processing) return;
        try {
            localStorage.setItem(backupKey, serializeDraft(data));
        } catch {
            setBackupStatus(t('editor.backup_failed_after_save'));
        }
        form.transform((values) => ({ ...values, status }));
        form.submit(post ? 'put' : 'post', post ? `${basePath}/${post.id}` : basePath, {
            preserveScroll: true,
            onSuccess: (page) => {
                submitted.current = basePath !== '/admin/posts';
                const savedPost = page.props.post as Post | undefined;
                if (basePath === '/admin/posts' && savedPost) {
                    const saved: EditorData = {
                        title: savedPost.title,
                        body: typeof page.props.initialHTML === 'string' ? page.props.initialHTML : savedPost.body,
                        body_format: 'html',
                        summary: savedPost.summary,
                        category: savedPost.category,
                        status: savedPost.status,
                        version: savedPost.version,
                        seo_title: savedPost.seo_title,
                        seo_description: savedPost.seo_description,
                        seo_noindex: savedPost.seo_noindex,
                        comments_enabled: savedPost.comments_enabled ?? true,
                    };
                    form.setData(saved);
                    form.setDefaults(saved);
                    setBackup(null);
                    setBackupStatus(t('editor.saved'));
                }
                try {
                    removeDraft(backupKey);
                } catch {
                    /* Storage may be disabled by the browser. */
                }
            },
        });
    };
    const submit = (event: FormEvent) => {
        event.preventDefault();
        save('published');
    };
    const restore = () => {
        if (!backup) return;
        setData((values) => ({
            ...values,
            title: backup.title,
            body: backup.body,
            summary: backup.summary,
            category: backup.category,
            seo_title: typeof backup.seo_title === 'string' ? backup.seo_title : values.seo_title,
            seo_description:
                typeof backup.seo_description === 'string' ? backup.seo_description : values.seo_description,
            comments_enabled:
                typeof backup.comments_enabled === 'boolean' ? backup.comments_enabled : values.comments_enabled,
            seo_noindex: typeof backup.seo_noindex === 'boolean' ? backup.seo_noindex : values.seo_noindex,
        }));
        setBackup(null);
        setBackupStatus(t('editor.backup_restored'));
    };
    const discard = () => {
        try {
            removeDraft(backupKey);
        } catch {
            /* Storage may be disabled by the browser. */
        }
        setBackup(null);
    };

    return (
        <form onSubmit={submit} className="editor-form">
            {backup && (
                <div className="form-alert" role="status">
                    <strong>{t('editor.backup_found')}</strong>
                    <p>
                        {backup.version !== data.version
                            ? t('editor.backup_version_changed')
                            : t('editor.backup_restore_hint')}
                        {t('editor.backup_not_published')}
                    </p>
                    <div className="button-row">
                        <button type="button" className="text-button" onClick={restore}>
                            {t('editor.restore_backup')}
                        </button>
                        <button type="button" className="text-button" onClick={discard}>
                            {t('editor.ignore_backup')}
                        </button>
                    </div>
                </div>
            )}
            {errors.version && (
                <div className="form-alert" role="alert">
                    <strong>{t('editor.conflict_title')}</strong>
                    <p>{errors.version}</p>
                    <p>{t('editor.conflict_hint')}</p>
                </div>
            )}
            <div className="field">
                <label htmlFor="title">{t('editor.title_label')}</label>
                <input
                    id="title"
                    name="title"
                    value={data.title}
                    onChange={(event) => setData('title', event.target.value)}
                    required
                    maxLength={255}
                    placeholder={t('editor.title_placeholder')}
                    className="title-input"
                    disabled={processing}
                    aria-invalid={Boolean(errors.title)}
                />
                {errors.title && (
                    <p className="field-error" role="alert">
                        {errors.title}
                    </p>
                )}
            </div>
            <div className="publishing-fields">
                <div className="field">
                    <label htmlFor="category">{t('common.category')}</label>
                    <select
                        id="category"
                        name="category"
                        value={data.category}
                        onChange={(event) => setData('category', event.target.value)}
                        required
                        disabled={processing}
                    >
                        {post && !categoryOptions?.some((category) => category.name === post.category) && (
                            <option value={post.category}>
                                {post.category}
                                {t('common.hidden_brackets')}
                            </option>
                        )}
                        {categoryOptions?.map((category) => (
                            <option key={category.id} value={category.name}>
                                {category.name}
                                {category.is_visible ? '' : t('common.hidden_parentheses')}
                            </option>
                        ))}
                    </select>
                    {errors.category && (
                        <p className="field-error" role="alert">
                            {errors.category}
                        </p>
                    )}
                </div>
                <div className="field">
                    <label htmlFor="summary">
                        {t('editor.summary_label')}
                        <span className="field-hint">{t('editor.summary_hint')}</span>
                    </label>
                    <textarea
                        id="summary"
                        className="summary-input"
                        name="summary"
                        value={data.summary}
                        onChange={(event) => setData('summary', event.target.value)}
                        maxLength={300}
                        rows={3}
                        disabled={processing}
                        placeholder={t('editor.summary_placeholder')}
                    />
                    {errors.summary && (
                        <p className="field-error" role="alert">
                            {errors.summary}
                        </p>
                    )}
                </div>
            </div>
            <div className="field">
                <div className="field-heading">
                    <label htmlFor="body">{t('editor.body')}</label>
                    <span>{t('editor.body_hint')}</span>
                </div>
                <RichTextEditor
                    value={data.body}
                    onChange={(html) => setData('body', html)}
                    disabled={processing}
                    error={errors.body}
                />
                {errors.body && (
                    <p id="body-error" className="field-error" role="alert">
                        {errors.body}
                    </p>
                )}
            </div>
            {errors.body_format && (
                <p className="field-error" role="alert">
                    {errors.body_format}
                </p>
            )}
            {errors.status && (
                <p className="field-error" role="alert">
                    {errors.status}
                </p>
            )}
            <details className="editor-seo" open={basePath === '/admin/posts'}>
                <summary>{t('editor.seo_heading')}</summary>
                <div className="admin-form-grid">
                    <div className="field">
                        <label htmlFor="seo-title">
                            {t('editor.seo_title_label')}
                            <span className="field-hint">{t('editor.seo_title_hint')}</span>
                        </label>
                        <input
                            id="seo-title"
                            value={data.seo_title}
                            maxLength={70}
                            onChange={(event) => setData('seo_title', event.target.value)}
                            disabled={processing}
                            placeholder={t('editor.seo_title_placeholder')}
                        />
                        {errors.seo_title && (
                            <p className="field-error" role="alert">
                                {errors.seo_title}
                            </p>
                        )}
                    </div>
                    <div className="field">
                        <label htmlFor="seo-description">
                            {t('editor.seo_description_label')}
                            <span className="field-hint">{t('editor.seo_description_hint')}</span>
                        </label>
                        <textarea
                            id="seo-description"
                            rows={3}
                            value={data.seo_description}
                            maxLength={200}
                            onChange={(event) => setData('seo_description', event.target.value)}
                            disabled={processing}
                            placeholder={t('editor.seo_description_placeholder')}
                        />
                        {errors.seo_description && (
                            <p className="field-error" role="alert">
                                {errors.seo_description}
                            </p>
                        )}
                    </div>
                </div>
                <label className="admin-check">
                    <input
                        type="checkbox"
                        checked={data.seo_noindex}
                        onChange={(event) => setData('seo_noindex', event.target.checked)}
                        disabled={processing}
                    />
                    <span>
                        {t('editor.noindex')}
                        <small>{t('editor.noindex_hint')}</small>
                    </span>
                </label>
                {errors.seo_noindex && (
                    <p className="field-error" role="alert">
                        {errors.seo_noindex}
                    </p>
                )}
            </details>
            <label className="editor-comment-toggle">
                <input
                    type="checkbox"
                    checked={data.comments_enabled}
                    disabled={processing}
                    onChange={(event) => setData('comments_enabled', event.target.checked)}
                />
                <span>
                    {t('editor.allow_comments')}
                    <small>{t('editor.comments_hint')}</small>
                </span>
            </label>
            {errors.comments_enabled && (
                <p className="field-error" role="alert">
                    {errors.comments_enabled}
                </p>
            )}
            <p className="backup-status" role="status">
                {backupStatus || t('editor.visibility_hint')}
            </p>
            <div className="editor-actions">
                <p>{post?.status === 'published' ? t('editor.unpublish_hint') : t('editor.local_backup_hint')}</p>
                <div className="button-row">
                    <Link href={cancelURL} className="button button-quiet">
                        {t('common.cancel')}
                    </Link>
                    <button
                        type="button"
                        className="button button-quiet"
                        disabled={processing}
                        onClick={() => save('draft')}
                    >
                        {processing ? t('common.saving') : t('editor.save_draft')}
                    </button>
                    <button type="submit" className="button" disabled={processing}>
                        {processing
                            ? t('common.saving')
                            : post?.status === 'published'
                              ? t('editor.update_article')
                              : t('editor.publish')}{' '}
                        <span aria-hidden="true">↗</span>
                    </button>
                </div>
            </div>
        </form>
    );
}
