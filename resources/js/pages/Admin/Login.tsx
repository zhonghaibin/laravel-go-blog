import { t } from '@/i18n';
import { Form, Link, usePage } from '@inertiajs/react';
import type { SharedProps } from '@/types/site';

export default function Login() {
    const { status } = usePage<SharedProps>().props;
    return (
        <main className="admin-login-shell">
            <section className="admin-login-story">
                <Link href="/" className="admin-login-brand">
                    {t('admin_login.brand')}
                </Link>
                <div>
                    <p className="eyebrow">{t('admin_login.eyebrow')}</p>
                    <h1>
                        {t('admin_login.heading_lead')}
                        <br />
                        {t('admin_login.heading_emphasis')}
                        <span>{t('admin_login.heading_end')}</span>
                    </h1>
                    <p>
                        {t('admin_login.intro_lead')}
                        <br />
                        {t('admin_login.intro_end')}
                    </p>
                </div>
                <span>{t('admin_login.motto')}</span>
            </section>
            <section className="admin-login-panel">
                <div className="admin-login-card">
                    <p className="eyebrow">{t('admin_login.welcome')}</p>
                    <h2>{t('admin_login.title')}</h2>
                    <p>{t('admin_login.description')}</p>
                    {typeof status === 'string' && status && (
                        <div className="notice" role="status">
                            {status}
                        </div>
                    )}
                    <Form action="/admin/login" method="post" className="auth-form">
                        {({ errors, processing }) => (
                            <>
                                <div className="field">
                                    <label htmlFor="email">{t('admin_login.email')}</label>
                                    <input
                                        id="email"
                                        name="email"
                                        type="email"
                                        autoComplete="username"
                                        required
                                        maxLength={255}
                                        placeholder={t('auth.email_placeholder')}
                                    />
                                    {errors.email && (
                                        <p className="field-error" role="alert">
                                            {errors.email}
                                        </p>
                                    )}
                                </div>
                                <div className="field">
                                    <label htmlFor="password">{t('auth.password')}</label>
                                    <input
                                        id="password"
                                        name="password"
                                        type="password"
                                        autoComplete="current-password"
                                        required
                                    />
                                    {errors.password && (
                                        <p className="field-error" role="alert">
                                            {errors.password}
                                        </p>
                                    )}
                                </div>
                                <button className="button auth-submit" disabled={processing}>
                                    {processing ? t('admin_login.verifying') : t('admin_login.submit')}
                                </button>
                            </>
                        )}
                    </Form>
                    <div className="auth-help">
                        <Link href="/forgot-password">{t('auth.forgot_password_link')}</Link>
                        <Link href="/email/verify">{t('auth.verify_email')}</Link>
                    </div>
                    <Link href="/" className="back-link">
                        {t('common.back_site_home')}
                    </Link>
                </div>
            </section>
        </main>
    );
}
