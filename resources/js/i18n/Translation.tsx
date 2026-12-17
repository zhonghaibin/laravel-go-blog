import type { ReactNode } from 'react';
import { Fragment } from 'react';
import { t } from '@/i18n';
import type { TranslationKey } from '@/i18n';

export default function Translation({ message, slots }: { message: TranslationKey; slots: Record<string, ReactNode> }) {
    return t(message)
        .split(/(\{[A-Za-z][A-Za-z0-9_]*\})/g)
        .map((part, index) => {
            const name = part.slice(1, -1);
            return (
                <Fragment key={index}>
                    {part.startsWith('{') && Object.hasOwn(slots, name) ? slots[name] : part}
                </Fragment>
            );
        });
}
