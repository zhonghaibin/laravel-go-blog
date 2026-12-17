import { t } from '@/i18n';
import Translation from '@/i18n/Translation';
import { Link, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import CommentCard from '@/components/CommentCard';
import CommentForm from '@/components/CommentForm';
import type { Comment, Commenting, Paginated, SharedProps } from '@/types/site';

export default function Comments({
    postID,
    commenting,
    count = 0,
}: {
    postID: number;
    commenting: Commenting;
    count?: number;
}) {
    const { auth } = usePage<SharedProps>().props;
    const user = auth?.user;
    const [page, setPage] = useState(1);
    const [revision, setRevision] = useState(0);
    const [comments, setComments] = useState<Paginated<Comment> | null>(null);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState('');
    const [reply, setReply] = useState<Comment | null>(null);
    const replyForm = useRef<HTMLDivElement>(null);
    useEffect(() => {
        const controller = new AbortController();
        setLoading(true);
        setError('');
        void fetch(`/posts/${postID}/comments?page=${page}`, {
            headers: { Accept: 'application/json' },
            credentials: 'same-origin',
            signal: controller.signal,
        })
            .then(async (response) => {
                if (!response.ok)
                    throw new Error(response.status === 429 ? t('common.rate_limit') : t('comments.load_failed_retry'));
                const data = (await response.json()) as Paginated<Comment>;
                if (!controller.signal.aborted) setComments(data);
            })
            .catch((reason: unknown) => {
                if (!controller.signal.aborted)
                    setError(reason instanceof Error ? reason.message : t('comments.load_failed'));
            })
            .finally(() => {
                if (!controller.signal.aborted) setLoading(false);
            });
        return () => controller.abort();
    }, [postID, page, revision]);
    const refresh = () => setRevision((value) => value + 1);
    const canWrite = Boolean(
        user && (!commenting.requires_verification || user.email_verified !== false) && commenting.enabled,
    );
    return (
        <section className="comments-section" id="comments" aria-labelledby="comments-heading">
            <div className="section-heading">
                <h2 id="comments-heading">
                    {t('comments.heading_spaced')}
                    <span className="count-badge">{count}</span>
                </h2>
                <span className="section-note">{t('comments.discussion_motto')}</span>
            </div>
            {!commenting.enabled ? (
                <p className="community-note">{t('comments.closed_hint')}</p>
            ) : !user ? (
                <p className="community-note">
                    <Translation
                        message="comments.login_required"
                        slots={{ login: <Link href="/login">{t('auth.login')}</Link> }}
                    />
                </p>
            ) : commenting.requires_verification && user.email_verified === false ? (
                <p className="community-note">
                    <Translation
                        message="comments.verification_required"
                        slots={{ verify: <Link href="/email/verify">{t('auth.verify_email')}</Link> }}
                    />
                </p>
            ) : (
                <>
                    <p className="field-hint">
                        {commenting.requires_approval && !user.is_admin
                            ? t('comments.approval_hint')
                            : t('comments.privacy_hint')}
                    </p>
                    <CommentForm
                        key={`new-${postID}`}
                        postID={postID}
                        onSaved={() => {
                            setPage(1);
                            refresh();
                        }}
                    />
                </>
            )}
            {error && (
                <div className="form-alert" role="alert">
                    <p>{error}</p>
                    <button type="button" className="text-button" onClick={refresh}>
                        {t('common.reload')}
                    </button>
                </div>
            )}
            <div aria-busy={loading} aria-live="polite">
                {loading ? (
                    <p className="community-note" role="status">
                        {t('comments.loading')}
                    </p>
                ) : (
                    !error && (
                        <>
                            {comments?.data?.length ? (
                                comments.data.map((comment) => (
                                    <CommentCard
                                        key={comment.id}
                                        comment={comment}
                                        allowEdit={canWrite}
                                        allowReply={canWrite}
                                        onChanged={refresh}
                                        onReply={(selected) => {
                                            setReply(selected);
                                            window.setTimeout(
                                                () => replyForm.current?.querySelector('textarea')?.focus(),
                                                0,
                                            );
                                        }}
                                    />
                                ))
                            ) : (
                                <p className="community-empty">{t('comments.empty')}</p>
                            )}
                        </>
                    )
                )}
            </div>
            {canWrite && reply && (
                <div className="reply-composer" ref={replyForm}>
                    <CommentForm
                        key={reply.id}
                        postID={postID}
                        parentID={reply.id}
                        replyTo={reply.author.name}
                        onSaved={() => {
                            setReply(null);
                            refresh();
                        }}
                        onCancel={() => setReply(null)}
                    />
                </div>
            )}
            {comments && comments.last_page > 1 && (
                <nav className="pagination" aria-label={t('comments.pagination')}>
                    <button
                        type="button"
                        className="text-button"
                        disabled={loading || page <= 1}
                        onClick={() => setPage((value) => value - 1)}
                    >
                        {t('common.previous_page')}
                    </button>
                    <span>
                        {t('common.page_summary', { current: comments.current_page, total: comments.last_page })}
                    </span>
                    <button
                        type="button"
                        className="text-button"
                        disabled={loading || page >= comments.last_page}
                        onClick={() => setPage((value) => value + 1)}
                    >
                        {t('common.next_page')}
                    </button>
                </nav>
            )}
        </section>
    );
}
