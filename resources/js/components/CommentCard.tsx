import { t } from '@/i18n';
import { Form, Link, usePage } from '@inertiajs/react';
import { useState } from 'react';
import AdminFormErrors from '@/components/AdminFormErrors';
import Avatar from '@/components/Avatar';
import LikeButton from '@/components/LikeButton';
import CommentForm from '@/components/CommentForm';
import type { Comment, SharedProps } from '@/types/site';

export const commentStatuses = {
    pending: t('comments.pending'),
    approved: t('comments.approved'),
    rejected: t('comments.rejected'),
} as const;

export default function CommentCard({
    comment,
    allowEdit,
    allowReply = false,
    showPost = false,
    onReply,
    onChanged,
}: {
    comment: Comment;
    allowEdit: boolean;
    allowReply?: boolean;
    showPost?: boolean;
    onReply?: (comment: Comment) => void;
    onChanged?: () => void;
}) {
    const {
        props: { auth },
        url,
    } = usePage<SharedProps>();
    const [editing, setEditing] = useState(false);
    const [deleting, setDeleting] = useState(false);
    const own = auth?.user?.id === comment.author.id;
    const removed = Boolean(comment.removed_at);
    const canDelete =
        !removed &&
        Boolean(auth?.user && (own || auth.user.is_admin || auth.user.admin_permissions?.includes('comments.manage')));
    return (
        <article className={`comment-card${comment.parent_id ? ' comment-reply' : ''}`} id={`comment-${comment.id}`}>
            <header className="comment-header">
                <Link href={`/members/${comment.author.id}`} className="comment-author">
                    <Avatar name={comment.author.name} url={comment.author.avatar_url} />
                    <strong>{comment.author.name}</strong>
                </Link>
                <time dateTime={comment.created_at}>
                    {t('common.utc_datetime', { date: comment.created_at?.slice(0, 16)?.replace('T', ' ') ?? '' })}
                </time>
                {showPost && (
                    <span className={`status-badge ${comment.status === 'approved' ? 'published' : 'draft'}`}>
                        {commentStatuses[comment.status]}
                    </span>
                )}
            </header>
            {showPost && (
                <Link href={`/posts/${comment.post_id}#comments`} className="comment-context">
                    {comment.post_title || t('comments.post_number', { post_id: comment.post_id })} ↗
                </Link>
            )}
            {comment.parent_id && (
                <p className="comment-context">{t('comments.reply_number', { id: comment.parent_id })}</p>
            )}
            {editing && allowEdit ? (
                <CommentForm
                    comment={comment}
                    postID={comment.post_id}
                    onSaved={() => {
                        setEditing(false);
                        onChanged?.();
                    }}
                    onCancel={() => setEditing(false)}
                />
            ) : (
                <p className={`comment-body${removed ? ' muted' : ''}`}>
                    {removed ? t('comments.deleted') : comment.body}
                </p>
            )}
            {!removed && !editing && (
                <div className="button-row comment-actions">
                    {comment.status === 'approved' && (
                        <LikeButton kind="comment" id={comment.id} count={comment.likes_count} liked={comment.liked} />
                    )}
                    {allowReply && comment.parent_id === null && (
                        <button type="button" className="text-button" onClick={() => onReply?.(comment)}>
                            {t('comments.reply')}
                        </button>
                    )}
                    {own && allowEdit && (
                        <button type="button" className="text-button" onClick={() => setEditing(true)}>
                            {t('common.edit')}
                        </button>
                    )}
                    {canDelete && (
                        <button type="button" className="text-button danger-text" onClick={() => setDeleting(true)}>
                            {t('common.delete')}
                        </button>
                    )}
                </div>
            )}
            {deleting && (
                <Form
                    action={`/comments/${comment.id}`}
                    method="delete"
                    errorBag={`delete-comment-${comment.id}`}
                    onSuccess={() => {
                        setDeleting(false);
                        onChanged?.();
                    }}
                    options={{ preserveScroll: true }}
                >
                    {({ errors, processing }) => (
                        <fieldset disabled={processing} className="comment-confirm admin-form-fields">
                            <AdminFormErrors errors={errors} />
                            {errors.version && (
                                <Link href={url} className="text-button">
                                    {t('comments.refresh')}
                                </Link>
                            )}
                            <input type="hidden" name="version" value={comment.version} />
                            <p>{t('comments.delete_warning')}</p>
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
                                    onClick={() => setDeleting(false)}
                                    disabled={processing}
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
