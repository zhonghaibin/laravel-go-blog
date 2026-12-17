import { Link } from '@inertiajs/react';
import { t } from '@/i18n';
import SiteLayout from '@/layouts/SiteLayout';
import type { ArticleHeading, ContentPage } from '@/types/site';
export default function Page({
    page,
    content_html,
    headings,
}: {
    page: ContentPage;
    content_html: string;
    headings: ArticleHeading[];
}) {
    return (
        <SiteLayout>
            <div className="content-grid article-layout">
                <article className="article-detail">
                    <Link href="/" className="back-link">
                        {t('common.back_site')}
                    </Link>
                    <h1>{page.title}</h1>
                    <p className="field-hint">{t('pages.updated', { date: page.updated_at?.slice(0, 10) ?? '' })}</p>
                    {page.summary && <p className="article-summary">{page.summary}</p>}
                    <div className="rich-content article-body" dangerouslySetInnerHTML={{ __html: content_html }} />
                </article>
                <aside className="home-aside article-aside">
                    {headings?.length > 0 && (
                        <nav className="article-toc" aria-label={t('posts.toc')}>
                            <h2>{t('posts.toc')}</h2>
                            {headings.map((heading) => (
                                <a
                                    key={heading.id}
                                    href={`#${heading.id}`}
                                    style={{ paddingLeft: (heading.level - 2) * 12 }}
                                >
                                    {heading.text}
                                </a>
                            ))}
                        </nav>
                    )}
                </aside>
            </div>
        </SiteLayout>
    );
}
