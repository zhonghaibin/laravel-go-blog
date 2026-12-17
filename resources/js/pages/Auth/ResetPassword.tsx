import { t } from '@/i18n';
import { Form, Link } from '@inertiajs/react';
import AuthPanel from '@/components/AuthPanel';
import AdminFormErrors from '@/components/AdminFormErrors';

export default function ResetPassword({
    email = '',
    token = '',
    linkValid,
}: {
    email?: string;
    token?: string;
    linkValid: boolean;
}) {
    return (
        <AuthPanel
            title={t('auth.set_password')}
            description={linkValid ? t('auth.password_minimum_hint') : t('auth.reset_invalid')}
        >
            {linkValid ? (
                <Form
                    action="/reset-password"
                    method="post"
                    className="auth-form"
                    resetOnSuccess={['password', 'password_confirmation']}
                >
                    {({ errors, processing }) => (
                        <fieldset disabled={processing} className="admin-form-fields">
                            <AdminFormErrors errors={errors} />
                            <input type="hidden" name="token" value={token} />
                            <input type="hidden" name="email" value={email} />
                            <p className="community-note">{t('auth.reset_for', { email })}</p>
                            <div className="field">
                                <label htmlFor="reset-password">{t('auth.new_password')}</label>
                                <input
                                    id="reset-password"
                                    name="password"
                                    type="password"
                                    autoComplete="new-password"
                                    required
                                    minLength={8}
                                />
                            </div>
                            <div className="field">
                                <label htmlFor="reset-confirmation">{t('auth.confirm_new_password')}</label>
                                <input
                                    id="reset-confirmation"
                                    name="password_confirmation"
                                    type="password"
                                    autoComplete="new-password"
                                    required
                                    minLength={8}
                                />
                            </div>
                            <button className="button auth-submit" disabled={processing}>
                                {processing ? t('auth.resetting') : t('auth.reset_password')}
                            </button>
                            <p className="field-hint">{t('auth.reset_login_hint')}</p>
                        </fieldset>
                    )}
                </Form>
            ) : (
                <Link href="/forgot-password" className="button">
                    {t('auth.request_new_reset')}
                </Link>
            )}
        </AuthPanel>
    );
}
