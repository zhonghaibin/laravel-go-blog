import { t } from '@/i18n';
import { Form, Link, usePage } from '@inertiajs/react';
import SiteLayout from '@/layouts/SiteLayout';

import type { SharedProps } from '@/types/site';
export default function Register() {
    const { site } = usePage<SharedProps>().props;
    return (
        <SiteLayout>
            <div className="auth-grid">
                <section className="auth-intro">
                    <p className="eyebrow">{t('auth.register_eyebrow')}</p>
                    <h1>
                        {t('auth.register_heading_lead')}
                        <br />
                        {t('auth.register_heading_emphasis')}
                        <span className="serif-accent">{t('auth.register_heading_end')}</span>
                    </h1>
                    <p>
                        {t('auth.register_intro_lead')}
                        <br />
                        {t('auth.register_intro_end')}
                    </p>
                    <span className="auth-decoration" aria-hidden="true">
                        ✳
                    </span>
                </section>
                <section className="auth-card" aria-labelledby="register-heading">
                    <h2 id="register-heading">{t('auth.register_title')}</h2>
                    <p className="auth-subtitle">
                        {site?.require_email_verification
                            ? t('auth.register_description')
                            : t('verification.register_optional')}
                    </p>
                    <Form action="/register" method="post" className="auth-form">
                        {({ errors, processing }) => (
                            <>
                                <div className="field">
                                    <label htmlFor="name">{t('auth.name_label')}</label>
                                    <input
                                        id="name"
                                        type="text"
                                        name="name"
                                        autoComplete="name"
                                        placeholder={t('auth.name_placeholder')}
                                        required
                                        maxLength={255}
                                        aria-invalid={Boolean(errors.name)}
                                        aria-describedby={errors.name ? 'name-error' : undefined}
                                    />
                                    {errors.name && (
                                        <p id="name-error" className="field-error" role="alert">
                                            {errors.name}
                                        </p>
                                    )}
                                </div>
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
                                        <p id="email-error" className="field-error" role="alert">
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
                                        autoComplete="new-password"
                                        placeholder={t('auth.password_placeholder')}
                                        minLength={8}
                                        required
                                        aria-invalid={Boolean(errors.password)}
                                        aria-describedby={errors.password ? 'password-error' : undefined}
                                    />
                                    {errors.password && (
                                        <p id="password-error" className="field-error" role="alert">
                                            {errors.password}
                                        </p>
                                    )}
                                </div>
                                <div className="field">
                                    <label htmlFor="password_confirmation">{t('auth.confirm_password')}</label>
                                    <input
                                        id="password_confirmation"
                                        type="password"
                                        name="password_confirmation"
                                        autoComplete="new-password"
                                        placeholder={t('auth.confirm_password_placeholder')}
                                        minLength={8}
                                        required
                                        aria-invalid={Boolean(errors.password_confirmation)}
                                        aria-describedby={
                                            errors.password_confirmation ? 'confirmation-error' : undefined
                                        }
                                    />
                                    {errors.password_confirmation && (
                                        <p id="confirmation-error" className="field-error" role="alert">
                                            {errors.password_confirmation}
                                        </p>
                                    )}
                                </div>
                                <button type="submit" className="button auth-submit" disabled={processing}>
                                    {processing ? t('auth.creating_account') : t('auth.create_account')}{' '}
                                    <span aria-hidden="true">↗</span>
                                </button>
                            </>
                        )}
                    </Form>
                    <p className="auth-switch">
                        {t('auth.have_account')}
                        <Link href="/login">{t('auth.go_login_arrow')}</Link>
                    </p>
                </section>
            </div>
        </SiteLayout>
    );
}
