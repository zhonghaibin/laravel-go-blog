import { Link, usePage } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';
import { t } from '@/i18n';
import { communityRequest } from '@/components/communityRequest';
import type { ConnectedMember, MemberRelationship, MessageReason, MessageRecipient, SharedProps } from '@/types/site';

export function messageRestrictionText(reason?: MessageReason): string {
    switch (reason) {
        case 'login':
            return t('social.reason_login');
        case 'self':
            return t('social.reason_self');
        case 'verification':
            return t('social.reason_verification');
        case 'closed':
            return t('social.reason_closed');
        case 'following':
            return t('social.reason_following');
        case 'mutual':
            return t('social.reason_mutual');
        default:
            return t('social.reason_unavailable');
    }
}

export default function MemberActions({
    member,
    relationship,
    onChanged,
}: {
    member: ConnectedMember;
    relationship?: MemberRelationship;
    onChanged?: () => void;
}) {
    const { auth } = usePage<SharedProps>().props;
    const viewer = auth?.user;
    const [state, setState] = useState<MemberRelationship | null>(relationship ?? null);
    const [pending, setPending] = useState(false);
    const [confirming, setConfirming] = useState(false);
    const [error, setError] = useState('');
    const [revision, setRevision] = useState(0);
    const mutating = useRef(false);

    useEffect(() => {
        setState(relationship ?? null);
        setConfirming(false);
        setError('');
        if (relationship || !viewer || viewer.id === member.id) return;
        const controller = new AbortController();
        void communityRequest<MessageRecipient>(
            '/account/message-recipients/' + member.id,
            'GET',
            undefined,
            controller.signal,
        )
            .then((data) => {
                if (!controller.signal.aborted) setState(data.relationship);
            })
            .catch((reason: unknown) => {
                if (!controller.signal.aborted)
                    setError(reason instanceof Error ? reason.message : t('community.request_failed'));
            });
        return () => controller.abort();
    }, [member.id, relationship, viewer?.id, revision]);

    if (viewer?.id === member.id) return null;
    if (!viewer)
        return (
            <Link href="/login" className="text-button">
                {t('social.login')}
            </Link>
        );

    const change = async (kind: 'follow' | 'block', enabled: boolean) => {
        if (mutating.current) return;
        mutating.current = true;
        setPending(true);
        setError('');
        try {
            const data = await communityRequest<{ relationship: MemberRelationship }>(
                '/members/' + member.id + '/' + kind,
                enabled ? 'POST' : 'DELETE',
            );
            setState(data.relationship);
            setConfirming(false);
            window.dispatchEvent(new Event('relationships:changed'));
            onChanged?.();
        } catch (reason) {
            setError(reason instanceof Error ? reason.message : t('community.request_failed'));
        } finally {
            mutating.current = false;
            setPending(false);
        }
    };

    return (
        <div className="social-actions" aria-busy={pending}>
            {!state && !error && (
                <span className="field-hint" role="status">
                    {t('social.relationship_loading')}
                </span>
            )}
            {state && (
                <div className="button-row">
                    {!state.blocked && (
                        <button
                            type="button"
                            className={state.following ? 'button button-small button-quiet' : 'button button-small'}
                            disabled={pending || (!state.following && !state.can_follow)}
                            onClick={() => void change('follow', !state.following)}
                        >
                            {state.following ? t('social.unfollow') : t('social.follow')}
                        </button>
                    )}
                    {state.following && state.follows_you && <span className="status-badge">{t('social.mutual')}</span>}
                    {!state.following && state.follows_you && (
                        <span className="field-hint">{t('social.follows_you')}</span>
                    )}
                    {state.can_message ? (
                        <Link href={'/account/messages?recipient=' + member.id} className="text-button">
                            {t('social.send_message')}
                        </Link>
                    ) : (
                        <span className="field-hint">{messageRestrictionText(state.message_reason)}</span>
                    )}
                    <button
                        type="button"
                        className="text-button danger-text"
                        disabled={pending}
                        onClick={() => (state.blocked ? void change('block', false) : setConfirming(true))}
                    >
                        {state.blocked ? t('social.unblock') : t('social.block')}
                    </button>
                </div>
            )}
            {confirming && (
                <div className="comment-confirm">
                    <p>{t('social.block_hint')}</p>
                    <div className="button-row">
                        <button
                            type="button"
                            className="button button-small button-danger"
                            disabled={pending}
                            onClick={() => void change('block', true)}
                        >
                            {t('social.confirm_block')}
                        </button>
                        <button
                            type="button"
                            className="text-button"
                            disabled={pending}
                            onClick={() => setConfirming(false)}
                        >
                            {t('common.cancel')}
                        </button>
                    </div>
                </div>
            )}
            {error && (
                <div role="alert">
                    <p className="field-error">{error}</p>
                    {!state && (
                        <button type="button" className="text-button" onClick={() => setRevision((value) => value + 1)}>
                            {t('common.reload')}
                        </button>
                    )}
                </div>
            )}
        </div>
    );
}
