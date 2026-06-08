import { normalizeListPayload, safeFetch } from "@/lib/api";
import { ListResponse } from "@/types/api.type";

export type Role = {
  id: number;
  code: string;
  name: string;
  scope: "system" | "tenant" | string;
  description?: string | null;
  is_system: boolean;
  is_active: boolean;
};

export type Permission = {
  id: number;
  code: string;
  name: string;
  module: string;
  action: string;
  description?: string | null;
};

export type RolePermission = Permission & {
  role_id: number;
  permission_id: number;
  is_allowed: boolean;
};

export type AccountRoleSummary = {
  akun_id: number;
  username: string;
  level: string;
  instansi_id: number;
  nama_instansi?: string | null;
  instansi_label?: string | null;
  instansi_name?: string | null;
  roles: Role[];
};

export type RolePayload = {
  code: string;
  name: string;
  scope: "system" | "tenant";
  description?: string;
  is_active?: boolean;
};

type QueryParams = { page?: number; limit?: number; search?: string };

function queryString(params?: QueryParams) {
  const query = new URLSearchParams();
  if (params?.page) query.append("page", String(params.page));
  if (params?.limit) query.append("limit", String(params.limit));
  if (params?.search) query.append("search", params.search);
  return query.toString() ? `?${query.toString()}` : "";
}

function normalizeListResponse<T>(res: any) {
  return normalizeListPayload<T>(res);
}

export const AccessService = {
  async me() {
    const res = await safeFetch<{ data: { level: string; permissions: string[] } }>(
      "/api/access/me",
    );
    return res.data;
  },

  async roles(params?: QueryParams) {
    const res = await safeFetch<any>(`/api/access/roles${queryString(params)}`);
    return normalizeListResponse<Role>(res).data;
  },

  async rolesPaginated(params?: QueryParams) {
    const res = await safeFetch<ListResponse<Role> | any>(`/api/access/roles${queryString(params)}`);
    return normalizeListResponse<Role>(res);
  },

  async createRole(payload: RolePayload) {
    const res = await safeFetch<{ data: Role }>("/api/access/roles", {
      method: "POST",
      body: JSON.stringify(payload),
    });
    return res.data;
  },

  async updateRole(roleId: number, payload: Partial<RolePayload>) {
    const res = await safeFetch<{ data: Role }>(`/api/access/roles/${roleId}`, {
      method: "PUT",
      body: JSON.stringify(payload),
    });
    return res.data;
  },

  async deleteRole(roleId: number) {
    await safeFetch(`/api/access/roles/${roleId}`, { method: "DELETE" });
  },

  async permissions(params?: QueryParams) {
    const res = await safeFetch<any>(`/api/access/permissions${queryString(params)}`);
    return normalizeListResponse<Permission>(res).data;
  },

  async permissionsPaginated(params?: QueryParams) {
    const res = await safeFetch<ListResponse<Permission> | any>(`/api/access/permissions${queryString(params)}`);
    return normalizeListResponse<Permission>(res);
  },

  async rolePermissions(roleId: number) {
    const res = await safeFetch<{ data: RolePermission[] }>(
      `/api/access/role-permissions/${roleId}`,
    );
    return Array.isArray(res.data) ? res.data : [];
  },

  async updateRolePermissions(roleId: number, permissionIds: number[]) {
    await safeFetch(`/api/access/role-permissions/${roleId}`, {
      method: "PUT",
      body: JSON.stringify({ permission_ids: permissionIds }),
    });
  },

  async accountRoles(params?: QueryParams) {
    const res = await safeFetch<ListResponse<AccountRoleSummary> | any>(
      `/api/access/account-roles${queryString(params)}`,
    );
    return normalizeListResponse<AccountRoleSummary>(res);
  },

  async updateAccountRoles(akunId: number, roleIds: number[]) {
    await safeFetch(`/api/access/account-roles/${akunId}`, {
      method: "PUT",
      body: JSON.stringify({ role_ids: roleIds }),
    });
  },
};
