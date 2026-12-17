import messages from '../../../lang/zh_CN/frontend.json';

export const locale = 'zh-CN';
export type TranslationKey = keyof typeof messages;
export type TranslationParams = Record<string, string | number>;

export function t(key: TranslationKey, params: TranslationParams = {}): string {
    const message = messages?.[key] ?? key;
    return message.replace(/\{([A-Za-z][A-Za-z0-9_]*)\}/g, (placeholder, name: string) =>
        Object.hasOwn(params, name) ? String(params[name]) : placeholder,
    );
}
