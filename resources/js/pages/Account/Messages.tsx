import { Form, Link, router, useForm } from '@inertiajs/react';
import { useCallback, useEffect, useRef, useState } from 'react';
import { t } from '@/i18n';
import AccountLayout from '@/layouts/AccountLayout';
import AdminFormErrors from '@/components/AdminFormErrors';
import Pagination from '@/components/Pagination';
import MemberActions from '@/components/MemberActions';
import MessageRecipientPreview from '@/components/MessageRecipientPreview';
import { communityRequest } from '@/components/communityRequest';
import { useCommunity } from '@/components/CommunityProvider';
import type { Message, Paginated } from '@/types/site';

type Props = {
    messages: Paginated<Message>;
    unread_count: number;
    filters: { folder: string; status: string; search: string };
};
export function messageClientID() {
    const bytes = crypto.getRandomValues(new Uint8Array(16));
    bytes[6] = (bytes[6]! & 15) | 64;
    bytes[8] = (bytes[8]! & 63) | 128;
    const hex = [...bytes].map((value) => value.toString(16).padStart(2, '0')).join('');
    return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}
function MessageCenter({ messages, unread_count, filters }: Props) {
    const { connection, refreshUnread } = useCommunity();
    const [selected, setSelected] = useState<number | null>(null);
    const [deleting, setDeleting] = useState<number | null>(null);
    const [busy, setBusy] = useState(false);
    const mutating = useRef(false);
    const [error, setError] = useState('');
    const [recipientState, setRecipientState] = useState({ id: '', allowed: false });
    const onAvailability = useCallback((id: string, allowed: boolean) => setRecipientState({ id, allowed }), []);
    const form = useForm({ recipient_id: '', subject: '', body: '', client_id: '' });
    useEffect(() => {
        form.setData('client_id', messageClientID());
        const recipient = new URLSearchParams(window.location.search).get('recipient');
        if (recipient && /^[1-9][0-9]*$/.test(recipient)) form.setData('recipient_id', recipient);
    }, []);
    useEffect(() => {
        let timer: ReturnType<typeof setTimeout> | undefined;
        const update = () => {
            clearTimeout(timer);
            timer = setTimeout(() => router.reload({ only: ['messages', 'unread_count', 'filters'] }), 200);
        };
        window.addEventListener('inbox:changed', update);
        return () => {
            clearTimeout(timer);
            window.removeEventListener('inbox:changed', update);
        };
    }, []);
    const canSend = recipientState.id === form.data.recipient_id && recipientState.allowed;
    const refresh = () => {
        refreshUnread();
        router.reload({ only: ['messages', 'unread_count', 'filters'] });
    };
    const mutate = async (url: string, method: string) => {
        if (mutating.current) return;
        mutating.current = true;
        setBusy(true);
        setError('');
        try {
            await communityRequest<void>(url, method);
            setDeleting(null);
            window.dispatchEvent(new Event('messages:changed'));
            refresh();
        } catch (reason) {
            setError(reason instanceof Error ? reason.message : t('community.request_failed'));
        } finally {
            mutating.current = false;
            setBusy(false);
        }
    };
    const open = (message: Message) => {
        setSelected(selected === message.id ? null : message.id);
        if (filters.folder === 'inbox' && !message.read_at && selected !== message.id)
            void mutate(`/account/messages/${message.id}/read`, 'PUT');
    };
    const change = (field: 'recipient_id' | 'subject' | 'body', value: string) =>
        form.setData({ ...form.data, [field]: value, client_id: messageClientID() });
    return (
        <>
            <section className="account-panel">
                <div className="account-panel-heading">
                    <h2>
                        {t('messages.title')} <span className="count-badge">{unread_count}</span>
                    </h2>
                    <p role="status">{t(`messages.connection_${connection}`)}</p>
                </div>
                <div className="admin-tabs">
                    <Link href="/account/messages" className={filters.folder === 'inbox' ? 'active' : ''}>
                        {t('messages.inbox')}
                    </Link>
                    <Link href="/account/messages?folder=sent" className={filters.folder === 'sent' ? 'active' : ''}>
                        {t('messages.sent')}
                    </Link>
                </div>
                <Form action="/account/messages" method="get" className="admin-filters" key={JSON.stringify(filters)}>
                    {({ errors, processing }) => (
                        <>
                            <AdminFormErrors errors={errors} />
                            <input type="hidden" name="folder" value={filters.folder} />
                            <input
                                name="search"
                                maxLength={100}
                                defaultValue={filters.search}
                                placeholder={t('messages.search')}
                                aria-label={t('messages.search')}
                            />
                            <select name="status" defaultValue={filters.status} aria-label={t('common.status')}>
                                <option value="">{t('common.all_statuses')}</option>
                                <option value="read">{t('messages.read')}</option>
                                <option value="unread">{t('messages.unread')}</option>
                            </select>
                            <button className="button button-small" disabled={processing}>
                                {t('common.filter')}
                            </button>
                        </>
                    )}
                </Form>
                <div className="button-row message-toolbar">
                    <button className="text-button" type="button" onClick={refresh}>
                        {t('common.reload')}
                    </button>
                    {filters.folder === 'inbox' && unread_count > 0 && (
                        <button
                            className="text-button"
                            type="button"
                            disabled={busy}
                            onClick={() => void mutate('/account/message-reads', 'POST')}
                        >
                            {t('messages.read_all')}
                        </button>
                    )}
                    <a href="#compose-message" className="text-button">
                        {t('messages.compose')}
                    </a>
                </div>
                {error && (
                    <p className="form-alert" role="alert">
                        {error}
                    </p>
                )}
                {messages.data?.length === 0 && <p className="community-note">{t('messages.empty')}</p>}
                <div className="message-list" aria-busy={busy}>
                    {messages.data?.map((message) => {
                        const person = filters.folder === 'sent' ? message.recipient : message.sender;
                        return (
                            <article className={`message-item${!message.read_at ? ' is-unread' : ''}`} key={message.id}>
                                <header>
                                    <Link href={`/members/${person.id}`}>{person.name}</Link>
                                    <time dateTime={message.created_at}>
                                        {t('common.utc_datetime', {
                                            date: message.created_at?.slice(0, 16)?.replace('T', ' ') ?? '',
                                        })}
                                    </time>
                                    <span className="status-badge">
                                        {message.read_at ? t('messages.read') : t('messages.unread')}
                                    </span>
                                </header>
                                <button
                                    className="message-subject"
                                    type="button"
                                    aria-expanded={selected === message.id}
                                    aria-controls={`message-body-${message.id}`}
                                    onClick={() => open(message)}
                                >
                                    {message.subject || t('messages.no_subject')}
                                </button>
                                {selected === message.id && (
                                    <div id={`message-body-${message.id}`}>
                                        <p className="message-body">{message.body}</p>
                                        <MemberActions member={person} />
                                        <div className="button-row">
                                            {filters.folder === 'inbox' && (
                                                <button
                                                    type="button"
                                                    className="text-button"
                                                    onClick={() => {
                                                        form.setData({
                                                            recipient_id: String(message.sender.id),
                                                            subject: message.subject.slice(0, 100),
                                                            body: '',
                                                            client_id: messageClientID(),
                                                        });
                                                        document.getElementById('compose-body')?.focus();
                                                    }}
                                                >
                                                    {t('messages.reply')}
                                                </button>
                                            )}
                                            {filters.folder === 'inbox' && !message.read_at && (
                                                <button
                                                    type="button"
                                                    className="text-button"
                                                    disabled={busy}
                                                    onClick={() =>
                                                        void mutate(`/account/messages/${message.id}/read`, 'PUT')
                                                    }
                                                >
                                                    {t('messages.mark_read')}
                                                </button>
                                            )}
                                            <button
                                                type="button"
                                                className="text-button danger-text"
                                                onClick={() => setDeleting(message.id)}
                                            >
                                                {t('common.delete')}
                                            </button>
                                        </div>
                                    </div>
                                )}
                                {deleting === message.id && (
                                    <div className="comment-confirm">
                                        <p>{t('messages.delete_hint')}</p>
                                        <div className="button-row">
                                            <button
                                                type="button"
                                                className="button button-small button-danger"
                                                disabled={busy}
                                                onClick={() => void mutate(`/account/messages/${message.id}`, 'DELETE')}
                                            >
                                                {busy ? t('common.deleting') : t('common.confirm_delete')}
                                            </button>
                                            <button
                                                type="button"
                                                className="text-button"
                                                disabled={busy}
                                                onClick={() => setDeleting(null)}
                                            >
                                                {t('common.cancel')}
                                            </button>
                                        </div>
                                    </div>
                                )}
                            </article>
                        );
                    })}
                </div>
                <Pagination page={messages} />
            </section>
            <section className="account-panel" id="compose-message">
                <div className="account-panel-heading">
                    <h2>{t('messages.compose')}</h2>
                    <Link href="/account/privacy" className="text-button">
                        {t('social.privacy')}
                    </Link>
                    <p>{t('messages.compose_hint')}</p>
                </div>
                <form
                    className="account-settings-form"
                    onSubmit={(event) => {
                        event.preventDefault();
                        if (!canSend || form.processing) return;
                        form.transform((data) => ({ ...data, recipient_id: Number(data.recipient_id) }));
                        form.post('/account/messages', {
                            preserveScroll: true,
                            onError: (errors) => {
                                if (errors.recipient_id) window.dispatchEvent(new Event('relationships:changed'));
                            },
                            onSuccess: () => {
                                form.setData({ recipient_id: '', subject: '', body: '', client_id: messageClientID() });
                                refreshUnread();
                            },
                        });
                    }}
                >
                    <fieldset className="admin-form-fields" disabled={form.processing}>
                        <AdminFormErrors errors={form.errors} />
                        <div className="field">
                            <label htmlFor="compose-recipient">{t('messages.recipient')}</label>
                            <input
                                id="compose-recipient"
                                type="number"
                                min={1}
                                step={1}
                                required
                                value={form.data.recipient_id}
                                onChange={(e) => change('recipient_id', e.target.value)}
                            />
                            <small>{t('messages.recipient_hint')}</small>
                            <MessageRecipientPreview
                                recipientID={form.data.recipient_id}
                                onAvailability={onAvailability}
                            />
                        </div>
                        <div className="field">
                            <label htmlFor="compose-subject">{t('messages.subject')}</label>
                            <input
                                id="compose-subject"
                                maxLength={100}
                                value={form.data.subject}
                                onChange={(e) => change('subject', e.target.value)}
                            />
                        </div>
                        <div className="field">
                            <label htmlFor="compose-body">{t('messages.body')}</label>
                            <textarea
                                id="compose-body"
                                rows={6}
                                maxLength={5000}
                                required
                                value={form.data.body}
                                onChange={(e) => change('body', e.target.value)}
                            />
                            <small>{t('messages.body_hint')}</small>
                        </div>
                        <button
                            className="button button-small"
                            disabled={form.processing || !form.data.client_id || !canSend}
                        >
                            {form.processing ? t('common.sending') : t('messages.send')}
                        </button>
                    </fieldset>
                </form>
            </section>
        </>
    );
}
export default function Messages(props: Props) {
    return (
        <AccountLayout title={t('messages.title')} description={t('messages.description')}>
            <MessageCenter {...props} />
        </AccountLayout>
    );
}
