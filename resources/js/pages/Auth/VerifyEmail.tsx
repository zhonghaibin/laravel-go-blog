import { Form, Link, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { t } from '@/i18n';
import AuthPanel from '@/components/AuthPanel';
import AdminFormErrors from '@/components/AdminFormErrors';
import EmailVerificationPanel from '@/components/EmailVerificationPanel';
import type { SharedProps } from '@/types/site';

export default function VerifyEmail() {
    const { auth, site } = usePage<SharedProps>().props;
    const [remaining, setRemaining] = useState(0);
    useEffect(() => {
        if (remaining <= 0) return;
        const timer = window.setTimeout(() => setRemaining((value) => Math.max(0, value - 1)), 1000);
        return () => window.clearTimeout(timer);
    }, [remaining]);
    return (
        <AuthPanel
            title={t('auth.verify_title')}
            description={site?.require_email_verification ? t('auth.verify_instructions') : t('verification.optional')}
        >
            {auth?.user ? (
                <>
                    <EmailVerificationPanel
                        email={auth.user.email ?? ''}
                        verification={{
                            verified: auth.user.email_verified === true,
                            verification_required: site?.require_email_verification === true,
                            mail_available: site?.mail_available === true,
                            resend_url: '/account/email/verification-notification',
                        }}
                    />
                    <Link href="/account">{t('account.center')}</Link>
                </>
            ) : (
                <>
                    <div className="community-note">{t('auth.verify_expiry_hint')}</div>
                    {!site?.mail_available && (
                        <p className="form-alert" role="status">
                            {t('verification.mail_unavailable')}
                        </p>
                    )}
                    <Form
                        action="/email/verification-notification"
                        method="post"
                        className="auth-form"
                        onSuccess={() => setRemaining(60)}
                    >
                        {({ errors, processing }) => (
                            <fieldset disabled={processing || !site?.mail_available} className="admin-form-fields">
                                <AdminFormErrors errors={errors} />
                                <div className="field">
                                    <label htmlFor="verification-email">{t('auth.registered_email')}</label>
                                    <input
                                        id="verification-email"
                                        name="email"
                                        type="email"
                                        autoComplete="email"
                                        required
                                        maxLength={255}
                                    />
                                </div>
                                <button
                                    className="button auth-submit"
                                    disabled={processing || remaining > 0 || !site?.mail_available}
                                >
                                    {processing
                                        ? t('common.sending')
                                        : remaining > 0
                                          ? t('auth.resend_countdown', { remaining })
                                          : t('auth.resend_verification')}
                                </button>
                            </fieldset>
                        )}
                    </Form>
                </>
            )}
        </AuthPanel>
    );
}
