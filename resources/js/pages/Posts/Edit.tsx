import { t } from '@/i18n';
import { Link } from '@inertiajs/react';
import SiteLayout from '@/layouts/SiteLayout';
import PostEditor from '@/components/PostEditor';
import type { Post } from '@/types/site';

export default function Edit({ post, initialHTML }: { post: Post; initialHTML: string }) {
    return (
        <SiteLayout>
            <div className="editor-width">
                <Link href={`/posts/${post.id}`} className="back-link">
                    {t('posts.back_article')}
                </Link>
                <div className="page-heading">
                    <p className="eyebrow">{t('posts.edit_eyebrow')}</p>
                    <h1>
                        {t('posts.edit_heading_lead')}
                        <span className="serif-accent">{t('posts.edit_heading_end')}</span>
                    </h1>
                    <p>{t('posts.edit_description')}</p>
                </div>
                <PostEditor key={post.id} post={post} initialHTML={initialHTML} />
            </div>
        </SiteLayout>
    );
}
