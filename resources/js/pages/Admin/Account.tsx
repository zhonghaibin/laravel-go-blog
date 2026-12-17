import { t } from '@/i18n';
import { Form, usePage } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import AdminFormErrors from '@/components/AdminFormErrors';
import type { SharedProps } from '@/types/site';

export default function Account() {
    const { auth } = usePage<SharedProps>().props;
    return (
        <AdminLayout title={t('account.security')} description={t('admin_account.description')}>
            <section className="admin-card admin-account">
                <div className="admin-card-heading">
                    <div>
                        <h2>{t('admin_account.password_heading')}</h2>
                        <p>{t('admin_account.current', { name: auth?.user?.name ?? '' })}</p>
                    </div>
                </div>
                <Form action="/admin/account/password" method="put" className="admin-form" resetOnSuccess>
                    {({ processing, errors }) => (
                        <fieldset disabled={processing} className="admin-form-fields">
                            <AdminFormErrors errors={errors} />
                            <div className="field">
                                <label htmlFor="current-password">{t('auth.current_password')}</label>
                                <input
                                    id="current-password"
                                    name="current_password"
                                    type="password"
                                    autoComplete="current-password"
                                    required
                                />
                            </div>
                            <div className="field">
                                <label htmlFor="new-password">{t('auth.new_password')}</label>
                                <input
                                    id="new-password"
                                    name="password"
                                    type="password"
                                    minLength={8}
                                    autoComplete="new-password"
                                    required
                                />
                                <small>{t('auth.password_minimum_short')}</small>
                            </div>
                            <div className="field">
                                <label htmlFor="password-confirmation">{t('auth.confirm_new_password')}</label>
                                <input
                                    id="password-confirmation"
                                    name="password_confirmation"
                                    type="password"
                                    minLength={8}
                                    autoComplete="new-password"
                                    required
                                />
                            </div>
                            <div className="admin-info">{t('admin_account.session_hint')}</div>
                            <button className="button" disabled={processing}>
                                {processing ? t('common.updating') : t('account.update_password')}
                            </button>
                        </fieldset>
                    )}
                </Form>
            </section>
        </AdminLayout>
    );
}
