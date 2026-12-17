import { t } from '@/i18n';
import { Form, Link, usePage } from '@inertiajs/react';
import SiteLayout from '@/layouts/SiteLayout';
import type { SharedProps } from '@/types/site';

export default function Login() {
    const { site } = usePage<SharedProps>().props;
    return (
        <SiteLayout>
            <div className="auth-grid">
                <section className="auth-intro">
                    <p className="eyebrow">{t('auth.login_eyebrow')}</p>
                    <h1>
                        {t('auth.login_heading_lead')}
                        <br />
                        {t('auth.login_heading_emphasis')}
                        <span className="serif-accent">{t('auth.login_heading_end')}</span>
                    </h1>
                    <p>
                        {t('auth.login_intro_lead')}
                        <br />
                        {t('auth.login_intro_end')}
                    </p>
                    <span className="auth-decoration" aria-hidden="true">
                        ✳
                    </span>
                </section>
                <section className="auth-card" aria-labelledby="login-heading">
                    <h2 id="login-heading">
                        {t('auth.login_heading', { name: site?.name ?? t('brand.default_name') })}
                    </h2>
                    <p className="auth-subtitle">{t('auth.login_description')}</p>
                    <Form action="/login" method="post" className="auth-form">
                        {({ errors, processing }) => (
                            <>
                                <div className="field">
                                    <label htmlFor="email">{t('common.email')}</label>
                                    <input
                                        id="email"
                                        type="email"
                                        name="email"
                                        autoComplete="email"
                                        placeholder={t('auth.email_placeholder')}
                                        required
                                        maxLength={255}
                                        aria-invalid={Boolean(errors.email)}
                                        aria-describedby={errors.email ? 'email-error' : undefined}
                                    />
                                    {errors.email && (
                                        <p className="field-error" id="email-error" role="alert">
                                            {errors.email}
                                        </p>
                                    )}
                                </div>
                                <div className="field">
                                    <label htmlFor="password">{t('auth.password')}</label>
                                    <input
                                        id="password"
                                        type="password"
                                        name="password"
                                        autoComplete="current-password"
                                        placeholder={t('auth.login_password_placeholder')}
                                        required
                                        aria-invalid={Boolean(errors.password)}
                                        aria-describedby={errors.password ? 'password-error' : undefined}
                                    />
                                    {errors.password && (
                                        <p className="field-error" id="password-error" role="alert">
                                            {errors.password}
                                        </p>
                                    )}
                                </div>
                                <button type="submit" className="button auth-submit" disabled={processing}>
                                    {processing ? t('auth.logging_in') : t('auth.login')}{' '}
                                    <span aria-hidden="true">↗</span>
                                </button>
                            </>
                        )}
                    </Form>
                    <div className="auth-help">
                        <Link href="/forgot-password">{t('auth.forgot_password_link')}</Link>
                        <Link href="/email/verify">{t('auth.resend_verification')}</Link>
                    </div>
                    {site?.registration_open !== false && (
                        <p className="auth-switch">
                            {t('auth.no_account')}
                            <Link href="/register">{t('auth.create_account_link')}</Link>
                        </p>
                    )}
                </section>
            </div>
        </SiteLayout>
    );
}
