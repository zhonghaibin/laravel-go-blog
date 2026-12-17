import { t } from '@/i18n';
import { Form, Link } from '@inertiajs/react';
import AccountLayout from '@/layouts/AccountLayout';
import CommentCard from '@/components/CommentCard';
import { commentStatuses } from '@/components/CommentCard';
import Pagination from '@/components/Pagination';
import type { Comment, Paginated } from '@/types/site';

export default function Comments({ comments, filters }: { comments: Paginated<Comment>; filters: { status: string } }) {
    return (
        <AccountLayout title={t('account.my_comments')} description={t('account.comments_description')}>
            <section className="account-panel account-comments">
                <div className="account-panel-heading account-panel-heading-row">
                    <h2>
                        {t('account.my_comments_spaced')}
                        <span className="count-badge">{comments.total ?? 0}</span>
                    </h2>
                    <Link href="/">{t('account.read_posts')}</Link>
                </div>
                <p className="field-hint">{t('account.comments_visibility_hint')}</p>
                <Form action="/account/comments" method="get" className="community-filters">
                    <select
                        name="status"
                        aria-label={t('comments.status_filter')}
                        defaultValue={filters.status ?? ''}
                        key={filters.status}
                    >
                        <option value="">{t('common.all_statuses')}</option>
                        {Object.entries(commentStatuses).map(([value, label]) => (
                            <option key={value} value={value}>
                                {label}
                            </option>
                        ))}
                    </select>
                    <button className="button button-small">{t('common.filter')}</button>
                    {filters.status && (
                        <Link href="/account/comments" className="text-button">
                            {t('common.clear_filters')}
                        </Link>
                    )}
                </Form>
                {comments.data?.map((comment) => (
                    <CommentCard key={comment.id} comment={comment} allowEdit={comment.can_edit ?? false} showPost />
                ))}
                {!comments.data?.length && <p className="community-empty">{t('comments.no_filtered_results')}</p>}
                <Pagination page={comments} />
            </section>
        </AccountLayout>
    );
}
