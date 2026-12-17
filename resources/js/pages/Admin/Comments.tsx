import { t } from '@/i18n';
import AdminCan from '@/components/AdminCan';
import { Form, Link, useForm } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import AdminFormErrors from '@/components/AdminFormErrors';
import Avatar from '@/components/Avatar';
import Pagination from '@/components/Pagination';
import { commentStatuses } from '@/components/CommentCard';
import type { Comment, Paginated } from '@/types/site';

type ModeratedComment = {
    comment: Comment;
    moderated_by: number | null;
    moderated_at: string | null;
    post_title?: string;
};
function ModerationCard({ item }: { item: ModeratedComment }) {
    const { comment } = item;
    const [deleting, setDeleting] = useState(false);
    const form = useForm({ status: comment.status, version: comment.version });
    return (
        <article className="moderation-card">
            <div className="comment-header">
                <Link className="comment-author" href={`/members/${comment.author.id}`}>
                    <Avatar name={comment.author.name} url={comment.author.avatar_url} />
                    <strong>{comment.author.name}</strong>
                </Link>
                <span className={`status-badge ${comment.status === 'approved' ? 'published' : 'draft'}`}>
                    {commentStatuses[comment.status]}
                </span>
                <time dateTime={comment.created_at}>
                    {t('common.utc_datetime', { date: comment.created_at?.slice(0, 16)?.replace('T', ' ') ?? '' })}
                </time>
            </div>
            <Link href={`/posts/${comment.post_id}#comments`} className="comment-context">
                {item.post_title || t('comments.post_number', { post_id: comment.post_id })} ↗
            </Link>
            {comment.parent_id && (
                <p className="comment-context">{t('comments.reply_parent_hint', { id: comment.parent_id })}</p>
            )}
            <p className="comment-body">{comment.body}</p>
            {item.moderated_at && (
                <p className="field-hint">
                    {t('comments.moderation_details', {
                        id: item.moderated_by ?? '—',
                        date: item.moderated_at.slice(0, 16).replace('T', ' '),
                    })}
                </p>
            )}
            <AdminCan permission="comments.manage">
                <form
                    className="moderation-actions"
                    onSubmit={(event) => {
                        event.preventDefault();
                        if (form.processing) return;
                        form.put(`/admin/comments/${comment.id}`, {
                            preserveScroll: true,
                            errorBag: `moderation-${comment.id}`,
                            onSuccess: (page) => {
                                const saved = (page.props.comments as Paginated<ModeratedComment>)?.data?.find(
                                    (row) => row.comment.id === comment.id,
                                )?.comment;
                                if (saved) {
                                    const data = { status: saved.status, version: saved.version };
                                    form.setData(data);
                                    form.setDefaults(data);
                                }
                            },
                        });
                    }}
                >
                    <AdminFormErrors errors={form.errors} />
                    {form.errors.version && (
                        <Link href="/admin/comments" className="text-button">
                            {t('comments.refresh_moderation')}
                        </Link>
                    )}
                    <fieldset className="button-row" disabled={form.processing || Boolean(form.errors.version)}>
                        <select
                            aria-label={t('comments.status_label', { id: comment.id })}
                            value={form.data.status}
                            onChange={(event) => form.setData('status', event.target.value as Comment['status'])}
                        >
                            {Object.entries(commentStatuses).map(([value, label]) => (
                                <option key={value} value={value}>
                                    {label}
                                </option>
                            ))}
                        </select>
                        <button
                            className="button button-small"
                            disabled={form.processing || Boolean(form.errors.version)}
                        >
                            {form.processing ? t('common.saving') : t('comments.save_moderation')}
                        </button>
                        <button
                            type="button"
                            className="text-button danger-text"
                            disabled={form.processing}
                            onClick={() => setDeleting(true)}
                        >
                            {t('comments.delete')}
                        </button>
                    </fieldset>
                </form>
            </AdminCan>
            {deleting && (
                <Form
                    action={`/admin/comments/${comment.id}`}
                    method="delete"
                    errorBag={`delete-comment-${comment.id}`}
                    options={{ preserveScroll: true }}
                    onSuccess={() => setDeleting(false)}
                >
                    {({ processing, errors }) => (
                        <fieldset disabled={processing} className="comment-confirm admin-form-fields">
                            <AdminFormErrors errors={errors} />
                            <input type="hidden" name="version" value={comment.version} />
                            <p>{t('comments.delete_admin_warning')}</p>
                            {errors.version && (
                                <Link href="/admin/comments" className="text-button">
                                    {t('common.refresh_retry')}
                                </Link>
                            )}
                            <div className="button-row">
                                <button
                                    className="button button-small button-danger"
                                    disabled={processing || Boolean(errors.version)}
                                >
                                    {processing ? t('common.deleting') : t('common.confirm_delete')}
                                </button>
                                <button
                                    type="button"
                                    className="text-button"
                                    disabled={processing}
                                    onClick={() => setDeleting(false)}
                                >
                                    {t('common.cancel')}
                                </button>
                            </div>
                        </fieldset>
                    )}
                </Form>
            )}
        </article>
    );
}
export default function Comments({
    comments,
    filters,
}: {
    comments: Paginated<ModeratedComment>;
    filters: { status: string; search: string; post_id: number | null };
}) {
    return (
        <AdminLayout title={t('admin.comments')} description={t('comments.admin_description')}>
            <section className="admin-card">
                <div className="admin-card-heading">
                    <h2>
                        {t('comments.heading_spaced')}
                        <span className="count-badge">{comments.total ?? 0}</span>
                    </h2>
                    <AdminCan permission="settings.view">
                        <Link href="/admin/settings" className="admin-text-link">
                            {t('comments.rules_link')}
                        </Link>
                    </AdminCan>
                </div>
                <Form
                    action="/admin/comments"
                    method="get"
                    transform={({ post_id, ...data }) => (post_id ? { ...data, post_id } : data)}
                    className="admin-filters"
                    key={`${filters.status}:${filters.search}:${filters.post_id}`}
                >
                    <input
                        name="search"
                        type="search"
                        aria-label={t('comments.search_label')}
                        placeholder={t('comments.search_placeholder')}
                        maxLength={100}
                        defaultValue={filters.search ?? ''}
                    />
                    <select name="status" aria-label={t('comments.status_filter')} defaultValue={filters.status ?? ''}>
                        <option value="">{t('common.all_statuses')}</option>
                        {Object.entries(commentStatuses).map(([value, label]) => (
                            <option value={value} key={value}>
                                {label}
                            </option>
                        ))}
                    </select>
                    <input
                        name="post_id"
                        type="number"
                        min={1}
                        step={1}
                        aria-label={t('comments.post_id')}
                        placeholder={t('comments.post_id')}
                        defaultValue={filters.post_id ?? ''}
                    />
                    <button className="button button-small">{t('common.filter')}</button>
                    <Link href="/admin/comments" className="text-button">
                        {t('common.reset')}
                    </Link>
                </Form>
                {comments.data?.map((item) => (
                    <ModerationCard key={item.comment.id} item={item} />
                ))}
                {!comments.data?.length && (
                    <div className="admin-empty">
                        <h3>{t('comments.no_results_title')}</h3>
                        <p>{t('comments.no_results_hint')}</p>
                    </div>
                )}
                <Pagination page={comments} />
            </section>
        </AdminLayout>
    );
}
