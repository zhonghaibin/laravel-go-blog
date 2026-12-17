import { t } from '@/i18n';
import { Form, Link } from '@inertiajs/react';
import { useState } from 'react';
import AccountLayout from '@/layouts/AccountLayout';
import AdminFormErrors from '@/components/AdminFormErrors';
import EmailVerificationPanel from '@/components/EmailVerificationPanel';
import type { AccountUser, EmailVerification } from '@/types/site';

export default function Account({
    user,
    stats,
    email_verification,
}: {
    user: AccountUser;
    email_verification?: EmailVerification;
    stats: { posts: number; comments: number; pending_comments: number; following?: number; followers?: number };
}) {
    const verification = email_verification ?? {
        verified: Boolean(user.email_verified_at),
        verification_required: false,
        mail_available: false,
        resend_url: '/account/email/verification-notification',
    };
    const blocked = verification.verification_required && !verification.verified;
    const [version, setVersion] = useState(user.profile_version);
    return (
        <AccountLayout user={user}>
            <section className="account-overview" aria-label={t('account.overview')}>
                <div className="account-welcome">
                    <div>
                        <h2>{t('account.greeting', { name: user.name })}</h2>
                        <p>{user.bio || t('account.empty_bio')}</p>
                    </div>
                    <span className={`status-badge ${user.email_verified_at ? 'published' : 'draft'}`}>
                        {user.email_verified_at ? t('account.email_verified') : t('account.email_pending')}
                    </span>
                </div>
                <div className="account-stats">
                    <Link href="/manage">
                        <strong>{stats.posts ?? 0}</strong>
                        <span>{t('common.my_posts')}</span>
                    </Link>
                    <Link href="/account/comments">
                        <strong>{stats.comments ?? 0}</strong>
                        <span>{t('account.my_comments')}</span>
                    </Link>
                    <Link href="/account/connections?tab=following">
                        <strong>{stats?.following ?? 0}</strong>
                        <span>{t('social.following_count')}</span>
                    </Link>
                    <Link href="/account/connections?tab=followers">
                        <strong>{stats?.followers ?? 0}</strong>
                        <span>{t('social.followers_count')}</span>
                    </Link>
                    <Link href="/account/comments?status=pending">
                        <strong>{stats.pending_comments ?? 0}</strong>
                        <span>{t('account.pending_comments')}</span>
                    </Link>
                </div>
            </section>
            <EmailVerificationPanel verification={verification} email={user.email} />
            {!blocked && (
                <>
                    <section className="account-panel" aria-labelledby="profile-heading">
                        <div className="account-panel-heading">
                            <h2 id="profile-heading">{t('account.basic_profile')}</h2>
                            <p>{t('account.public_fields_hint')}</p>
                        </div>
                        <Form
                            action="/account/profile"
                            method="put"
                            errorBag="profile"
                            className="account-settings-form"
                            options={{ preserveScroll: true }}
                            onSuccess={(page) => setVersion((page.props.user as AccountUser).profile_version)}
                        >
                            {({ errors, processing }) => (
                                <fieldset className="admin-form-fields" disabled={processing}>
                                    <AdminFormErrors errors={errors} />
                                    <input type="hidden" name="version" value={version} />
                                    {errors.version && (
                                        <Link href="/account" className="text-button">
                                            {t('account.refresh_profile')}
                                        </Link>
                                    )}
                                    <div className="field">
                                        <label htmlFor="profile-name">{t('account.nickname')}</label>
                                        <input
                                            id="profile-name"
                                            name="name"
                                            required
                                            maxLength={100}
                                            autoComplete="nickname"
                                            defaultValue={user.name}
                                        />
                                    </div>
                                    <div className="field">
                                        <label htmlFor="profile-bio">{t('account.bio')}</label>
                                        <textarea
                                            id="profile-bio"
                                            name="bio"
                                            maxLength={500}
                                            rows={3}
                                            defaultValue={user.bio ?? ''}
                                            placeholder={t('account.bio_placeholder')}
                                        />
                                        <small>{t('account.bio_hint')}</small>
                                    </div>
                                    <div className="field">
                                        <label htmlFor="profile-avatar">{t('account.avatar_url')}</label>
                                        <input
                                            id="profile-avatar"
                                            name="avatar_url"
                                            type="url"
                                            maxLength={2000}
                                            defaultValue={user.avatar_url ?? ''}
                                            placeholder={t('account.avatar_placeholder')}
                                        />
                                        <small>{t('account.avatar_hint')}</small>
                                    </div>
                                    <div className="field">
                                        <label htmlFor="profile-website">{t('account.website')}</label>
                                        <input
                                            id="profile-website"
                                            name="website"
                                            type="url"
                                            maxLength={2000}
                                            defaultValue={user.website ?? ''}
                                            placeholder={t('account.website_placeholder')}
                                        />
                                    </div>
                                    <div className="account-form-actions">
                                        <button className="button button-small" disabled={processing}>
                                            {processing ? t('common.saving') : t('account.save_profile')}
                                        </button>
                                    </div>
                                </fieldset>
                            )}
                        </Form>
                    </section>
                    <section className="account-panel" id="account-password" aria-labelledby="password-heading">
                        <div className="account-panel-heading">
                            <h2 id="password-heading">{t('account.change_password')}</h2>
                            <p>{t('account.password_session_hint')}</p>
                        </div>
                        <Form
                            action="/account/password"
                            method="put"
                            errorBag="password"
                            className="account-settings-form"
                            resetOnSuccess
                            options={{ preserveScroll: true }}
                        >
                            {({ errors, processing }) => (
                                <fieldset className="admin-form-fields" disabled={processing}>
                                    <AdminFormErrors errors={errors} />
                                    <div className="field">
                                        <label htmlFor="account-current-password">{t('auth.current_password')}</label>
                                        <input
                                            id="account-current-password"
                                            name="current_password"
                                            type="password"
                                            autoComplete="current-password"
                                            required
                                        />
                                    </div>
                                    <div className="field">
                                        <label htmlFor="account-new-password">{t('auth.new_password')}</label>
                                        <input
                                            id="account-new-password"
                                            name="password"
                                            type="password"
                                            autoComplete="new-password"
                                            minLength={8}
                                            required
                                        />
                                        <small>{t('account.password_strength_hint')}</small>
                                    </div>
                                    <div className="field">
                                        <label htmlFor="account-password-confirmation">
                                            {t('auth.confirm_new_password')}
                                        </label>
                                        <input
                                            id="account-password-confirmation"
                                            name="password_confirmation"
                                            type="password"
                                            autoComplete="new-password"
                                            minLength={8}
                                            required
                                        />
                                    </div>
                                    <div className="account-form-actions">
                                        <button className="button button-small" disabled={processing}>
                                            {processing ? t('common.updating') : t('account.update_password')}
                                        </button>
                                    </div>
                                </fieldset>
                            )}
                        </Form>
                    </section>
                    <section className="account-panel" id="account-email" aria-labelledby="email-heading">
                        <div className="account-panel-heading">
                            <h2 id="email-heading">{t('account.change_email')}</h2>
                            <p>
                                {verification.verification_required
                                    ? t('account.email_logout_hint')
                                    : t('verification.email_change_optional')}
                            </p>
                        </div>
                        <Form
                            action="/account/email"
                            method="put"
                            errorBag="email"
                            className="account-settings-form"
                            resetOnSuccess={['current_password']}
                            options={{ preserveScroll: true }}
                        >
                            {({ errors, processing }) => (
                                <fieldset className="admin-form-fields" disabled={processing}>
                                    <AdminFormErrors errors={errors} />
                                    <input type="hidden" name="version" value={version} />
                                    {errors.version && (
                                        <Link href="/account" className="text-button">
                                            {t('account.refresh_profile')}
                                        </Link>
                                    )}
                                    <div className="field account-readonly-field">
                                        <span className="account-field-label">{t('account.current_email')}</span>
                                        <span>{user.email}</span>
                                    </div>
                                    <div className="field">
                                        <label htmlFor="account-email-input">{t('account.new_email')}</label>
                                        <input
                                            id="account-email-input"
                                            name="email"
                                            type="email"
                                            maxLength={255}
                                            required
                                            autoComplete="email"
                                            placeholder={t('account.email_placeholder')}
                                        />
                                    </div>
                                    <div className="field">
                                        <label htmlFor="email-current-password">{t('auth.current_password')}</label>
                                        <input
                                            id="email-current-password"
                                            name="current_password"
                                            type="password"
                                            autoComplete="current-password"
                                            required
                                        />
                                    </div>
                                    <div className="account-form-actions">
                                        <button className="button button-quiet button-small" disabled={processing}>
                                            {processing ? t('common.updating') : t('account.update_email')}
                                        </button>
                                    </div>
                                </fieldset>
                            )}
                        </Form>
                    </section>
                </>
            )}
        </AccountLayout>
    );
}
