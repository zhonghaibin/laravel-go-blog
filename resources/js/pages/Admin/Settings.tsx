import { t } from '@/i18n';
import { useAdminPermission } from '@/components/AdminCan';
import { Link, useForm, usePage } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import AdminFormErrors from '@/components/AdminFormErrors';
import type { SiteSettings, SharedProps } from '@/types/site';

function SettingsForm({ settings, siteURL }: { settings: SiteSettings; siteURL: string }) {
    const canManage = useAdminPermission('settings.manage');
    const { site, auth } = usePage<SharedProps>().props;
    const form = useForm({
        name: settings.name,
        description: settings.description,
        image: settings.image,
        footer_text: settings.footer_text,
        registration_open: settings.registration_open,
        require_email_verification: settings.require_email_verification ?? false,
        current_password: '',
        show_active_users: settings.show_active_users ?? true,
        show_popular_posts: settings.show_popular_posts ?? true,
        show_latest_comments: settings.show_latest_comments ?? true,
        comments_enabled: settings.comments_enabled ?? true,
        comments_require_approval: settings.comments_require_approval ?? true,
        indexable: settings.indexable,
        version: settings.version,
    });
    return (
        <form
            className="admin-form"
            onSubmit={(e) => {
                e.preventDefault();
                if (!canManage) return;
                form.transform(({ require_email_verification, current_password, ...data }) =>
                    require_email_verification !== (settings.require_email_verification ?? false)
                        ? { ...data, require_email_verification, current_password }
                        : data,
                );
                form.put('/admin/settings', {
                    preserveScroll: true,
                    onSuccess: (page) => {
                        const saved = page.props.settings as SiteSettings;
                        const data = {
                            name: saved.name,
                            description: saved.description,
                            image: saved.image,
                            footer_text: saved.footer_text,
                            registration_open: saved.registration_open,
                            require_email_verification: saved.require_email_verification ?? false,
                            current_password: '',
                            show_active_users: saved.show_active_users ?? true,
                            show_popular_posts: saved.show_popular_posts ?? true,
                            show_latest_comments: saved.show_latest_comments ?? true,
                            comments_enabled: saved.comments_enabled ?? true,
                            comments_require_approval: saved.comments_require_approval ?? true,
                            indexable: saved.indexable,
                            version: saved.version,
                        };
                        form.setData(data);
                        form.setDefaults(data);
                    },
                });
            }}
        >
            <fieldset disabled={form.processing || !canManage} className="admin-form-fields">
                <AdminFormErrors errors={form.errors} />
                <section className="admin-card admin-settings-section">
                    <div className="admin-card-heading">
                        <div>
                            <h2>{t('settings.basic_info')}</h2>
                            <p>{t('settings.basic_description')}</p>
                        </div>
                    </div>
                    <div className="field">
                        <label htmlFor="site-name">{t('settings.site_name')}</label>
                        <input
                            id="site-name"
                            required
                            maxLength={100}
                            value={form.data.name}
                            onChange={(e) => form.setData('name', e.target.value)}
                        />
                    </div>
                    <div className="field">
                        <label htmlFor="site-description">{t('settings.description_label')}</label>
                        <textarea
                            id="site-description"
                            required
                            maxLength={300}
                            rows={3}
                            value={form.data.description}
                            onChange={(e) => form.setData('description', e.target.value)}
                        />
                    </div>
                    <div className="field">
                        <label htmlFor="site-footer">{t('settings.footer_text')}</label>
                        <input
                            id="site-footer"
                            maxLength={300}
                            value={form.data.footer_text}
                            onChange={(e) => form.setData('footer_text', e.target.value)}
                        />
                    </div>
                    <label className="admin-check">
                        <input
                            type="checkbox"
                            checked={form.data.registration_open}
                            onChange={(e) => form.setData('registration_open', e.target.checked)}
                        />
                        <span>
                            {t('settings.allow_registration')}
                            <small>{t('settings.registration_hint')}</small>
                        </span>
                    </label>
                </section>
                <section className="admin-card admin-settings-section">
                    <div className="admin-card-heading">
                        <div>
                            <h2>{t('settings.seo_heading')}</h2>
                            <p>{t('settings.seo_description')}</p>
                        </div>
                    </div>
                    <div className="field">
                        <label htmlFor="site-image">{t('settings.share_image')}</label>
                        <input
                            id="site-image"
                            type="url"
                            maxLength={2000}
                            placeholder={t('settings.image_placeholder')}
                            value={form.data.image}
                            onChange={(e) => form.setData('image', e.target.value)}
                        />
                        <small>{t('settings.share_image_hint')}</small>
                    </div>
                    <label className="admin-check">
                        <input
                            type="checkbox"
                            checked={form.data.indexable}
                            onChange={(e) => form.setData('indexable', e.target.checked)}
                        />
                        <span>
                            {t('settings.allow_indexing')}
                            <small>{t('settings.indexing_hint')}</small>
                        </span>
                    </label>
                    <div className="admin-info">
                        <strong>{t('settings.current_domain')}</strong>
                        <p>{siteURL}</p>
                        <small>{t('settings.domain_hint')}</small>
                    </div>
                    <div className="admin-resource-links">
                        <a href="/sitemap.xml" target="_blank" rel="noopener noreferrer">
                            {t('settings.view_sitemap')}
                        </a>
                        <a href="/robots.txt" target="_blank" rel="noopener noreferrer">
                            {t('settings.view_robots')}
                        </a>
                        <a href="/feed.xml" target="_blank" rel="noopener noreferrer">
                            {t('settings.view_feed')}
                        </a>
                    </div>
                </section>
                <section className="admin-card admin-settings-section" aria-labelledby="sidebar-settings-heading">
                    <div className="admin-card-heading">
                        <div>
                            <h2 id="sidebar-settings-heading">{t('settings.sidebar_heading')}</h2>
                            <p>{t('settings.sidebar_description')}</p>
                        </div>
                    </div>
                    <label className="admin-check">
                        <input
                            id="site-show-active-users"
                            name="show_active_users"
                            type="checkbox"
                            checked={form.data.show_active_users}
                            onChange={(event) => form.setData('show_active_users', event.target.checked)}
                        />
                        <span>{t('settings.show_active_users')}</span>
                    </label>
                    <label className="admin-check">
                        <input
                            id="site-show-popular-posts"
                            name="show_popular_posts"
                            type="checkbox"
                            checked={form.data.show_popular_posts}
                            onChange={(event) => form.setData('show_popular_posts', event.target.checked)}
                        />
                        <span>{t('settings.show_popular_posts')}</span>
                    </label>
                    <label className="admin-check">
                        <input
                            id="site-show-latest-comments"
                            name="show_latest_comments"
                            type="checkbox"
                            checked={form.data.show_latest_comments}
                            onChange={(event) => form.setData('show_latest_comments', event.target.checked)}
                        />
                        <span>{t('settings.show_latest_comments')}</span>
                    </label>
                </section>
                <section className="admin-card admin-settings-section">
                    <div className="admin-card-heading">
                        <div>
                            <h2>{t('settings.comments_heading')}</h2>
                            <p>{t('settings.comments_description')}</p>
                        </div>
                    </div>
                    <label className="admin-check">
                        <input
                            type="checkbox"
                            checked={form.data.comments_enabled}
                            onChange={(event) => form.setData('comments_enabled', event.target.checked)}
                        />
                        <span>
                            {t('settings.allow_comments')}
                            <small>{t('settings.comments_hint')}</small>
                        </span>
                    </label>
                    <label className="admin-check">
                        <input
                            type="checkbox"
                            checked={form.data.comments_require_approval}
                            onChange={(event) => form.setData('comments_require_approval', event.target.checked)}
                        />
                        <span>
                            {t('settings.require_approval')}
                            <small>{t('settings.approval_hint')}</small>
                        </span>
                    </label>
                </section>
                <section className="admin-card admin-settings-section">
                    <h2>{t('verification.settings_title')}</h2>
                    <label className="admin-check">
                        <input
                            type="checkbox"
                            checked={form.data.require_email_verification}
                            disabled={
                                !form.data.require_email_verification &&
                                (!site?.mail_available || !auth?.user?.email_verified)
                            }
                            onChange={(event) => form.setData('require_email_verification', event.target.checked)}
                        />
                        <span>
                            {t('verification.switch')}
                            <small>{t('verification.switch_hint')}</small>
                        </span>
                    </label>
                    {canManage && (
                        <Link href="/admin/settings/mail" className="text-button">
                            {t('mail.title')}
                        </Link>
                    )}
                    {!site?.mail_available && (
                        <p className="community-note">{t('verification.configure_mail_first')}</p>
                    )}
                    {!auth?.user?.email_verified && (
                        <p className="community-note">
                            {t('verification.verify_admin_first')}{' '}
                            <Link href="/account#email-verification">{t('auth.verify_email')}</Link>
                        </p>
                    )}
                    {form.data.require_email_verification !== (settings.require_email_verification ?? false) && (
                        <div className="field">
                            <label htmlFor="verification-password">{t('auth.current_password')}</label>
                            <input
                                id="verification-password"
                                type="password"
                                autoComplete="current-password"
                                required
                                value={form.data.current_password}
                                onChange={(event) => form.setData('current_password', event.target.value)}
                            />
                        </div>
                    )}
                </section>
                <div className="admin-savebar">
                    <span>{t('settings.save_hint')}</span>
                    <button className="button" disabled={form.processing}>
                        {form.processing ? t('common.saving') : t('settings.save')}
                    </button>
                </div>
            </fieldset>
        </form>
    );
}
export default function Settings(props: { settings: SiteSettings; siteURL: string }) {
    return (
        <AdminLayout title={t('admin.settings')} description={t('settings.page_description')}>
            <SettingsForm {...props} />
        </AdminLayout>
    );
}
