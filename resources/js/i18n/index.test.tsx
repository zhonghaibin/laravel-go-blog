// @vitest-environment node
import { describe, expect, it, vi } from 'vite-plus/test';
import type { ReactNode } from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { locale, t } from '@/i18n';
import type { TranslationKey } from '@/i18n';
import Translation from '@/i18n/Translation';
import Pagination from '@/components/Pagination';
import PostMeta from '@/components/PostMeta';

vi.mock('@inertiajs/react', () => ({
    Link: ({ href, children }: { href: string; children: ReactNode }) => <a href={href}>{children}</a>,
}));

describe('前端语言包', () => {
    it('读取按钮文案并保留分页中的零值', () => {
        expect(t('common.save_changes')).toBe('保存修改');
        expect(t('common.page_summary', { current: 0, total: 5 })).toBe('第 0 / 5 页');
        expect(locale).toBe('zh-CN');
    });

    it('缺少词条时返回键名，缺少参数时保留占位符', () => {
        expect(t('missing.message' as TranslationKey)).toBe('missing.message');
        expect(t('common.page_summary', { current: 2 })).toBe('第 2 / {total} 页');
    });

    it('原样插入特殊字符，不递归替换参数中的占位符', () => {
        const title = '<script>alert(1)</script>{title}$&';
        expect(t('admin_posts.delete_confirm', { title })).toBe(`确定永久删除「${title}」吗？`);
        const markup = renderToStaticMarkup(<p>{t('admin_posts.delete_confirm', { title })}</p>);
        expect(markup).toContain('&lt;script&gt;');
        expect(markup).not.toContain('<script>');
        expect(markup).toContain('{title}$&amp;');
    });

    it('整句插槽保留可点击链接并转义用户文字', () => {
        const markup = renderToStaticMarkup(
            <Translation
                message="comments.verification_required"
                slots={{ verify: <a href="/email/verify">{t('auth.verify_email')}</a> }}
            />,
        );
        expect(markup).toBe('请先<a href="/email/verify">验证邮箱</a>再参与讨论。');
        expect(
            renderToStaticMarkup(<Translation message="account.greeting" slots={{ name: '<img src=x>{name}' }} />),
        ).toBe('你好，&lt;img src=x&gt;{name}');
        expect(renderToStaticMarkup(<Translation message="account.greeting" slots={{}} />)).toBe('你好，{name}');
    });

    it('分页与阅读时间显示完整参数文案', () => {
        const markup = renderToStaticMarkup(
            <Pagination
                page={{ current_page: 2, last_page: 3, total: 9, prev_page_url: '/?page=1', next_page_url: '/?page=3' }}
            />,
        );
        expect(markup).toContain('第 2 / 3 页');
        expect(markup).toContain('href="/?page=1">← 上一页</a>');
        expect(markup).toContain('href="/?page=3">下一页 →</a>');
        const meta = renderToStaticMarkup(
            <PostMeta author="读者" date="2026-12-16T18:00:00Z" body="正文" readingMinutes={7} />,
        );
        expect(meta).toContain('约 7 分钟阅读');
        expect(meta).toContain('2026年12月17日');
    });
});
