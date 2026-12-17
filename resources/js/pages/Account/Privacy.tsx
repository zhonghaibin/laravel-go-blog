import { Form, Link } from '@inertiajs/react';
import { t } from '@/i18n';
import AccountLayout from '@/layouts/AccountLayout';
import AdminFormErrors from '@/components/AdminFormErrors';
import type { MessagePrivacy } from '@/types/site';

const options = [
    { value: 'everyone', label: 'social.privacy_everyone', hint: 'social.privacy_everyone_hint' },
    { value: 'closed', label: 'social.privacy_closed', hint: 'social.privacy_closed_hint' },
    { value: 'following', label: 'social.privacy_following', hint: 'social.privacy_following_hint' },
    { value: 'mutual', label: 'social.privacy_mutual', hint: 'social.privacy_mutual_hint' },
] as const;

export default function Privacy({ privacy }: { privacy: { message_privacy: MessagePrivacy; version: number } }) {
    return (
        <AccountLayout title={t('social.privacy')} description={t('social.privacy_description')}>
            <section className="account-panel">
                <div className="account-panel-heading">
                    <h2>{t('social.privacy_heading')}</h2>
                    <p>{t('social.privacy_block_priority')}</p>
                </div>
                <Form
                    action="/account/privacy"
                    method="put"
                    key={privacy?.version ?? 1}
                    className="account-settings-form"
                    options={{ preserveScroll: true }}
                >
                    {({ errors, processing }) => (
                        <fieldset className="admin-form-fields" disabled={processing}>
                            <AdminFormErrors errors={errors} />
                            <input type="hidden" name="version" value={privacy?.version ?? 1} />
                            <div className="privacy-options">
                                {options.map((option) => (
                                    <label className="privacy-option" key={option.value}>
                                        <input
                                            type="radio"
                                            name="message_privacy"
                                            value={option.value}
                                            required
                                            defaultChecked={(privacy?.message_privacy ?? 'everyone') === option.value}
                                        />
                                        <span>
                                            <strong>{t(option.label)}</strong>
                                            <small>{t(option.hint)}</small>
                                        </span>
                                    </label>
                                ))}
                            </div>
                            <div className="button-row">
                                <button type="submit" className="button button-small" disabled={processing}>
                                    {processing ? t('common.saving') : t('common.save_changes')}
                                </button>
                                {errors.version && (
                                    <Link href="/account/privacy" className="text-button">
                                        {t('social.privacy_refresh')}
                                    </Link>
                                )}
                                <Link href="/account/connections?tab=blocked" className="text-button">
                                    {t('social.blocked')}
                                </Link>
                            </div>
                        </fieldset>
                    )}
                </Form>
            </section>
        </AccountLayout>
    );
}
