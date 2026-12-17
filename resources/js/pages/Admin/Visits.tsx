import { Form, Link } from '@inertiajs/react';
import { t } from '@/i18n';
import AdminLayout from '@/layouts/AdminLayout';
import AdminFormErrors from '@/components/AdminFormErrors';
import Pagination from '@/components/Pagination';
import type { Paginated } from '@/types/site';
type Filters = { path: string; ip: string; visitor: string; status: string; from: string; to: string };
type Visit = {
    id: number;
    path: string;
    ip_address: string;
    referrer: string;
    user_agent: string;
    status_code: number;
    duration_ms: number;
    visited_at: string;
    user: { id: number; name: string } | null;
};
export default function Visits({
    visits,
    filters,
    stats,
}: {
    visits: Paginated<Visit>;
    filters: Filters;
    stats: { views: number; ips: number; member_views: number; errors: number };
}) {
    return (
        <AdminLayout title={t('visits.title')} description={t('visits.description')}>
            <div className="community-stats">
                {(
                    [
                        ['views', 'visits.views'],
                        ['ips', 'visits.ips'],
                        ['member_views', 'visits.member_views'],
                        ['errors', 'visits.errors'],
                    ] as const
                ).map(([key, label]) => (
                    <div key={key}>
                        <strong>{stats[key] ?? 0}</strong>
                        <span>{t(label)}</span>
                    </div>
                ))}
            </div>
            <section className="admin-card">
                <Form action="/admin/visits" method="get" className="visit-filters" key={JSON.stringify(filters)}>
                    {({ errors, processing }) => (
                        <>
                            <AdminFormErrors errors={errors} />
                            <div className="settings-grid">
                                <div className="field">
                                    <label htmlFor="visit-path">{t('visits.path')}</label>
                                    <input id="visit-path" name="path" maxLength={255} defaultValue={filters.path} />
                                </div>
                                <div className="field">
                                    <label htmlFor="visit-ip">{t('visits.ip')}</label>
                                    <input id="visit-ip" name="ip" maxLength={45} defaultValue={filters.ip} />
                                </div>
                                <div className="field">
                                    <label htmlFor="visit-visitor">{t('visits.visitor')}</label>
                                    <select id="visit-visitor" name="visitor" defaultValue={filters.visitor}>
                                        <option value="">{t('common.all')}</option>
                                        <option value="guest">{t('visits.guest')}</option>
                                        <option value="member">{t('visits.member')}</option>
                                    </select>
                                </div>
                                <div className="field">
                                    <label htmlFor="visit-status">{t('visits.http_status')}</label>
                                    <select id="visit-status" name="status" defaultValue={filters.status}>
                                        <option value="">{t('common.all')}</option>
                                        {['2xx', '3xx', '4xx', '5xx'].map((value) => (
                                            <option key={value} value={value}>
                                                {value}
                                            </option>
                                        ))}
                                    </select>
                                </div>
                                <div className="field">
                                    <label htmlFor="visit-from">{t('visits.from')}</label>
                                    <input id="visit-from" name="from" type="date" defaultValue={filters.from} />
                                </div>
                                <div className="field">
                                    <label htmlFor="visit-to">{t('visits.to')}</label>
                                    <input id="visit-to" name="to" type="date" defaultValue={filters.to} />
                                </div>
                            </div>
                            <div className="button-row">
                                <button className="button button-small" disabled={processing}>
                                    {t('common.filter')}
                                </button>
                                <Link href="/admin/visits">{t('common.reset')}</Link>
                            </div>
                        </>
                    )}
                </Form>
                <div className="admin-table-wrap">
                    <table className="admin-table">
                        <thead>
                            <tr>
                                <th>{t('visits.time')}</th>
                                <th>{t('visits.visitor')}</th>
                                <th>{t('visits.path')}</th>
                                <th>{t('visits.ip')}</th>
                                <th>{t('visits.http_status')}</th>
                                <th>{t('visits.duration')}</th>
                                <th>{t('visits.details')}</th>
                            </tr>
                        </thead>
                        <tbody>
                            {visits.data?.map((visit) => (
                                <tr key={visit.id}>
                                    <td className="admin-nowrap">
                                        {t('common.utc_datetime', {
                                            date: visit.visited_at?.slice(0, 19)?.replace('T', ' ') ?? '',
                                        })}
                                    </td>
                                    <td>
                                        {visit.user ? (
                                            <Link href={`/members/${visit.user.id}`}>{visit.user.name}</Link>
                                        ) : (
                                            t('visits.guest')
                                        )}
                                    </td>
                                    <td className="visit-path">{visit.path}</td>
                                    <td>{visit.ip_address || '—'}</td>
                                    <td>{visit.status_code}</td>
                                    <td>{t('visits.milliseconds', { value: visit.duration_ms })}</td>
                                    <td>
                                        <details>
                                            <summary>{t('visits.details')}</summary>
                                            <div className="visit-details">
                                                <strong>{t('visits.referrer')}</strong>
                                                <p>{visit.referrer || '—'}</p>
                                                <strong>{t('visits.user_agent')}</strong>
                                                <p>{visit.user_agent || '—'}</p>
                                            </div>
                                        </details>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
                {visits.data?.length === 0 && <p className="community-note">{t('visits.empty')}</p>}
                <Pagination page={visits} />
            </section>
        </AdminLayout>
    );
}
