import { t } from '@/i18n';
import { useForm } from '@inertiajs/react';
import AdminFormErrors from '@/components/AdminFormErrors';
import type { Comment } from '@/types/site';

export default function CommentForm({
    postID,
    parentID = null,
    replyTo,
    comment,
    onSaved,
    onCancel,
}: {
    postID: number;
    parentID?: number | null;
    replyTo?: string;
    comment?: Comment;
    onSaved?: () => void;
    onCancel?: () => void;
}) {
    const form = useForm({ body: comment?.body ?? '', version: comment?.version ?? 1, parent_id: parentID });
    const id = `comment-body-${comment?.id ?? parentID ?? 'new'}`;
    return (
        <form
            className="comment-form"
            onSubmit={(event) => {
                event.preventDefault();
                if (form.processing || !form.data.body.trim()) return;
                form.submit(
                    comment ? 'put' : 'post',
                    comment ? `/comments/${comment.id}` : `/posts/${postID}/comments`,
                    {
                        preserveScroll: true,
                        errorBag: `comment-${comment?.id ?? parentID ?? 'new'}`,
                        onSuccess: () => {
                            form.reset();
                            onSaved?.();
                        },
                    },
                );
            }}
        >
            <fieldset disabled={form.processing} className="admin-form-fields">
                <AdminFormErrors errors={form.errors} />
                {form.errors.version && <p className="field-hint">{t('comments.conflict_hint')}</p>}
                <div className="field">
                    <label htmlFor={id}>
                        {comment
                            ? t('comments.edit')
                            : replyTo
                              ? t('comments.reply_to', { replyTo: replyTo })
                              : t('comments.write')}
                    </label>
                    <textarea
                        id={id}
                        value={form.data.body}
                        onChange={(event) => form.setData('body', event.target.value)}
                        maxLength={2000}
                        required
                        rows={4}
                        placeholder={t('comments.placeholder')}
                        aria-invalid={Boolean(form.errors.body)}
                    />
                    <small>{t('comments.character_count', { count: Array.from(form.data.body).length })}</small>
                </div>
                <div className="button-row">
                    <button className="button button-small" disabled={form.processing || !form.data.body.trim()}>
                        {form.processing
                            ? t('common.submitting')
                            : comment
                              ? t('common.save_changes')
                              : t('comments.submit')}
                    </button>
                    {onCancel && (
                        <button type="button" className="text-button" disabled={form.processing} onClick={onCancel}>
                            {t('common.cancel')}
                        </button>
                    )}
                </div>
            </fieldset>
        </form>
    );
}
