import { locale, t } from '@/i18n';
import { Link } from '@inertiajs/react';

export default function PostMeta({
    author,
    authorID,
    date,
    body,
    readingMinutes,
}: {
    author: string;
    authorID?: number;
    date: string;
    body: string;
    readingMinutes?: number;
}) {
    const formattedDate = new Date(date).toLocaleDateString(locale, {
        year: 'numeric',
        month: 'long',
        day: 'numeric',
        timeZone: 'Asia/Shanghai',
    });
    return (
        <div className="post-meta">
            <span className="author-dot" aria-hidden="true" />
            {authorID ? <Link href={`/members/${authorID}`}>{author}</Link> : <span>{author}</span>}
            <span className="meta-divider" aria-hidden="true">
                /
            </span>
            <time dateTime={date}>{formattedDate}</time>
            <span className="meta-divider" aria-hidden="true">
                /
            </span>
            <span>
                {t('posts.reading_time', {
                    minutes: readingMinutes ?? Math.max(1, Math.ceil(Array.from(body).length / 400)),
                })}
            </span>
        </div>
    );
}
