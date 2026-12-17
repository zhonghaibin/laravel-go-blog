import { useEffect, useRef, useState } from 'react';
import { Link, usePage } from '@inertiajs/react';
import { t } from '@/i18n';
import { communityRequest } from '@/components/communityRequest';
import type { SharedProps } from '@/types/site';
type State = { likes_count: number; liked: boolean };
export default function LikeButton({
    kind,
    id,
    count = 0,
    liked = false,
}: {
    kind: 'post' | 'comment';
    id: number;
    count?: number;
    liked?: boolean;
}) {
    const { auth, site } = usePage<SharedProps>().props;
    const [state, setState] = useState<State>({ likes_count: count, liked });
    const [processing, setProcessing] = useState(false);
    const [error, setError] = useState('');
    const busy = useRef(false);
    const revision = useRef(0);
    const url = `/${kind === 'post' ? 'posts' : 'comments'}/${id}/like`;
    useEffect(() => {
        setState({ likes_count: count, liked });
    }, [id, count, liked, auth?.user?.id]);
    useEffect(() => {
        const controller = new AbortController();
        const refresh = (event: Event) => {
            const detail = (event as CustomEvent<{ target_type: string; target_id: number }>).detail;
            if (detail?.target_type === kind && detail.target_id === id && !busy.current) {
                const requestRevision = revision.current;
                void communityRequest<State>(url, 'GET', undefined, controller.signal)
                    .then((data) => {
                        if (!controller.signal.aborted && !busy.current && revision.current === requestRevision)
                            setState(data);
                    })
                    .catch(() => {});
            }
        };
        window.addEventListener('like:changed', refresh);
        return () => {
            controller.abort();
            window.removeEventListener('like:changed', refresh);
        };
    }, [url, id, kind]);
    const toggle = async () => {
        if (busy.current) return;
        busy.current = true;
        revision.current += 1;
        setProcessing(true);
        setError('');
        try {
            setState(await communityRequest<State>(url, state.liked ? 'DELETE' : 'POST'));
        } catch (reason) {
            setError(reason instanceof Error ? reason.message : t('community.request_failed'));
        } finally {
            busy.current = false;
            setProcessing(false);
        }
    };
    if (!auth?.user)
        return (
            <Link href="/login" className="text-button">
                {t('likes.action')} · {state.likes_count}
            </Link>
        );
    if (site?.require_email_verification && !auth.user.email_verified)
        return (
            <Link href="/account#email-verification" className="text-button">
                {t('likes.verify_first')} · {state.likes_count}
            </Link>
        );
    return (
        <span className="like-control">
            <button
                type="button"
                className={`text-button like-button${state.liked ? ' is-liked' : ''}`}
                aria-pressed={state.liked}
                disabled={processing}
                onClick={() => void toggle()}
            >
                {state.liked ? t('likes.liked') : t('likes.action')} · {state.likes_count}
            </button>
            {error && (
                <span className="field-error" role="alert">
                    {error}
                </span>
            )}
        </span>
    );
}
