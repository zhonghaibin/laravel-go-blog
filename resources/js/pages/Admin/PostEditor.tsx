import { t } from '@/i18n';
import { Link } from '@inertiajs/react';
import AdminLayout from '@/layouts/AdminLayout';
import PostEditor from '@/components/PostEditor';
import type { Post } from '@/types/site';

export default function Editor({ post, initialHTML }: { post?: Post; initialHTML?: string }) {
    return (
        <AdminLayout
            title={post ? t('posts.edit_title') : t('posts.create_title')}
            description={t('admin_posts.editor_description')}
            actions={
                <div className="button-row">
                    <Link href="/admin/posts" className="button button-quiet">
                        {t('posts.return_list')}
                    </Link>
                    {post && (
                        <Link href={`/posts/${post.id}`} className="button button-quiet">
                            {t('posts.view_article')}
                        </Link>
                    )}
                </div>
            }
        >
            <section className="admin-card admin-editor">
                <PostEditor key={post?.id ?? 'new'} post={post} initialHTML={initialHTML} basePath="/admin/posts" />
            </section>
        </AdminLayout>
    );
}
