// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from 'vite-plus/test';
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import type { Root } from 'react-dom/client';
import RichTextEditor from './RichTextEditor';

let container: HTMLDivElement;
let root: Root;

beforeEach(() => {
    Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
    // jsdom does not implement browser text layout measurements.
    Object.defineProperty(Range.prototype, 'getClientRects', { configurable: true, value: () => [] });
    Object.defineProperty(Range.prototype, 'getBoundingClientRect', { configurable: true, value: () => new DOMRect() });
    container = document.createElement('div');
    document.body.appendChild(container);
    root = createRoot(container);
});
afterEach(async () => {
    await act(async () => {
        root.unmount();
    });
    container.remove();
});

describe('富文本编辑器', () => {
    it('保留排版并将标题编辑回传到表单', async () => {
        const changed = vi.fn();
        await act(async () => {
            root.render(<RichTextEditor value="<p>原有正文</p>" onChange={changed} />);
        });
        const heading = container.querySelector<HTMLButtonElement>('button[title="二级标题"]');
        expect(heading?.disabled).toBe(false);
        await act(async () => {
            heading?.click();
            await new Promise(requestAnimationFrame);
        });
        expect(container.querySelector('h2')?.textContent).toBe('原有正文');
        expect(changed).toHaveBeenCalledWith(expect.stringContaining('<h2>原有正文</h2>'));
    });
    it('恢复草稿内容时更新编辑区，提交中禁用编辑', async () => {
        const changed = vi.fn();
        await act(async () => {
            root.render(<RichTextEditor value="<p>原文</p>" onChange={changed} />);
        });
        await act(async () => {
            root.render(<RichTextEditor value="<p>恢复的草稿</p>" onChange={changed} disabled />);
        });
        expect(container.querySelector('[role="textbox"]')?.textContent).toBe('恢复的草稿');
        expect(container.querySelector('[role="textbox"]')?.getAttribute('contenteditable')).toBe('false');
        expect(container.querySelector<HTMLButtonElement>('button[title="插入网络图片"]')?.disabled).toBe(true);
    });
    it('拒绝无效的网络图片地址并保留编辑内容', async () => {
        await act(async () => {
            root.render(<RichTextEditor value="<p>正文</p>" onChange={() => {}} />);
        });
        await act(async () => {
            container.querySelector<HTMLButtonElement>('button[title="插入网络图片"]')?.click();
        });
        const insert = Array.from(container.querySelectorAll<HTMLButtonElement>('.url-panel button')).find(
            (button) => button.textContent === '插入',
        );
        await act(async () => {
            insert?.click();
        });
        expect(container.querySelector('[role="alert"]')?.textContent).toContain('请输入完整');
        expect(container.querySelector('[role="textbox"]')?.textContent).toBe('正文');
    });
});
