import { t } from '@/i18n';
import { Form, Link, usePage } from '@inertiajs/react';
import AuthPanel from '@/components/AuthPanel';
import AdminFormErrors from '@/components/AdminFormErrors';

import type { SharedProps } from '@/types/site';
export default function ForgotPassword() {
    const available = usePage<SharedProps>().props.site?.mail_available === true;
    return (
        <AuthPanel title={t('auth.forgot_password')} description={t('auth.forgot_instructions')}>
            {!available && (
                <p className="form-alert" role="status">
                    {t('verification.mail_unavailable')}
                </p>
            )}
            <Form action="/forgot-password" method="post" className="auth-form">
                {({ errors, processing, recentlySuccessful }) => (
                    <fieldset disabled={processing || !available} className="admin-form-fields">
                        <AdminFormErrors errors={errors} />
                        <div className="field">
                            <label htmlFor="recovery-email">{t('auth.registered_email')}</label>
                            <input
                                id="recovery-email"
                                name="email"
                                type="email"
                                required
                                maxLength={255}
                                autoComplete="email"
                                placeholder={t('auth.email_placeholder')}
                            />
                        </div>
                        <p className="field-hint">{t('auth.reset_expiry_hint')}</p>
                        <button
                            className="button auth-submit"
                            disabled={processing || recentlySuccessful || !available}
                        >
                            {processing
                                ? t('common.sending')
                                : recentlySuccessful
                                  ? t('auth.reset_sent')
                                  : t('auth.send_reset')}
                        </button>
                    </fieldset>
                )}
            </Form>
            <p className="auth-switch">
                {t('auth.unverified_question')}
                <Link href="/email/verify">{t('auth.resend_verification')}</Link>
            </p>
        </AuthPanel>
    );
}
