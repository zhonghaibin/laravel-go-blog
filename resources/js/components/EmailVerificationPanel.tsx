import { Form } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import AdminFormErrors from '@/components/AdminFormErrors';
import type { EmailVerification } from '@/types/site';
import { t } from '@/i18n';

export default function EmailVerificationPanel({
    verification,
    email,
}: {
    verification: EmailVerification;
    email: string;
}) {
    const [remaining, setRemaining] = useState(0);
    useEffect(() => {
        if (remaining <= 0) return;
        const timer = window.setTimeout(() => setRemaining((value) => Math.max(0, value - 1)), 1000);
        return () => window.clearTimeout(timer);
    }, [remaining]);
    return (
        <section className="account-panel" id="email-verification">
            <div className="account-panel-heading">
                <h2>{t('auth.verify_email')}</h2>
                <p>{email}</p>
            </div>
            {verification.verified ? (
                <p className="notice" role="status">
                    {t('account.email_verified')}
                </p>
            ) : (
                <>
                    <p className="community-note">
                        {verification.verification_required ? t('verification.required') : t('verification.optional')}
                    </p>
                    {!verification.mail_available && (
                        <p className="form-alert" role="status">
                            {t('verification.mail_unavailable')}
                        </p>
                    )}
                    <Form
                        action={verification.resend_url}
                        method="post"
                        options={{ preserveScroll: true }}
                        onSuccess={() => setRemaining(60)}
                    >
                        {({ errors, processing }) => (
                            <div className="account-settings-form">
                                <AdminFormErrors errors={errors} />
                                <button
                                    className="button button-small"
                                    disabled={processing || remaining > 0 || !verification.mail_available}
                                >
                                    {processing
                                        ? t('common.sending')
                                        : remaining > 0
                                          ? t('auth.resend_countdown', { remaining })
                                          : t('auth.resend_verification')}
                                </button>
                            </div>
                        )}
                    </Form>
                </>
            )}
        </section>
    );
}
