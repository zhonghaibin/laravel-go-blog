import { t } from '@/i18n';

export function csrfHeaders(): Record<string, string> {
    const token = document.cookie
        .split('; ')
        .find((cookie) => cookie.startsWith('XSRF-TOKEN='))
        ?.slice(11);
    return token ? { 'X-XSRF-TOKEN': decodeURIComponent(token) } : {};
}

export async function communityRequest<T>(
    url: string,
    method = 'GET',
    data?: unknown,
    signal?: AbortSignal,
): Promise<T> {
    const response = await fetch(url, {
        method,
        credentials: 'same-origin',
        redirect: 'error',
        signal,
        headers: {
            Accept: 'application/json',
            ...csrfHeaders(),
            ...(data === undefined ? {} : { 'Content-Type': 'application/json' }),
        },
        body: data === undefined ? undefined : JSON.stringify(data),
    });
    if (!response.ok) {
        let message =
            response.status === 429
                ? t('common.rate_limit')
                : response.status === 401
                  ? t('community.login_required')
                  : response.status === 419
                    ? t('community.session_expired')
                    : response.status === 403
                      ? t('community.permission_denied')
                      : t('community.request_failed');
        const payload = (await response.json().catch(() => null)) as { message?: string } | null;
        if (typeof payload?.message === 'string') message = payload.message;
        throw new Error(message);
    }
    return response.status === 204 ? (undefined as T) : ((await response.json()) as T);
}
