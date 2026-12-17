import { Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import { t } from '@/i18n';
import { communityRequest } from '@/components/communityRequest';
import { messageRestrictionText } from '@/components/MemberActions';
import type { MessageRecipient } from '@/types/site';

export default function MessageRecipientPreview({
    recipientID,
    onAvailability,
}: {
    recipientID: string;
    onAvailability: (id: string, allowed: boolean) => void;
}) {
    const [result, setResult] = useState<{ id: string; data?: MessageRecipient; error?: string } | null>(null);
    const [revision, setRevision] = useState(0);
    useEffect(() => {
        const refresh = () => setRevision((value) => value + 1);
        window.addEventListener('relationships:changed', refresh);
        return () => window.removeEventListener('relationships:changed', refresh);
    }, []);
    useEffect(() => {
        onAvailability(recipientID, false);
        setResult(null);
        if (!/^[1-9][0-9]*$/.test(recipientID)) return;
        const controller = new AbortController();
        const timer = window.setTimeout(() => {
            void communityRequest<MessageRecipient>(
                '/account/message-recipients/' + recipientID,
                'GET',
                undefined,
                controller.signal,
            )
                .then((data) => {
                    if (controller.signal.aborted) return;
                    setResult({ id: recipientID, data });
                    onAvailability(recipientID, data.relationship?.can_message === true);
                })
                .catch((reason: unknown) => {
                    if (!controller.signal.aborted) {
                        setResult({
                            id: recipientID,
                            error: reason instanceof Error ? reason.message : t('community.request_failed'),
                        });
                    }
                });
        }, 250);
        return () => {
            window.clearTimeout(timer);
            controller.abort();
        };
    }, [recipientID, onAvailability, revision]);

    if (!recipientID || !/^[1-9][0-9]*$/.test(recipientID)) return null;
    if (result?.id !== recipientID)
        return (
            <p className="field-hint" role="status">
                {t('social.recipient_loading')}
            </p>
        );
    if (result.error)
        return (
            <div role="alert">
                <p className="field-error">{result.error}</p>
                <button type="button" className="text-button" onClick={() => setRevision((value) => value + 1)}>
                    {t('common.reload')}
                </button>
            </div>
        );
    return (
        <div className="recipient-preview" role="status">
            <Link href={'/members/' + result.data?.member?.id}>{result.data?.member?.name}</Link>
            <span className={result.data?.relationship?.can_message ? 'field-hint' : 'field-error'}>
                {result.data?.relationship?.can_message
                    ? t('social.recipient_ready')
                    : messageRestrictionText(result.data?.relationship?.message_reason)}
            </span>
        </div>
    );
}
