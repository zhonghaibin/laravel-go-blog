import { usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import type { SharedProps } from '@/types/site';

export function canAdmin(user: SharedProps['auth']['user'] | undefined, permission: string): boolean {
    return Boolean(user?.is_admin || user?.admin_permissions?.includes(permission));
}
export function useAdminPermission(permission: string): boolean {
    return canAdmin(usePage<SharedProps>().props.auth?.user, permission);
}
export default function AdminCan({ permission, children }: { permission: string; children: ReactNode }) {
    return useAdminPermission(permission) ? <>{children}</> : null;
}
