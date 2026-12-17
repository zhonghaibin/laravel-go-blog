import { t } from '@/i18n';
import { Link } from '@inertiajs/react';
import SiteLayout from '@/layouts/SiteLayout';
import PostEditor from '@/components/PostEditor';

export default function Create() {
    return (
        <SiteLayout>
            <div className="editor-width">
                <Link href="/" className="back-link">
                    {t('posts.back_list_arrow')}
                </Link>
                <div className="page-heading">
                    <p className="eyebrow">{t('posts.create_eyebrow')}</p>
                    <h1>
                        {t('posts.create_heading_lead')}
                        <span className="serif-accent">{t('posts.create_heading_end')}</span>
                    </h1>
                    <p>{t('posts.create_description')}</p>
                </div>
                <PostEditor />
            </div>
        </SiteLayout>
    );
}
