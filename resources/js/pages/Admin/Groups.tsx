import { t } from '@/i18n';
import { Link, useForm } from '@inertiajs/react';
import { useState } from 'react';
import AdminLayout from '@/layouts/AdminLayout';
import AdminFormErrors from '@/components/AdminFormErrors';
import Pagination from '@/components/Pagination';
import type { Paginated } from '@/types/site';

interface Permission {
    code: string;
    label: string;
    module: string;
}
interface Group {
    id: number;
    name: string;
    description: string;
    enabled: boolean;
    version: number;
    permissions: string[];
    members_count: number;
    can_edit: boolean;
}
function GroupForm({ group, permissions, cancel }: { group?: Group; permissions: Permission[]; cancel: () => void }) {
    const form = useForm({
        name: group?.name ?? '',
        description: group?.description ?? '',
        enabled: group?.enabled ?? true,
        permissions: group?.permissions ?? ([] as string[]),
        version: group?.version ?? 0,
        current_password: '',
    });
    const modules = [...new Set(permissions?.map((permission) => permission.module))];
    function toggle(code: string, checked: boolean) {
        let selected = checked
            ? [...form.data.permissions, code]
            : form.data.permissions.filter((value) => value !== code);
        const [module, action] = code.split('.');
        if (checked && action === 'manage' && permissions?.some((permission) => permission.code === module + '.view')) {
            selected = [...new Set([...selected, module + '.view'])];
        }
        if (!checked && action === 'view') selected = selected.filter((value) => value !== module + '.manage');
        if (checked && code === 'access.manage') selected = [...new Set([...selected, 'users.view'])];
        if (!checked && code === 'users.view') selected = selected.filter((value) => value !== 'access.manage');
        form.setData('permissions', selected);
    }
    return (
        <form
            className="admin-form"
            onSubmit={(event) => {
                event.preventDefault();
                if (form.processing) return;
                form.submit(group ? 'put' : 'post', group ? '/admin/groups/' + group.id : '/admin/groups', {
                    preserveScroll: true,
                    onSuccess: cancel,
                    onFinish: () => form.reset('current_password'),
                });
            }}
        >
            <fieldset className="admin-form-fields" disabled={form.processing}>
                <h2>{group ? t('access.edit') : t('access.create')}</h2>
                <AdminFormErrors errors={form.errors} />
                {form.errors.version && (
                    <Link href="/admin/groups" className="admin-text-link">
                        {t('common.refresh_retry')}
                    </Link>
                )}
                <div className="field">
                    <label htmlFor="group-name">{t('access.name')}</label>
                    <input
                        id="group-name"
                        value={form.data.name}
                        required
                        maxLength={80}
                        onChange={(event) => form.setData('name', event.target.value)}
                    />
                </div>
                <div className="field">
                    <label htmlFor="group-description">{t('access.description_label')}</label>
                    <textarea
                        id="group-description"
                        rows={3}
                        maxLength={300}
                        value={form.data.description}
                        onChange={(event) => form.setData('description', event.target.value)}
                    />
                </div>
                <label className="checkbox-field">
                    <input
                        type="checkbox"
                        checked={form.data.enabled}
                        onChange={(event) => form.setData('enabled', event.target.checked)}
                    />
                    {t('access.enabled')}
                </label>
                <div className="button-row">
                    <strong>{t('access.permissions')}</strong>
                    <button
                        type="button"
                        className="admin-text-link"
                        onClick={() =>
                            form.setData(
                                'permissions',
                                permissions.map((permission) => permission.code),
                            )
                        }
                    >
                        {t('access.select_all')}
                    </button>
                    <button type="button" className="admin-text-link" onClick={() => form.setData('permissions', [])}>
                        {t('access.clear_all')}
                    </button>
                </div>
                <p className="field-hint">{t('access.warning')}</p>
                <div className="permission-grid">
                    {modules.map((module) => (
                        <fieldset key={module} className="permission-module">
                            <legend>{module}</legend>
                            {permissions
                                ?.filter((permission) => permission.module === module)
                                .map((permission) => (
                                    <label className="checkbox-field" key={permission.code}>
                                        <input
                                            type="checkbox"
                                            checked={form.data.permissions.includes(permission.code)}
                                            onChange={(event) => toggle(permission.code, event.target.checked)}
                                        />
                                        {permission.label}
                                    </label>
                                ))}
                        </fieldset>
                    ))}
                </div>
                <div className="field">
                    <label htmlFor="group-password">{t('access.password')}</label>
                    <input
                        id="group-password"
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
                    <button type="button" className="button button-quiet" disabled={form.processing} onClick={cancel}>
                        {t('common.cancel')}
                    </button>
                </div>
            </fieldset>
        </form>
    );
}
function DeleteGroup({ group, cancel }: { group: Group; cancel: () => void }) {
    const form = useForm({ version: group.version, current_password: '' });
    return (
        <form
            className="admin-form"
            onSubmit={(event) => {
                event.preventDefault();
                if (form.processing) return;
                form.delete('/admin/groups/' + group.id, {
                    preserveScroll: true,
                    onSuccess: cancel,
                    onFinish: () => form.reset('current_password'),
                });
            }}
        >
            <fieldset className="admin-form-fields" disabled={form.processing}>
                <h2>{t('access.delete_title')}</h2>
                <p>{t('access.delete_warning', { name: group.name })}</p>
                <AdminFormErrors errors={form.errors} />
                {form.errors.version && (
                    <Link href="/admin/groups" className="admin-text-link">
                        {t('common.refresh_retry')}
                    </Link>
                )}
                <div className="field">
                    <label htmlFor="delete-group-password">{t('access.password')}</label>
                    <input
                        id="delete-group-password"
                        type="password"
                        autoComplete="current-password"
                        required
                        value={form.data.current_password}
                        onChange={(event) => form.setData('current_password', event.target.value)}
                    />
                </div>
                <div className="button-row">
                    <button className="button button-danger" disabled={form.processing || Boolean(form.errors.version)}>
                        {t('common.confirm_delete')}
                    </button>
                    <button type="button" className="button button-quiet" disabled={form.processing} onClick={cancel}>
                        {t('common.cancel')}
                    </button>
                </div>
            </fieldset>
        </form>
    );
}
export default function Groups({ groups, permissions }: { groups: Paginated<Group>; permissions: Permission[] }) {
    const [editing, setEditing] = useState<number | 'new' | null>(null);
    const [deleting, setDeleting] = useState<number | null>(null);
    const selected = groups?.data?.find((group) => group.id === editing);
    const removed = groups?.data?.find((group) => group.id === deleting);
    return (
        <AdminLayout
            title={t('access.title')}
            description={t('access.description')}
            actions={
                <button
                    className="button"
                    onClick={() => {
                        setEditing('new');
                        setDeleting(null);
                    }}
                >
                    {t('access.create')}
                </button>
            }
        >
            {(editing === 'new' || selected) && (
                <section className="admin-card admin-role-card">
                    <GroupForm
                        key={selected?.id ?? 'new'}
                        group={selected}
                        permissions={permissions}
                        cancel={() => setEditing(null)}
                    />
                </section>
            )}
            {removed && (
                <section className="admin-card admin-role-card">
                    <DeleteGroup key={removed.id} group={removed} cancel={() => setDeleting(null)} />
                </section>
            )}
            <section className="admin-card">
                <div className="admin-card-heading">
                    <h2>
                        {t('access.groups')} <span className="count-badge">{groups?.total ?? 0}</span>
                    </h2>
                </div>
                <div className="admin-table-wrap">
                    <table className="admin-table">
                        <thead>
                            <tr>
                                <th>{t('access.name')}</th>
                                <th>{t('common.status')}</th>
                                <th>{t('access.permissions')}</th>
                                <th>{t('access.members')}</th>
                                <th>{t('common.actions')}</th>
                            </tr>
                        </thead>
                        <tbody>
                            {groups?.data?.map((group) => (
                                <tr key={group.id}>
                                    <td>
                                        <strong>{group.name}</strong>
                                        <small>{group.description}</small>
                                    </td>
                                    <td>
                                        <span className={'status-badge ' + (group.enabled ? 'published' : 'draft')}>
                                            {group.enabled ? t('access.enabled_label') : t('access.disabled_label')}
                                        </span>
                                    </td>
                                    <td>{t('access.permissions_count', { count: group.permissions?.length ?? 0 })}</td>
                                    <td>{group.members_count}</td>
                                    <td>
                                        {group.can_edit ? (
                                            <div className="button-row">
                                                <button
                                                    className="admin-text-link"
                                                    onClick={() => {
                                                        setEditing(group.id);
                                                        setDeleting(null);
                                                    }}
                                                >
                                                    {t('common.edit')}
                                                </button>
                                                <button
                                                    className="admin-danger"
                                                    disabled={group.members_count > 0}
                                                    title={
                                                        group.members_count > 0 ? t('access.member_warning') : undefined
                                                    }
                                                    onClick={() => {
                                                        setDeleting(group.id);
                                                        setEditing(null);
                                                    }}
                                                >
                                                    {t('common.delete')}
                                                </button>
                                            </div>
                                        ) : (
                                            <span className="field-hint">{t('access.own_group')}</span>
                                        )}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
                {!groups?.data?.length && (
                    <div className="admin-empty">
                        <p>{t('access.no_groups')}</p>
                    </div>
                )}
                <Pagination page={groups} />
            </section>
        </AdminLayout>
    );
}
