import { Link, useForm, usePage } from '@inertiajs/react';
import { t } from '@/i18n';
import AdminLayout from '@/layouts/AdminLayout';
import AdminFormErrors from '@/components/AdminFormErrors';
import type { MailSettings, SharedProps } from '@/types/site';

export default function MailSettingsPage({
    settings,
    has_password,
    available,
}: {
    settings: MailSettings;
    has_password: boolean;
    available: boolean;
}) {
    const { site } = usePage<SharedProps>().props;
    const form = useForm({ ...settings, password: '', clear_password: false, current_password: '' });
    return (
        <AdminLayout title={t('mail.title')} description={t('mail.description')}>
            <form
                className="admin-form"
                onSubmit={(event) => {
                    event.preventDefault();
                    form.put('/admin/settings/mail', {
                        preserveScroll: true,
                        onSuccess: (page) => {
                            const saved = {
                                ...(page.props.settings as MailSettings),
                                password: '',
                                clear_password: false,
                                current_password: '',
                            };
                            form.setData(saved);
                            form.setDefaults(saved);
                        },
                    });
                }}
            >
                <fieldset className="admin-form-fields" disabled={form.processing}>
                    <AdminFormErrors errors={form.errors} />
                    <section className="admin-card admin-settings-section">
                        <h2>{t('mail.connection')}</h2>
                        <p className="community-note">{available ? t('mail.available') : t('mail.unavailable')}</p>
                        <label className="admin-check">
                            <input
                                type="checkbox"
                                checked={form.data.enabled}
                                onChange={(e) => form.setData('enabled', e.target.checked)}
                            />
                            <span>{t('mail.enabled')}</span>
                        </label>
                        {site?.require_email_verification && <p className="field-hint">{t('mail.required_hint')}</p>}
                        <div className="settings-grid">
                            <div className="field">
                                <label htmlFor="smtp-host">{t('mail.host')}</label>
                                <input
                                    id="smtp-host"
                                    maxLength={253}
                                    required={form.data.enabled}
                                    value={form.data.host}
                                    onChange={(e) => form.setData('host', e.target.value)}
                                    autoComplete="off"
                                />
                            </div>
                            <div className="field">
                                <label htmlFor="smtp-port">{t('mail.port')}</label>
                                <input
                                    id="smtp-port"
                                    type="number"
                                    min={1}
                                    max={65535}
                                    required
                                    value={form.data.port}
                                    onChange={(e) => form.setData('port', Number(e.target.value))}
                                />
                            </div>
                            <div className="field">
                                <label htmlFor="smtp-encryption">{t('mail.encryption')}</label>
                                <select
                                    id="smtp-encryption"
                                    value={form.data.encryption}
                                    onChange={(e) =>
                                        form.setData('encryption', e.target.value as MailSettings['encryption'])
                                    }
                                >
                                    <option value="starttls">{t('mail.starttls')}</option>
                                    <option value="tls">{t('mail.tls')}</option>
                                    <option value="none">{t('mail.none')}</option>
                                </select>
                                <small>{t('mail.tls_hint')}</small>
                            </div>
                            <div className="field">
                                <label htmlFor="smtp-username">{t('mail.username')}</label>
                                <input
                                    id="smtp-username"
                                    maxLength={255}
                                    value={form.data.username}
                                    onChange={(e) => form.setData('username', e.target.value)}
                                    autoComplete="off"
                                />
                            </div>
                        </div>
                        <div className="field">
                            <label htmlFor="smtp-password">{t('mail.password')}</label>
                            <input
                                id="smtp-password"
                                type="password"
                                maxLength={2048}
                                value={form.data.password}
                                disabled={form.data.clear_password}
                                onChange={(e) => form.setData('password', e.target.value)}
                                autoComplete="new-password"
                            />
                            <small>{has_password ? t('mail.keep_password') : t('mail.no_password')}</small>
                        </div>
                        <label className="admin-check">
                            <input
                                type="checkbox"
                                checked={form.data.clear_password}
                                onChange={(e) => {
                                    form.setData('clear_password', e.target.checked);
                                    if (e.target.checked) form.setData('password', '');
                                }}
                            />
                            <span>{t('mail.clear_password')}</span>
                        </label>
                    </section>
                    <section className="admin-card admin-settings-section">
                        <h2>{t('mail.sender')}</h2>
                        <div className="field">
                            <label htmlFor="smtp-from">{t('mail.from_address')}</label>
                            <input
                                id="smtp-from"
                                type="email"
                                maxLength={255}
                                required={form.data.enabled}
                                value={form.data.from_address}
                                onChange={(e) => form.setData('from_address', e.target.value)}
                            />
                        </div>
                        <div className="field">
                            <label htmlFor="smtp-name">{t('mail.from_name')}</label>
                            <input
                                id="smtp-name"
                                maxLength={100}
                                value={form.data.from_name}
                                onChange={(e) => form.setData('from_name', e.target.value)}
                            />
                        </div>
                        <div className="field">
                            <label htmlFor="smtp-confirm">{t('auth.current_password')}</label>
                            <input
                                id="smtp-confirm"
                                type="password"
                                autoComplete="current-password"
                                required
                                value={form.data.current_password}
                                onChange={(e) => form.setData('current_password', e.target.value)}
                            />
                            <small>{t('mail.confirm_hint')}</small>
                        </div>
                    </section>
                    <div className="admin-savebar">
                        <Link href="/admin/settings">{t('admin.settings')}</Link>
                        <button className="button" disabled={form.processing}>
                            {form.processing ? t('common.saving') : t('mail.save')}
                        </button>
                    </div>
                </fieldset>
            </form>
        </AdminLayout>
    );
}
