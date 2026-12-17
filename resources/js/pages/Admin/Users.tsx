import { t } from '@/i18n';
import { Form, Link, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import AdminFormErrors from '@/components/AdminFormErrors';
import { canAdmin } from '@/components/AdminCan';
import Pagination from '@/components/Pagination';
import type { Paginated, SharedProps } from '@/types/site';

interface User {
    id: number;
    name: string;
    email: string;
    is_admin: boolean;
    admin_version: number;
    created_at: string;
}
interface Group {
    id: number;
    name: string;
    enabled: boolean;
}
function RoleForm({
    user,
    groups,
    memberships,
    superAdmin,
    cancel,
}: {
    user: User;
    groups: Group[];
    memberships: number[];
    superAdmin: boolean;
    cancel: () => void;
}) {
    const form = useForm({
        is_admin: user.is_admin,
        group_ids: memberships,
        version: user.admin_version,
        current_password: '',
    });
    return (
        <form
            className="admin-form"
            onSubmit={(event) => {
                event.preventDefault();
                if (form.processing) return;
                form.put('/admin/users/' + user.id, {
                    preserveScroll: true,
                    onSuccess: cancel,
                    onFinish: () => form.reset('current_password'),
                });
            }}
        >
            <fieldset disabled={form.processing} className="admin-form-fields">
                <h3>{t('access.assign_title')}</h3>
                <p>
                    {user.name} · {user.email}
                </p>
                <AdminFormErrors errors={form.errors} />
                {form.errors.version && (
                    <Link href="/admin/users" className="admin-text-link">
                        {t('common.refresh_retry')}
                    </Link>
                )}
                {superAdmin && (
                    <label className="checkbox-field">
                        <input
                            type="checkbox"
                            checked={form.data.is_admin}
                            onChange={(event) => form.setData('is_admin', event.target.checked)}
                        />
                        {t('access.super_admin')}
                    </label>
                )}
                <p className="field-hint">{t('access.super_warning')}</p>
                <fieldset className="permission-module">
                    <legend>{t('access.assign')}</legend>
                    {groups?.map((group) => (
                        <label key={group.id} className="checkbox-field">
                            <input
                                type="checkbox"
                                checked={form.data.group_ids.includes(group.id)}
                                onChange={(event) =>
                                    form.setData(
                                        'group_ids',
                                        event.target.checked
                                            ? [...form.data.group_ids, group.id]
                                            : form.data.group_ids.filter((id) => id !== group.id),
                                    )
                                }
                            />
                            {group.name}
                            {!group.enabled && <small>（{t('access.disabled_hint')}）</small>}
                        </label>
                    ))}
                    {!groups?.length && <p className="field-hint">{t('access.no_groups')}</p>}
                </fieldset>
                <p className="field-hint">{t('access.member_warning')}</p>
                <div className="field">
                    <label htmlFor="role-password">{t('access.password')}</label>
                    <input
                        id="role-password"
                        type="password"
                        autoComplete="current-password"
                        required
                        value={form.data.current_password}
                        onChange={(event) => form.setData('current_password', event.target.value)}
                    />
                </div>
                <div className="button-row">
                    <button className="button" disabled={form.processing || Boolean(form.errors.version)}>
                        {form.processing ? t('common.saving') : t('access.save')}
                    </button>
                    <button type="button" className="button button-quiet" onClick={cancel} disabled={form.processing}>
                        {t('common.cancel')}
                    </button>
                </div>
            </fieldset>
        </form>
    );
}
export default function Users({
    users,
    search,
    groups = [],
    memberships = {},
}: {
    users: Paginated<User>;
    search: string;
    groups: Group[];
    memberships: Record<string, number[]>;
}) {
    const { auth } = usePage<SharedProps>().props;
    const allowed = canAdmin(auth?.user, 'access.manage');
    const [selectedID, setSelectedID] = useState<number | null>(null);
    const selected = users?.data?.find((user) => user.id === selectedID);
    return (
        <AdminLayout title={t('admin.users')} description={t('users.description')}>
            {selected && allowed && (
                <section className="admin-card admin-role-card">
                    <RoleForm
                        key={selected.id}
                        user={selected}
                        groups={groups}
                        memberships={memberships?.[selected.id] ?? []}
                        superAdmin={Boolean(auth?.user?.is_admin)}
                        cancel={() => setSelectedID(null)}
                    />
                </section>
            )}
            <section className="admin-card">
                <div className="admin-card-heading">
                    <h2>
                        {t('users.site_users_spaced')}
                        <span className="count-badge">{users?.total ?? 0}</span>
                    </h2>
                </div>
                <Form action="/admin/users" method="get" className="admin-filters">
                    <input
                        name="search"
                        aria-label={t('users.search_label')}
                        placeholder={t('users.search_placeholder')}
                        maxLength={100}
                        defaultValue={search}
                        key={search}
                    />
                    <button className="button button-small">{t('common.search')}</button>
                </Form>
                <div className="admin-table-wrap">
                    <table className="admin-table">
                        <thead>
                            <tr>
                                <th>{t('common.user')}</th>
                                <th>{t('common.email')}</th>
                                <th>{t('users.role')}</th>
                                <th>{t('access.groups')}</th>
                                <th>{t('users.joined_at')}</th>
                                <th>{t('common.actions')}</th>
                            </tr>
                        </thead>
                        <tbody>
                            {users?.data?.map((user) => (
                                <tr key={user.id}>
                                    <td>
                                        <strong>{user.name}</strong>
                                        {auth?.user?.id === user.id && <small>{t('users.current_account')}</small>}
                                    </td>
                                    <td>{user.email}</td>
                                    <td>
                                        <span className={'status-badge ' + (user.is_admin ? 'published' : 'draft')}>
                                            {user.is_admin ? t('access.super_admin') : t('common.author')}
                                        </span>
                                    </td>
                                    <td>
                                        {(memberships?.[user.id] ?? [])
                                            .map((id) => groups?.find((group) => group.id === id)?.name ?? '#' + id)
                                            .join('、') || t('access.no_membership')}
                                    </td>
                                    <td>{user.created_at?.slice(0, 10)}</td>
                                    <td>
                                        {allowed &&
                                        auth?.user?.id !== user.id &&
                                        (!user.is_admin || auth?.user?.is_admin) ? (
                                            <button className="admin-text-link" onClick={() => setSelectedID(user.id)}>
                                                {t('access.assign')}
                                            </button>
                                        ) : (
                                            <span className="field-hint">
                                                {auth?.user?.id === user.id
                                                    ? t('users.current_account')
                                                    : t('access.read_only')}
                                            </span>
                                        )}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
                {!users?.data?.length && (
                    <div className="admin-empty">
                        <p>{t('users.no_results')}</p>
                    </div>
                )}
                <Pagination page={users} />
            </section>
        </AdminLayout>
    );
}
