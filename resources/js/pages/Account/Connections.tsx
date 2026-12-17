import { Form, Link, router } from '@inertiajs/react';
import { t } from '@/i18n';
import AccountLayout from '@/layouts/AccountLayout';
import AdminFormErrors from '@/components/AdminFormErrors';
import Avatar from '@/components/Avatar';
import MemberActions from '@/components/MemberActions';
import Pagination from '@/components/Pagination';
import type { ConnectedMember, Paginated } from '@/types/site';

type Tab = 'following' | 'followers' | 'blocked';
const tabs = [
    { value: 'following', label: 'social.following' },
    { value: 'followers', label: 'social.followers' },
    { value: 'blocked', label: 'social.blocked' },
] as const;

export default function Connections({
    members,
    filters,
    counts,
}: {
    members: Paginated<ConnectedMember>;
    filters: { tab: Tab; search: string };
    counts: Record<Tab, number>;
}) {
    return (
        <AccountLayout title={t('social.connections')} description={t('social.connections_description')}>
            <section className="account-panel">
                <div className="admin-tabs">
                    {tabs.map((tab) => (
                        <Link
                            key={tab.value}
                            href={'/account/connections?tab=' + tab.value}
                            className={filters?.tab === tab.value ? 'active' : ''}
                        >
                            {t(tab.label)} <span className="count-badge">{counts?.[tab.value] ?? 0}</span>
                        </Link>
                    ))}
                </div>
                <Form action="/account/connections" method="get" className="admin-filters" key={filters?.tab}>
                    {({ errors, processing }) => (
                        <>
                            <AdminFormErrors errors={errors} />
                            <input type="hidden" name="tab" value={filters?.tab ?? 'following'} />
                            <input
                                name="search"
                                maxLength={100}
                                defaultValue={filters?.search ?? ''}
                                placeholder={t('social.search')}
                                aria-label={t('social.search')}
                            />
                            <button className="button button-small" disabled={processing}>
                                {t('common.filter')}
                            </button>
                            <Link href="/account/privacy" className="text-button">
                                {t('social.privacy')}
                            </Link>
                        </>
                    )}
                </Form>
                <div className="social-member-list">
                    {members?.data?.map((member) => (
                        <article className="social-member" key={member.id}>
                            <Link href={'/members/' + member.id}>
                                <Avatar name={member.name} url={member.avatar_url} />
                            </Link>
                            <div className="social-member-content">
                                <Link href={'/members/' + member.id}>
                                    <strong>{member.name}</strong>
                                </Link>
                                <p>{member.bio || t('members.empty_bio')}</p>
                                <MemberActions
                                    member={member}
                                    relationship={member.relationship}
                                    onChanged={() => router.reload({ only: ['members', 'counts'] })}
                                />
                            </div>
                        </article>
                    ))}
                    {!members?.data?.length && <p className="community-empty">{t('social.empty')}</p>}
                </div>
                <Pagination page={members} />
            </section>
        </AccountLayout>
    );
}
